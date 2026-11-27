package repo

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"dtt-assessment/internal/models"

	"golang.org/x/text/encoding/charmap"
)

type FileStore struct {
	mu   sync.Mutex
	dir  string
	data fileData
}

type fileData struct {
	Applicants       []models.Applicant       `json:"applicants"`
	TestSessions     []models.TestSession     `json:"test_sessions"`
	SessionQuestions []models.SessionQuestion `json:"session_questions"`
	Answers          []models.Answer          `json:"answers"`
	TestScores       []models.TestScore       `json:"test_scores"`
	Recommendations  []models.Recommendation  `json:"recommendations"`
	Majors           []models.Major           `json:"majors"`
	MajorProfiles    []models.MajorProfile    `json:"major_profiles"`
	HistoryScores    []models.HistoryScore    `json:"history_scores"`
	SubgroupRules    []models.SubgroupRule    `json:"subgroup_rules"`
	Questions        []models.Question        `json:"questions"`
	Subjects         []models.Subject         `json:"subjects"`
}

func NewFileStore(dir string) (*FileStore, error) {
	if dir == "" {
		dir = "data/runtime"
	}
	if !filepath.IsAbs(dir) {
		if root := findProjectRoot(); root != "" {
			dir = filepath.Join(root, dir)
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	rand.Seed(time.Now().UnixNano())
	fs := &FileStore{dir: dir}
	if err := fs.load(); err != nil {
		return nil, err
	}
	return fs, nil
}

func (s *FileStore) CreateApplicant(ctx context.Context, fullName, phone string) (models.Applicant, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := s.nextApplicantID()
	a := models.Applicant{ID: id, FullName: fullName, Phone: phone, CreatedAt: time.Now()}
	s.data.Applicants = append(s.data.Applicants, a)
	return a, s.persistLocked()
}

func (s *FileStore) GetApplicant(ctx context.Context, id int64) (models.Applicant, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, a := range s.data.Applicants {
		if a.ID == id {
			return a, nil
		}
	}
	return models.Applicant{}, errors.New("applicant not found")
}

func (s *FileStore) CreateTestScore(ctx context.Context, ts models.TestScore) (models.TestScore, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ts.ID = s.nextTestScoreID()
	ts.CreatedAt = time.Now()
	s.data.TestScores = append(s.data.TestScores, ts)
	return ts, s.persistLocked()
}

func (s *FileStore) GetLatestTestScore(ctx context.Context, applicantID int64) (models.TestScore, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out *models.TestScore
	for i := range s.data.TestScores {
		ts := s.data.TestScores[i]
		if ts.ApplicantID != applicantID {
			continue
		}
		if out == nil || ts.CreatedAt.After(out.CreatedAt) {
			c := ts
			out = &c
		}
	}
	if out == nil {
		return models.TestScore{}, errors.New("no test scores")
	}
	return *out, nil
}

func (s *FileStore) CreateTestSession(ctx context.Context, applicantID int64, durationMinutes int) (models.TestSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sess := range s.data.TestSessions {
		if sess.ApplicantID == applicantID && sess.Status == "IN_PROGRESS" {
			return models.TestSession{}, fmt.Errorf("active session exists")
		}
	}
	id := s.nextTestSessionID()
	now := time.Now()
	session := models.TestSession{
		ID:          id,
		ApplicantID: applicantID,
		Status:      "IN_PROGRESS",
		StartedAt:   now,
		ExpiresAt:   now.Add(time.Duration(durationMinutes) * time.Minute),
	}
	s.data.TestSessions = append(s.data.TestSessions, session)
	return session, s.persistLocked()
}

func (s *FileStore) GetSession(ctx context.Context, sessionID int64) (models.TestSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sess := range s.data.TestSessions {
		if sess.ID == sessionID {
			return sess, nil
		}
	}
	return models.TestSession{}, errors.New("session not found")
}

func (s *FileStore) EnsureSessionQuestions(ctx context.Context, sessionID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sq := range s.data.SessionQuestions {
		if sq.SessionID == sessionID {
			return nil
		}
	}
	if len(s.data.Subjects) == 0 {
		return errors.New("no subjects")
	}
	for _, sub := range s.data.Subjects {
		var qIDs []int64
		for _, q := range s.data.Questions {
			if q.SubjectID == sub.ID {
				qIDs = append(qIDs, q.ID)
			}
		}
		if len(qIDs) < 10 {
			return fmt.Errorf("not enough questions for subject %s", sub.Code)
		}
		rand.Shuffle(len(qIDs), func(i, j int) { qIDs[i], qIDs[j] = qIDs[j], qIDs[i] })
		for i := 0; i < 10; i++ {
			s.data.SessionQuestions = append(s.data.SessionQuestions, models.SessionQuestion{
				SessionID:  sessionID,
				SubjectID:  sub.ID,
				QuestionID: qIDs[i],
			})
		}
	}
	return s.persistLocked()
}

func (s *FileStore) ListSubjects(ctx context.Context) ([]models.Subject, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]models.Subject(nil), s.data.Subjects...), nil
}

func (s *FileStore) ListSessionQuestions(ctx context.Context, sessionID int64) ([]models.Question, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []models.Question
	for _, sq := range s.data.SessionQuestions {
		if sq.SessionID != sessionID {
			continue
		}
		for _, q := range s.data.Questions {
			if q.ID == sq.QuestionID {
				out = append(out, q)
				break
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].SubjectID == out[j].SubjectID {
			return out[i].ID < out[j].ID
		}
		return out[i].SubjectID < out[j].SubjectID
	})
	return out, nil
}

func (s *FileStore) ListSessionAnswers(ctx context.Context, sessionID int64) ([]models.Question, map[int64]models.Answer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var qs []models.Question
	for _, sq := range s.data.SessionQuestions {
		if sq.SessionID != sessionID {
			continue
		}
		for _, q := range s.data.Questions {
			if q.ID == sq.QuestionID {
				qs = append(qs, q)
				break
			}
		}
	}
	sort.Slice(qs, func(i, j int) bool {
		if qs[i].SubjectID == qs[j].SubjectID {
			return qs[i].ID < qs[j].ID
		}
		return qs[i].SubjectID < qs[j].SubjectID
	})
	ans := map[int64]models.Answer{}
	for _, a := range s.data.Answers {
		if a.SessionID == sessionID {
			ans[a.QuestionID] = a
		}
	}
	return qs, ans, nil
}
func (s *FileStore) QuestionInSession(ctx context.Context, sessionID, questionID int64) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sq := range s.data.SessionQuestions {
		if sq.SessionID == sessionID && sq.QuestionID == questionID {
			return true, nil
		}
	}
	return false, nil
}

func (s *FileStore) UpsertAnswer(ctx context.Context, sessionID, questionID int64, chosen string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	correct := false
	for _, q := range s.data.Questions {
		if q.ID == questionID {
			correct = strings.EqualFold(q.CorrectOption, chosen)
			break
		}
	}
	for i, a := range s.data.Answers {
		if a.SessionID == sessionID && a.QuestionID == questionID {
			s.data.Answers[i].ChosenOption = chosen
			s.data.Answers[i].IsCorrect = correct
			return s.persistLocked()
		}
	}
	s.data.Answers = append(s.data.Answers, models.Answer{
		SessionID:    sessionID,
		QuestionID:   questionID,
		ChosenOption: chosen,
		IsCorrect:    correct,
	})
	return s.persistLocked()
}

func (s *FileStore) GetSessionScores(ctx context.Context, sessionID int64) ([]SessionScoreRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	subjects := map[int64]string{}
	for _, sub := range s.data.Subjects {
		subjects[sub.ID] = sub.Code
	}
	type agg struct {
		total   int
		correct int
	}
	byCode := map[string]*agg{}
	for _, sq := range s.data.SessionQuestions {
		if sq.SessionID != sessionID {
			continue
		}
		code := subjects[sq.SubjectID]
		if byCode[code] == nil {
			byCode[code] = &agg{}
		}
		byCode[code].total++
		for _, a := range s.data.Answers {
			if a.SessionID == sessionID && a.QuestionID == sq.QuestionID && a.IsCorrect {
				byCode[code].correct++
				break
			}
		}
	}
	var out []SessionScoreRow
	for code, a := range byCode {
		out = append(out, SessionScoreRow{SubjectCode: code, Total: a.total, Correct: a.correct})
	}
	return out, nil
}

func (s *FileStore) FinishSession(ctx context.Context, sessionID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, sess := range s.data.TestSessions {
		if sess.ID == sessionID {
			now := time.Now()
			s.data.TestSessions[i].Status = "FINISHED"
			s.data.TestSessions[i].FinishedAt = &now
			return s.persistLocked()
		}
	}
	return errors.New("session not found")
}

func (s *FileStore) ListMajors(ctx context.Context) ([]models.Major, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []models.Major
	for _, m := range s.data.Majors {
		if m.Cluster == 1 && m.IsActive {
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out, nil
}

func (s *FileStore) GetMajorProfiles(ctx context.Context, majorIDs []int64) (map[int64]models.MajorProfile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[int64]models.MajorProfile{}
	idSet := map[int64]struct{}{}
	for _, id := range majorIDs {
		idSet[id] = struct{}{}
	}
	for _, p := range s.data.MajorProfiles {
		if _, ok := idSet[p.MajorID]; ok {
			out[p.MajorID] = p
		}
	}
	return out, nil
}

func (s *FileStore) GetHistoryScores(ctx context.Context, majorIDs []int64) (map[int64][]models.HistoryScore, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[int64][]models.HistoryScore{}
	idSet := map[int64]struct{}{}
	for _, id := range majorIDs {
		idSet[id] = struct{}{}
	}
	for _, h := range s.data.HistoryScores {
		if _, ok := idSet[h.MajorID]; ok {
			out[h.MajorID] = append(out[h.MajorID], h)
		}
	}
	return out, nil
}

func (s *FileStore) CreateRecommendations(ctx context.Context, recs []models.Recommendation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range recs {
		r.ID = s.nextRecommendationID()
		r.CreatedAt = time.Now()
		s.data.Recommendations = append(s.data.Recommendations, r)
	}
	return s.persistLocked()
}

func (s *FileStore) UpsertMajor(ctx context.Context, row models.ImportRow) (models.Major, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	isActive := true
	if row.IsActive != nil {
		isActive = *row.IsActive
	}
	for i, m := range s.data.Majors {
		if m.Code == row.MajorCode {
			s.data.Majors[i].Title = row.Title
			s.data.Majors[i].Subgroup = row.Subgroup
			s.data.Majors[i].IsActive = isActive
			return s.data.Majors[i], s.persistLocked()
		}
	}
	m := models.Major{
		ID:       s.nextMajorID(),
		Code:     row.MajorCode,
		Title:    row.Title,
		Subgroup: row.Subgroup,
		Cluster:  1,
		IsActive: isActive,
		CreatedAt: time.Now(),
	}
	s.data.Majors = append(s.data.Majors, m)
	return m, s.persistLocked()
}

func (s *FileStore) UpsertMajorProfile(ctx context.Context, majorID int64, row models.ImportRow) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if row.WTajik == nil && row.WMath == nil && row.WChem == nil && row.WPhys == nil {
		return nil
	}
	wT := valOr(row.WTajik, 0.15)
	wM := valOr(row.WMath, 0.35)
	wC := valOr(row.WChem, 0.20)
	wP := valOr(row.WPhys, 0.30)
	for i, p := range s.data.MajorProfiles {
		if p.MajorID == majorID {
			s.data.MajorProfiles[i].WTajik = wT
			s.data.MajorProfiles[i].WMath = wM
			s.data.MajorProfiles[i].WChem = wC
			s.data.MajorProfiles[i].WPhys = wP
			s.data.MajorProfiles[i].UpdatedAt = time.Now()
			return s.persistLocked()
		}
	}
	s.data.MajorProfiles = append(s.data.MajorProfiles, models.MajorProfile{
		ID:        s.nextMajorProfileID(),
		MajorID:   majorID,
		WTajik:    wT,
		WMath:     wM,
		WChem:     wC,
		WPhys:     wP,
		UpdatedAt: time.Now(),
	})
	return s.persistLocked()
}

func (s *FileStore) UpsertHistoryScore(ctx context.Context, majorID int64, row models.ImportRow) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, h := range s.data.HistoryScores {
		if h.MajorID == majorID && h.Year == row.Year {
			s.data.HistoryScores[i].MinScore = row.MinScore
			s.data.HistoryScores[i].AvgScore = row.AvgScore
			s.data.HistoryScores[i].MaxScore = row.MaxScore
			return s.persistLocked()
		}
	}
	s.data.HistoryScores = append(s.data.HistoryScores, models.HistoryScore{
		ID:       s.nextHistoryScoreID(),
		MajorID:  majorID,
		Year:     row.Year,
		MinScore: row.MinScore,
		AvgScore: row.AvgScore,
		MaxScore: row.MaxScore,
	})
	return s.persistLocked()
}

func (s *FileStore) ListSubgroupRules(ctx context.Context) ([]models.SubgroupRule, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]models.SubgroupRule(nil), s.data.SubgroupRules...), nil
}

func (s *FileStore) ReplaceSubgroupRules(ctx context.Context, rules []models.SubgroupRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.SubgroupRules = append([]models.SubgroupRule(nil), rules...)
	return s.persistLocked()
}

func (s *FileStore) ResetHistory(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Majors = nil
	s.data.MajorProfiles = nil
	s.data.HistoryScores = nil
	return s.persistLocked()
}

func (s *FileStore) ReplaceSubjectQuestions(ctx context.Context, subjectCode string, rows []models.QuestionImportRow) (int, error) {
	_ = ctx
	s.mu.Lock()
	defer s.mu.Unlock()

	subjectCode = strings.TrimSpace(strings.ToUpper(subjectCode))
	if subjectCode == "" {
		return 0, errors.New("subject code is required")
	}
	var subjectID int64
	for _, sub := range s.data.Subjects {
		if strings.EqualFold(sub.Code, subjectCode) {
			subjectID = sub.ID
			break
		}
	}
	if subjectID == 0 {
		return 0, fmt.Errorf("unknown subject code: %s", subjectCode)
	}
	if len(rows) == 0 {
		return 0, errors.New("empty questions payload")
	}

	oldQuestionIDs := map[int64]struct{}{}
	kept := make([]models.Question, 0, len(s.data.Questions))
	for _, q := range s.data.Questions {
		if q.SubjectID == subjectID {
			oldQuestionIDs[q.ID] = struct{}{}
			continue
		}
		kept = append(kept, q)
	}
	s.data.Questions = kept

	filteredSQ := make([]models.SessionQuestion, 0, len(s.data.SessionQuestions))
	for _, sq := range s.data.SessionQuestions {
		if _, ok := oldQuestionIDs[sq.QuestionID]; ok {
			continue
		}
		filteredSQ = append(filteredSQ, sq)
	}
	s.data.SessionQuestions = filteredSQ

	filteredAns := make([]models.Answer, 0, len(s.data.Answers))
	for _, a := range s.data.Answers {
		if _, ok := oldQuestionIDs[a.QuestionID]; ok {
			continue
		}
		filteredAns = append(filteredAns, a)
	}
	s.data.Answers = filteredAns

	nextID := maxQuestionID(s.data.Questions) + 1
	inserted := 0
	for _, in := range rows {
		text := strings.TrimSpace(in.Text)
		if text == "" {
			continue
		}
		correct, ok := normalizeOptionLetter(in.CorrectOption)
		if !ok {
			continue
		}
		q := models.Question{
			ID:            nextID,
			SubjectID:     subjectID,
			Text:          text,
			OptionA:       strings.TrimSpace(in.OptionA),
			OptionB:       strings.TrimSpace(in.OptionB),
			OptionC:       strings.TrimSpace(in.OptionC),
			OptionD:       strings.TrimSpace(in.OptionD),
			ImagePath:     normalizeImagePath(in.ImagePath),
			CorrectOption: correct,
			Difficulty:    1,
			CreatedAt:     time.Now(),
		}
		if in.Difficulty > 0 {
			q.Difficulty = in.Difficulty
		}
		s.data.Questions = append(s.data.Questions, q)
		nextID++
		inserted++
	}
	if inserted == 0 {
		return 0, errors.New("no valid questions imported")
	}
	return inserted, s.persistLocked()
}

func (s *FileStore) load() error {
	if err := s.loadData(); err != nil {
		return err
	}
	if len(s.data.Subjects) == 0 || len(s.data.Questions) == 0 || !hasQuestionImages(s.data.Questions) {
		if err := s.loadQuestionsSeed(); err != nil {
			return err
		}
	}
	if len(s.data.Majors) == 0 || len(s.data.HistoryScores) == 0 || !hasActiveMajors(s.data.Majors) {
		if err := s.loadMajorsFromCSV(); err != nil {
			return err
		}
	}
	// Keep majors catalog in sync with grouping CSV even when store.json already exists.
	s.syncMajorsFromGroupingCSV()
	return s.persistLocked()
}

func (s *FileStore) loadData() error {
	path := filepath.Join(s.dir, "store.json")
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	return json.Unmarshal(b, &s.data)
}

func (s *FileStore) persistLocked() error {
	path := filepath.Join(s.dir, "store.json")
	b, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (s *FileStore) loadQuestionsSeed() error {
	seedPath := resolvePath(filepath.Join("data", "sample", "questions_seed.json"))
	b, err := os.ReadFile(seedPath)
	if err != nil {
		return err
	}
	var items []struct {
		SubjectCode string `json:"subject_code"`
		Text        string `json:"text"`
		OptionA     string `json:"option_a"`
		OptionB     string `json:"option_b"`
		OptionC     string `json:"option_c"`
		OptionD     string `json:"option_d"`
		Correct     string `json:"correct_option"`
		Difficulty  int    `json:"difficulty"`
	}
	if err := json.Unmarshal(b, &items); err != nil {
		return err
	}
	s.data.Subjects = []models.Subject{
		{ID: 1, Code: "TJ", Title: "Тоҷикӣ"},
		{ID: 2, Code: "MATH", Title: "Математика"},
		{ID: 3, Code: "CHEM", Title: "Химия"},
		{ID: 4, Code: "PHYS", Title: "Физика"},
	}
	subByCode := map[string]int64{}
	for _, sub := range s.data.Subjects {
		subByCode[sub.Code] = sub.ID
	}
	var out []models.Question
	var id int64 = 1
	for _, q := range items {
		// MATH and PHYS are sourced from dedicated CSV datasets.
		if q.SubjectCode == "MATH" || q.SubjectCode == "PHYS" {
			continue
		}
		sid := subByCode[q.SubjectCode]
		if sid == 0 || q.Text == "" {
			continue
		}
		out = append(out, models.Question{
			ID:            id,
			SubjectID:     sid,
			Text:          q.Text,
			OptionA:       q.OptionA,
			OptionB:       q.OptionB,
			OptionC:       q.OptionC,
			OptionD:       q.OptionD,
			CorrectOption: q.Correct,
			Difficulty:    q.Difficulty,
			CreatedAt:     time.Now(),
		})
		id++
	}
	s.data.Questions = out
	if err := s.loadQuestionsFromCSV("data/ntc-tj (TajLanguage) (2).csv", "TJ"); err != nil {
		return err
	}
	if err := s.loadQuestionsFromCSV("data/Mathematics(100).csv", "MATH"); err != nil {
		return err
	}
	if err := s.loadQuestionsFromCSV("data/ХИМИЯ ТЕСТ.csv", "CHEM"); err != nil {
		return err
	}
	if err := s.loadQuestionsFromCSV("data/Physics(100).csv", "PHYS"); err != nil {
		return err
	}
	return nil
}

func (s *FileStore) loadQuestionsFromCSV(path, subjectCode string) error {
	records, err := readCSV(resolvePath(path), ';')
	if err != nil {
		return err
	}
	subID := int64(0)
	for _, sub := range s.data.Subjects {
		if sub.Code == subjectCode {
			subID = sub.ID
			break
		}
	}
	if subID == 0 {
		return errors.New("unknown subject: " + subjectCode)
	}
	nextID := maxQuestionID(s.data.Questions) + 1
	for i, rec := range records {
		if i == 0 {
			continue
		}
		if len(rec) < 7 {
			continue
		}
		text := strings.TrimSpace(rec[1])
		if text == "" {
			continue
		}
		optA := stripOptionPrefix(rec[2])
		optB := stripOptionPrefix(rec[3])
		optC := stripOptionPrefix(rec[4])
		optD := stripOptionPrefix(rec[5])
		ansRaw := strings.TrimSpace(rec[6])
		ans, ok := normalizeOptionLetter(ansRaw)
		if !ok {
			continue
		}
		imagePath := ""
		if len(rec) > 7 {
			imagePath = normalizeImagePath(rec[7])
		}
		s.data.Questions = append(s.data.Questions, models.Question{
			ID:            nextID,
			SubjectID:     subID,
			Text:          text,
			OptionA:       optA,
			OptionB:       optB,
			OptionC:       optC,
			OptionD:       optD,
			ImagePath:     imagePath,
			CorrectOption: ans,
			Difficulty:    1,
			CreatedAt:     time.Now(),
		})
		nextID++
	}
	return nil
}

func maxQuestionID(list []models.Question) int64 {
	var max int64
	for _, q := range list {
		if q.ID > max {
			max = q.ID
		}
	}
	return max
}

func normalizeOptionLetter(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", false
	}
	letter := s
	if idx := strings.Index(s, ")"); idx > 0 {
		letter = s[:idx]
	}
	letter = strings.TrimSpace(letter)
	if letter == "" {
		return "", false
	}
	r := []rune(letter)
	if len(r) == 0 {
		return "", false
	}
	switch strings.ToUpper(string(r[0])) {
	case "A", "А":
		return "A", true
	case "B", "В":
		return "B", true
	case "C", "С":
		return "C", true
	case "D", "Д":
		return "D", true
	default:
		return "", false
	}
}

func stripOptionPrefix(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	if idx := strings.Index(s, ")"); idx > 0 && idx < len(s)-1 {
		letter := strings.TrimSpace(s[:idx])
		if _, ok := normalizeOptionLetter(letter); ok {
			return strings.TrimSpace(s[idx+1:])
		}
	}
	return s
}

func normalizeImagePath(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}
	v = strings.ReplaceAll(v, "\\", "/")
	v = strings.TrimPrefix(v, "./")
	v = strings.TrimPrefix(v, "/")
	if strings.HasPrefix(v, "data/") {
		return "/" + v
	}
	return "/data/" + v
}

func (s *FileStore) loadMajorsFromCSV() error {
	groupingPath := resolvePath(filepath.Join("data", "Гурухбандии ихтисосхо.csv"))
	dttPath := resolvePath(filepath.Join("data", "ДТТ М.С. Осим 2025-26 .csv"))
	groupingMajors, _ := parseGroupingMajorsCSV(groupingPath)
	subgroupByCode := map[string]string{}
	for code, info := range groupingMajors {
		subgroupByCode[code] = info.Subgroup
	}
	majors, _ := parseDTTCSV(dttPath, subgroupByCode)
	if len(majors) == 0 {
		majors = parseDTTCSVLoose(dttPath, subgroupByCode)
	}
	// Ensure specialties from grouping CSV are present as active majors too.
	for code, info := range groupingMajors {
		if cur, ok := majors[code]; ok {
			if cur.Title == "" && info.Title != "" {
				cur.Title = info.Title
			}
			if cur.Subgroup == "" && info.Subgroup != "" {
				cur.Subgroup = info.Subgroup
			}
			if !cur.Active {
				cur.Active = true
			}
			majors[code] = cur
			continue
		}
		majors[code] = majorInfo{
			Title:    info.Title,
			Subgroup: info.Subgroup,
			Active:   true,
		}
	}

	stats := map[int]map[string]*stat{}
	_ = parseBalhoCSV(resolvePath(filepath.Join("data", "balho_2022.csv")), 2022, majors, stats)
	_ = parseBalhoCSV(resolvePath(filepath.Join("data", "balho_2023.csv")), 2023, majors, stats)
	_ = parseBalhoCSV(resolvePath(filepath.Join("data", "balho_2024.csv")), 2024, majors, stats)

	for code, info := range majors {
		if info.Subgroup == "" {
			if sg := subgroupByCode[code]; sg != "" {
				info.Subgroup = sg
				majors[code] = info
			}
		}
	}

	codes := make([]string, 0, len(majors))
	for code := range majors {
		codes = append(codes, code)
	}
	sort.Strings(codes)

	for _, code := range codes {
		info := majors[code]
		row := models.ImportRow{
			MajorCode: code,
			Title:     info.Title,
			Subgroup:  info.Subgroup,
			IsActive:  &info.Active,
		}
		m, _ := s.UpsertMajor(context.Background(), row)
		years := make([]int, 0, len(stats))
		for y := range stats {
			years = append(years, y)
		}
		sort.Ints(years)
		for _, y := range years {
			sv := stats[y][code]
			if sv == nil || sv.Count == 0 {
				continue
			}
			_ = s.UpsertHistoryScore(context.Background(), m.ID, models.ImportRow{
				Year:     y,
				MinScore: sv.Min,
				AvgScore: sv.Sum / float64(sv.Count),
				MaxScore: sv.Max,
			})
		}
	}
	return nil
}

func (s *FileStore) syncMajorsFromGroupingCSV() {
	groupingPath := resolvePath(filepath.Join("data", "Гурухбандии ихтисосхо.csv"))
	groupingMajors, err := parseGroupingMajorsCSV(groupingPath)
	if err != nil || len(groupingMajors) == 0 {
		return
	}
	byCode := map[string]int{}
	for i, m := range s.data.Majors {
		byCode[m.Code] = i
	}
	for code, info := range groupingMajors {
		if i, ok := byCode[code]; ok {
			if info.Title != "" {
				s.data.Majors[i].Title = info.Title
			}
			if info.Subgroup != "" {
				s.data.Majors[i].Subgroup = info.Subgroup
			}
			s.data.Majors[i].IsActive = true
			continue
		}
		s.data.Majors = append(s.data.Majors, models.Major{
			ID:        s.nextMajorID(),
			Code:      code,
			Title:     info.Title,
			Subgroup:  info.Subgroup,
			Cluster:   1,
			IsActive:  true,
			CreatedAt: time.Now(),
		})
	}
}

func (s *FileStore) nextApplicantID() int64       { return nextIDApplicants(s.data.Applicants) }
func (s *FileStore) nextTestSessionID() int64     { return nextIDSessions(s.data.TestSessions) }
func (s *FileStore) nextTestScoreID() int64       { return nextIDScores(s.data.TestScores) }
func (s *FileStore) nextRecommendationID() int64  { return nextIDRecs(s.data.Recommendations) }
func (s *FileStore) nextMajorID() int64           { return nextIDMajors(s.data.Majors) }
func (s *FileStore) nextMajorProfileID() int64    { return nextIDProfiles(s.data.MajorProfiles) }
func (s *FileStore) nextHistoryScoreID() int64    { return nextIDHistory(s.data.HistoryScores) }

func nextIDApplicants(list []models.Applicant) int64 {
	var max int64
	for _, v := range list {
		if v.ID > max {
			max = v.ID
		}
	}
	return max + 1
}

func nextIDSessions(list []models.TestSession) int64 {
	var max int64
	for _, v := range list {
		if v.ID > max {
			max = v.ID
		}
	}
	return max + 1
}

func nextIDScores(list []models.TestScore) int64 {
	var max int64
	for _, v := range list {
		if v.ID > max {
			max = v.ID
		}
	}
	return max + 1
}

func nextIDRecs(list []models.Recommendation) int64 {
	var max int64
	for _, v := range list {
		if v.ID > max {
			max = v.ID
		}
	}
	return max + 1
}

func nextIDMajors(list []models.Major) int64 {
	var max int64
	for _, v := range list {
		if v.ID > max {
			max = v.ID
		}
	}
	return max + 1
}

func nextIDProfiles(list []models.MajorProfile) int64 {
	var max int64
	for _, v := range list {
		if v.ID > max {
			max = v.ID
		}
	}
	return max + 1
}

func nextIDHistory(list []models.HistoryScore) int64 {
	var max int64
	for _, v := range list {
		if v.ID > max {
			max = v.ID
		}
	}
	return max + 1
}

type stat struct {
	Min   float64
	Max   float64
	Sum   float64
	Count int
}

type majorInfo struct {
	Title    string
	Subgroup string
	Active   bool
}

func parseGroupingCSV(path string) (map[string]string, error) {
	records, err := readCSV(path, ';')
	if err != nil {
		return nil, err
	}
	subgroupByCode := map[string]string{}
	var currentGroup string
	var currentLabel string
	for _, rec := range records {
		if len(rec) < 2 {
			continue
		}
		col0 := strings.TrimSpace(rec[0])
		if col0 != "" {
			currentGroup = col0
		}
		code := strings.TrimSpace(rec[1])
		if code == "" {
			continue
		}
		label := lastNonEmpty(rec)
		if label != "" {
			currentLabel = label
		}
		subgroup := currentLabel
		if subgroup == "" {
			subgroup = currentGroup
		}
		if subgroup != "" {
			subgroupByCode[code] = subgroup
		}
	}
	return subgroupByCode, nil
}

func parseGroupingMajorsCSV(path string) (map[string]majorInfo, error) {
	records, err := readCSV(path, ';')
	if err != nil {
		return nil, err
	}
	out := map[string]majorInfo{}
	var currentLabel string
	for _, rec := range records {
		if len(rec) < 3 {
			continue
		}
		code := strings.TrimSpace(rec[1])
		title := strings.TrimSpace(rec[2])
		if code == "" || title == "" {
			continue
		}
		label := lastNonEmpty(rec)
		if label != "" {
			lower := strings.ToLower(label)
			if strings.Contains(lower, "зерг") {
				currentLabel = label
			}
		}
		subgroup := currentLabel
		if len(rec) > 7 {
			if explicit := strings.TrimSpace(rec[7]); explicit != "" {
				subgroup = explicit
			}
		}
		out[code] = majorInfo{
			Title:    title,
			Subgroup: subgroup,
			Active:   true,
		}
	}
	return out, nil
}

func parseDTTCSV(path string, subgroupByCode map[string]string) (map[string]majorInfo, error) {
	records, err := readCSV(path, ';')
	if err != nil {
		return nil, err
	}
	groupRe := regexp.MustCompile(`(?i)Гурӯҳи ихтисосҳои\s*(\d+)-ум`)
	currentGroup := 0
	majors := map[string]majorInfo{}

	for _, rec := range records {
		for _, v := range rec {
			v = strings.TrimSpace(v)
			m := groupRe.FindStringSubmatch(v)
			if len(m) == 2 {
				if n, err := strconv.Atoi(m[1]); err == nil {
					currentGroup = n
				}
			}
		}
		if len(rec) < 3 {
			continue
		}
		code := strings.TrimSpace(rec[1])
		title := strings.TrimSpace(rec[2])
		if code == "" || title == "" {
			continue
		}
		if currentGroup != 1 {
			continue
		}
		subgroup := ""
		if len(rec) > 3 {
			subgroup = strings.TrimSpace(rec[3])
			if subgroup == "-" {
				subgroup = ""
			}
		}
		if subgroupByCode[code] != "" {
			subgroup = subgroupByCode[code]
		}
		majors[code] = majorInfo{
			Title:    title,
			Subgroup: subgroup,
			Active:   true,
		}
	}
	return majors, nil
}

func parseDTTCSVLoose(path string, subgroupByCode map[string]string) map[string]majorInfo {
	records := map[string]majorInfo{}
	b, err := os.ReadFile(resolvePath(path))
	if err != nil {
		return records
	}
	b = trimBOM(b)
	if !utf8.Valid(b) {
		if decoded, err := charmap.Windows1251.NewDecoder().Bytes(b); err == nil {
			b = decoded
		}
	}
	text := string(b)
	groupRe := regexp.MustCompile(`(?i)Гурӯҳи ихтисосҳои\s*(\d+)-ум`)
	currentGroup := 0
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if m := groupRe.FindStringSubmatch(line); len(m) == 2 {
			if n, err := strconv.Atoi(m[1]); err == nil {
				currentGroup = n
			}
		}
		if currentGroup != 1 {
			continue
		}
		parts := strings.Split(line, ";")
		if len(parts) < 3 {
			continue
		}
		code := strings.TrimSpace(parts[1])
		title := strings.TrimSpace(parts[2])
		if code == "" || title == "" {
			continue
		}
		subgroup := ""
		if len(parts) > 3 {
			subgroup = strings.TrimSpace(parts[3])
			if subgroup == "-" {
				subgroup = ""
			}
		}
		if subgroupByCode[code] != "" {
			subgroup = subgroupByCode[code]
		}
		records[code] = majorInfo{Title: title, Subgroup: subgroup, Active: true}
	}
	return records
}

func parseBalhoCSV(path string, year int, majors map[string]majorInfo, stats map[int]map[string]*stat) error {
	records, err := readCSV(path, ';')
	if err != nil {
		return err
	}
	if _, ok := stats[year]; !ok {
		stats[year] = map[string]*stat{}
	}
	for i, rec := range records {
		if i == 0 {
			continue
		}
		if len(rec) < 10 {
			continue
		}
		code := strings.TrimSpace(rec[1])
		title := strings.TrimSpace(rec[2])
		totalRaw := strings.TrimSpace(rec[9])
		if code == "" || totalRaw == "" {
			continue
		}
		total, err := parseDecimal(totalRaw)
		if err != nil {
			continue
		}
		if _, ok := majors[code]; !ok {
			majors[code] = majorInfo{Title: title, Active: false}
		} else if majors[code].Title == "" {
			info := majors[code]
			info.Title = title
			majors[code] = info
		}
		s := stats[year][code]
		if s == nil {
			stats[year][code] = &stat{Min: total, Max: total, Sum: total, Count: 1}
			continue
		}
		if total < s.Min {
			s.Min = total
		}
		if total > s.Max {
			s.Max = total
		}
		s.Sum += total
		s.Count++
	}
	return nil
}

func parseDecimal(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, errors.New("empty")
	}
	s = strings.ReplaceAll(s, ",", ".")
	return strconv.ParseFloat(s, 64)
}

func readCSV(path string, comma rune) ([][]string, error) {
	path = resolvePath(path)
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	b = trimBOM(b)
	if !utf8.Valid(b) {
		if decoded, err := charmap.Windows1251.NewDecoder().Bytes(b); err == nil {
			b = decoded
		}
	}
	r := csv.NewReader(strings.NewReader(string(b)))
	r.Comma = comma
	r.TrimLeadingSpace = true
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	return r.ReadAll()
}

func trimBOM(b []byte) []byte {
	if len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		return b[3:]
	}
	return b
}

func lastNonEmpty(rec []string) string {
	for i := len(rec) - 1; i >= 0; i-- {
		v := strings.TrimSpace(rec[i])
		if v != "" {
			return v
		}
	}
	return ""
}

func hasActiveMajors(list []models.Major) bool {
	for _, m := range list {
		if m.IsActive {
			return true
		}
	}
	return false
}

func hasQuestionImages(list []models.Question) bool {
	for _, q := range list {
		if strings.TrimSpace(q.ImagePath) != "" {
			return true
		}
	}
	return false
}

func resolvePath(rel string) string {
	if filepath.IsAbs(rel) {
		return rel
	}
	if _, err := os.Stat(rel); err == nil {
		return rel
	}
	if root := findProjectRoot(); root != "" {
		p := filepath.Join(root, rel)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return rel
}

func findProjectRoot() string {
	wd, err := os.Getwd()
	if err != nil {
		return ""
	}
	dir := wd
	for i := 0; i < 6; i++ {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}
