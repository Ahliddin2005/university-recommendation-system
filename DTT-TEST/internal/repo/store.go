package repo

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"dtt-assessment/internal/models"
)

type SQLStore struct {
	DB *sql.DB
}

func NewSQLStore(db *sql.DB) *SQLStore {
	return &SQLStore{DB: db}
}

func (s *SQLStore) CreateApplicant(ctx context.Context, fullName, phone string) (models.Applicant, error) {
	var a models.Applicant
	err := s.DB.QueryRowContext(ctx,
		`INSERT INTO applicants (full_name, phone) VALUES ($1, $2) RETURNING id, full_name, phone, created_at`,
		fullName, phone,
	).Scan(&a.ID, &a.FullName, &a.Phone, &a.CreatedAt)
	return a, err
}

func (s *SQLStore) GetApplicant(ctx context.Context, id int64) (models.Applicant, error) {
	var a models.Applicant
	err := s.DB.QueryRowContext(ctx,
		`SELECT id, full_name, phone, created_at FROM applicants WHERE id = $1`,
		id,
	).Scan(&a.ID, &a.FullName, &a.Phone, &a.CreatedAt)
	return a, err
}

func (s *SQLStore) CreateTestScore(ctx context.Context, ts models.TestScore) (models.TestScore, error) {
	var out models.TestScore
	err := s.DB.QueryRowContext(ctx,
		`INSERT INTO test_scores (applicant_id, session_id, tajik, math, chemistry, physics, total)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id, applicant_id, session_id, tajik, math, chemistry, physics, total, created_at`,
		ts.ApplicantID, ts.SessionID, ts.Tajik, ts.Math, ts.Chemistry, ts.Physics, ts.Total,
	).Scan(&out.ID, &out.ApplicantID, &out.SessionID, &out.Tajik, &out.Math, &out.Chemistry, &out.Physics, &out.Total, &out.CreatedAt)
	return out, err
}

func (s *SQLStore) GetLatestTestScore(ctx context.Context, applicantID int64) (models.TestScore, error) {
	var ts models.TestScore
	err := s.DB.QueryRowContext(ctx,
		`SELECT id, applicant_id, session_id, tajik, math, chemistry, physics, total, created_at
		 FROM test_scores
		 WHERE applicant_id = $1
		 ORDER BY created_at DESC
		 LIMIT 1`,
		applicantID,
	).Scan(&ts.ID, &ts.ApplicantID, &ts.SessionID, &ts.Tajik, &ts.Math, &ts.Chemistry, &ts.Physics, &ts.Total, &ts.CreatedAt)
	return ts, err
}

func (s *SQLStore) CreateTestSession(ctx context.Context, applicantID int64, durationMinutes int) (models.TestSession, error) {
	var existing int
	err := s.DB.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM test_sessions WHERE applicant_id = $1 AND status = 'IN_PROGRESS'`,
		applicantID,
	).Scan(&existing)
	if err != nil {
		return models.TestSession{}, err
	}
	if existing > 0 {
		return models.TestSession{}, fmt.Errorf("active session exists")
	}

	var session models.TestSession
	err = s.DB.QueryRowContext(ctx,
		`INSERT INTO test_sessions (applicant_id, status, started_at, expires_at)
		 VALUES ($1, 'IN_PROGRESS', NOW(), NOW() + ($2 * INTERVAL '1 minute'))
		 RETURNING id, applicant_id, status, started_at, expires_at, finished_at`,
		applicantID, durationMinutes,
	).Scan(&session.ID, &session.ApplicantID, &session.Status, &session.StartedAt, &session.ExpiresAt, &session.FinishedAt)
	if err != nil {
		return models.TestSession{}, err
	}
	return session, nil
}

func (s *SQLStore) GetSession(ctx context.Context, sessionID int64) (models.TestSession, error) {
	var session models.TestSession
	err := s.DB.QueryRowContext(ctx,
		`SELECT id, applicant_id, status, started_at, expires_at, finished_at
		 FROM test_sessions WHERE id = $1`,
		sessionID,
	).Scan(&session.ID, &session.ApplicantID, &session.Status, &session.StartedAt, &session.ExpiresAt, &session.FinishedAt)
	return session, err
}

func (s *SQLStore) EnsureSessionQuestions(ctx context.Context, sessionID int64) error {
	var count int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(1) FROM session_questions WHERE session_id = $1`, sessionID).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	subjects, err := s.ListSubjects(ctx)
	if err != nil {
		return err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, sub := range subjects {
		qRows, err := tx.QueryContext(ctx,
			`SELECT id FROM questions WHERE subject_id = $1 ORDER BY random() LIMIT 10`,
			sub.ID,
		)
		if err != nil {
			return err
		}
		var qIDs []int64
		for qRows.Next() {
			var id int64
			if err := qRows.Scan(&id); err != nil {
				qRows.Close()
				return err
			}
			qIDs = append(qIDs, id)
		}
		qRows.Close()
		if len(qIDs) < 10 {
			return fmt.Errorf("not enough questions for subject %s", sub.Code)
		}
		for _, qID := range qIDs {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO session_questions (session_id, subject_id, question_id) VALUES ($1, $2, $3)`,
				sessionID, sub.ID, qID,
			); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func (s *SQLStore) ListSubjects(ctx context.Context) ([]models.Subject, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT id, code, title FROM subjects ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Subject
	for rows.Next() {
		var sub models.Subject
		if err := rows.Scan(&sub.ID, &sub.Code, &sub.Title); err != nil {
			return nil, err
		}
		out = append(out, sub)
	}
	return out, rows.Err()
}

func (s *SQLStore) ListSessionQuestions(ctx context.Context, sessionID int64) ([]models.Question, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT q.id, q.subject_id, q.text, q.option_a, q.option_b, q.option_c, q.option_d, q.image_path, q.difficulty, q.created_at
		 FROM session_questions sq
		 JOIN questions q ON q.id = sq.question_id
		 WHERE sq.session_id = $1
		 ORDER BY q.subject_id, q.id`,
		sessionID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Question
	for rows.Next() {
		var q models.Question
		if err := rows.Scan(&q.ID, &q.SubjectID, &q.Text, &q.OptionA, &q.OptionB, &q.OptionC, &q.OptionD, &q.ImagePath, &q.Difficulty, &q.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, rows.Err()
}

func (s *SQLStore) ListSessionAnswers(ctx context.Context, sessionID int64) ([]models.Question, map[int64]models.Answer, error) {
	qs, err := s.ListSessionQuestions(ctx, sessionID)
	if err != nil {
		return nil, nil, err
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT question_id, chosen_option, is_correct
		 FROM answers
		 WHERE session_id = $1`,
		sessionID,
	)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	ans := map[int64]models.Answer{}
	for rows.Next() {
		var qid int64
		var chosen string
		var correct bool
		if err := rows.Scan(&qid, &chosen, &correct); err != nil {
			return nil, nil, err
		}
		ans[qid] = models.Answer{
			SessionID:    sessionID,
			QuestionID:   qid,
			ChosenOption: chosen,
			IsCorrect:    correct,
		}
	}
	return qs, ans, rows.Err()
}

func (s *SQLStore) QuestionInSession(ctx context.Context, sessionID, questionID int64) (bool, error) {
	var count int
	if err := s.DB.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM session_questions WHERE session_id = $1 AND question_id = $2`,
		sessionID, questionID,
	).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *SQLStore) UpsertAnswer(ctx context.Context, sessionID, questionID int64, chosen string) error {
	_, err := s.DB.ExecContext(ctx,
		`INSERT INTO answers (session_id, question_id, chosen_option, is_correct)
		 SELECT $1, $2, $3, (q.correct_option = $3)
		 FROM questions q WHERE q.id = $2
		 ON CONFLICT (session_id, question_id)
		 DO UPDATE SET chosen_option = EXCLUDED.chosen_option,
		               is_correct = EXCLUDED.is_correct`,
		sessionID, questionID, chosen,
	)
	return err
}

type SessionScoreRow struct {
	SubjectCode string
	Total       int
	Correct     int
}

func (s *SQLStore) GetSessionScores(ctx context.Context, sessionID int64) ([]SessionScoreRow, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT s.code,
		        COUNT(sq.question_id) AS total,
		        COALESCE(SUM(CASE WHEN a.is_correct THEN 1 ELSE 0 END), 0) AS correct
		 FROM session_questions sq
		 JOIN subjects s ON s.id = sq.subject_id
		 LEFT JOIN answers a ON a.session_id = sq.session_id AND a.question_id = sq.question_id
		 WHERE sq.session_id = $1
		 GROUP BY s.code`,
		sessionID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SessionScoreRow
	for rows.Next() {
		var r SessionScoreRow
		if err := rows.Scan(&r.SubjectCode, &r.Total, &r.Correct); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *SQLStore) FinishSession(ctx context.Context, sessionID int64) error {
	_, err := s.DB.ExecContext(ctx,
		`UPDATE test_sessions
		 SET status = 'FINISHED', finished_at = NOW()
		 WHERE id = $1`,
		sessionID,
	)
	return err
}

func (s *SQLStore) ListMajors(ctx context.Context) ([]models.Major, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT id, code, title, subgroup, cluster, is_active, created_at
		 FROM majors
		 WHERE cluster = 1 AND is_active = true
		 ORDER BY code`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Major
	for rows.Next() {
		var m models.Major
		if err := rows.Scan(&m.ID, &m.Code, &m.Title, &m.Subgroup, &m.Cluster, &m.IsActive, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *SQLStore) GetMajorProfiles(ctx context.Context, majorIDs []int64) (map[int64]models.MajorProfile, error) {
	if len(majorIDs) == 0 {
		return map[int64]models.MajorProfile{}, nil
	}
	query := `SELECT id, major_id, w_tajik, w_math, w_chem, w_phys, updated_at FROM major_profiles WHERE major_id = ANY($1)`
	rows, err := s.DB.QueryContext(ctx, query, majorIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]models.MajorProfile{}
	for rows.Next() {
		var p models.MajorProfile
		if err := rows.Scan(&p.ID, &p.MajorID, &p.WTajik, &p.WMath, &p.WChem, &p.WPhys, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out[p.MajorID] = p
	}
	return out, rows.Err()
}

func (s *SQLStore) GetHistoryScores(ctx context.Context, majorIDs []int64) (map[int64][]models.HistoryScore, error) {
	if len(majorIDs) == 0 {
		return map[int64][]models.HistoryScore{}, nil
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT id, major_id, year, min_score, avg_score, max_score
		 FROM history_scores
		 WHERE major_id = ANY($1)
		 ORDER BY year DESC`,
		majorIDs,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := map[int64][]models.HistoryScore{}
	for rows.Next() {
		var h models.HistoryScore
		if err := rows.Scan(&h.ID, &h.MajorID, &h.Year, &h.MinScore, &h.AvgScore, &h.MaxScore); err != nil {
			return nil, err
		}
		out[h.MajorID] = append(out[h.MajorID], h)
	}
	return out, rows.Err()
}

func (s *SQLStore) CreateRecommendations(ctx context.Context, recs []models.Recommendation) error {
	if len(recs) == 0 {
		return nil
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx,
		`INSERT INTO recommendations (applicant_id, session_id, major_id, final_score, fit_score, profile_match)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
	)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, r := range recs {
		if _, err := stmt.ExecContext(ctx, r.ApplicantID, r.SessionID, r.MajorID, r.FinalScore, r.FitScore, r.ProfileMatch); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *SQLStore) UpsertMajor(ctx context.Context, row models.ImportRow) (models.Major, error) {
	var m models.Major
	isActive := true
	if row.IsActive != nil {
		isActive = *row.IsActive
	}
	err := s.DB.QueryRowContext(ctx,
		`INSERT INTO majors (code, title, subgroup, cluster, is_active)
		 VALUES ($1, $2, $3, 1, $4)
		 ON CONFLICT (code)
		 DO UPDATE SET title = EXCLUDED.title,
		               subgroup = EXCLUDED.subgroup,
		               is_active = EXCLUDED.is_active
		 RETURNING id, code, title, subgroup, cluster, is_active, created_at`,
		row.MajorCode, row.Title, row.Subgroup, isActive,
	).Scan(&m.ID, &m.Code, &m.Title, &m.Subgroup, &m.Cluster, &m.IsActive, &m.CreatedAt)
	return m, err
}

func (s *SQLStore) UpsertMajorProfile(ctx context.Context, majorID int64, row models.ImportRow) error {
	if row.WTajik == nil && row.WMath == nil && row.WChem == nil && row.WPhys == nil {
		return nil
	}
	wT := valOr(row.WTajik, 0.15)
	wM := valOr(row.WMath, 0.35)
	wC := valOr(row.WChem, 0.20)
	wP := valOr(row.WPhys, 0.30)
	_, err := s.DB.ExecContext(ctx,
		`INSERT INTO major_profiles (major_id, w_tajik, w_math, w_chem, w_phys)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (major_id)
		 DO UPDATE SET w_tajik = EXCLUDED.w_tajik,
		               w_math = EXCLUDED.w_math,
		               w_chem = EXCLUDED.w_chem,
		               w_phys = EXCLUDED.w_phys,
		               updated_at = NOW()`,
		majorID, wT, wM, wC, wP,
	)
	return err
}

func (s *SQLStore) UpsertHistoryScore(ctx context.Context, majorID int64, row models.ImportRow) error {
	_, err := s.DB.ExecContext(ctx,
		`INSERT INTO history_scores (major_id, year, min_score, avg_score, max_score)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (major_id, year)
		 DO UPDATE SET min_score = EXCLUDED.min_score,
		               avg_score = EXCLUDED.avg_score,
		               max_score = EXCLUDED.max_score`,
		majorID, row.Year, row.MinScore, row.AvgScore, row.MaxScore,
	)
	return err
}

func (s *SQLStore) ListSubgroupRules(ctx context.Context) ([]models.SubgroupRule, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT rule_json FROM subgroup_rules ORDER BY id`,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	defer rows.Close()
	var out []models.SubgroupRule
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		r, err := parseRuleJSON(raw)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *SQLStore) ReplaceSubgroupRules(ctx context.Context, rules []models.SubgroupRule) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM subgroup_rules`); err != nil {
		return err
	}
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO subgroup_rules (name, rule_json) VALUES ($1, $2)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, r := range rules {
		raw, err := ruleToJSON(r)
		if err != nil {
			return err
		}
		if _, err := stmt.ExecContext(ctx, r.Name, raw); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *SQLStore) ResetHistory(ctx context.Context) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM history_scores`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM major_profiles`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM majors`); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLStore) ReplaceSubjectQuestions(ctx context.Context, subjectCode string, rows []models.QuestionImportRow) (int, error) {
	subjectCode = strings.TrimSpace(strings.ToUpper(subjectCode))
	if subjectCode == "" {
		return 0, fmt.Errorf("subject code is required")
	}
	if len(rows) == 0 {
		return 0, fmt.Errorf("empty questions payload")
	}

	var subjectID int64
	if err := s.DB.QueryRowContext(ctx, `SELECT id FROM subjects WHERE code = $1`, subjectCode).Scan(&subjectID); err != nil {
		return 0, err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx,
		`DELETE FROM answers WHERE question_id IN (SELECT id FROM questions WHERE subject_id = $1)`,
		subjectID,
	); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM session_questions WHERE question_id IN (SELECT id FROM questions WHERE subject_id = $1)`,
		subjectID,
	); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM questions WHERE subject_id = $1`, subjectID); err != nil {
		return 0, err
	}

	inserted := 0
	for _, in := range rows {
		text := strings.TrimSpace(in.Text)
		if text == "" {
			continue
		}
		correct := strings.ToUpper(strings.TrimSpace(in.CorrectOption))
		if correct != "A" && correct != "B" && correct != "C" && correct != "D" {
			continue
		}
		diff := in.Difficulty
		if diff <= 0 {
			diff = 1
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO questions (subject_id, text, option_a, option_b, option_c, option_d, image_path, correct_option, difficulty)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			subjectID,
			text,
			strings.TrimSpace(in.OptionA),
			strings.TrimSpace(in.OptionB),
			strings.TrimSpace(in.OptionC),
			strings.TrimSpace(in.OptionD),
			strings.TrimSpace(in.ImagePath),
			correct,
			diff,
		); err != nil {
			return 0, err
		}
		inserted++
	}
	if inserted == 0 {
		return 0, fmt.Errorf("no valid questions imported")
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return inserted, nil
}

func valOr(ptr *float64, def float64) float64 {
	if ptr == nil {
		return def
	}
	return *ptr
}

func parseRuleJSON(raw string) (models.SubgroupRule, error) {
	var r models.SubgroupRule
	if err := jsonUnmarshal(raw, &r); err != nil {
		return models.SubgroupRule{}, fmt.Errorf("parse subgroup rule: %w", err)
	}
	return r, nil
}

func ruleToJSON(r models.SubgroupRule) (string, error) {
	return jsonMarshal(r)
}

// json helpers to keep repo free from encoding/json in other files
func jsonUnmarshal(raw string, v interface{}) error {
	return json.Unmarshal([]byte(raw), v)
}

func jsonMarshal(v interface{}) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
