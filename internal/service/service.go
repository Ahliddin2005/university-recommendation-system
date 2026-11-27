package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"time"

	"dtt-assessment/internal/ml"
	"dtt-assessment/internal/models"
	"dtt-assessment/internal/reco"
	"dtt-assessment/internal/repo"
)

type Service struct {
	Store            repo.Store
	Engine           *reco.Engine
	AdmissionModel   *ml.AdmissionModel
	FreeRangesByYear map[string]map[int]AdmissionRange
}

type questionImporter interface {
	ReplaceSubjectQuestions(ctx context.Context, subjectCode string, rows []models.QuestionImportRow) (int, error)
}

func New(store repo.Store, engine *reco.Engine, admissionModel *ml.AdmissionModel) *Service {
	return &Service{Store: store, Engine: engine, AdmissionModel: admissionModel}
}

func (s *Service) applyFreeRanges(recs []RecommendationResult) {
	if len(s.FreeRangesByYear) == 0 {
		return
	}
	for i := range recs {
		yearsMap, ok := s.FreeRangesByYear[recs[i].MajorCode]
		if !ok {
			continue
		}

		years := make([]int, 0, len(yearsMap))
		for y := range yearsMap {
			years = append(years, y)
		}
		sort.Ints(years)

		first := true
		for _, y := range years {
			rng := yearsMap[y]
			recs[i].FreeByYear = append(recs[i].FreeByYear, FreeYearRange{
				Year:     y,
				MinScore: round2(rng.Min),
				MaxScore: round2(rng.Max),
			})
			if first {
				recs[i].FreeMinScore = round2(rng.Min)
				recs[i].FreeMaxScore = round2(rng.Max)
				first = false
				continue
			}
			if rng.Min < recs[i].FreeMinScore {
				recs[i].FreeMinScore = round2(rng.Min)
			}
			if rng.Max > recs[i].FreeMaxScore {
				recs[i].FreeMaxScore = round2(rng.Max)
			}
		}
	}
}

func (s *Service) CreateApplicant(ctx context.Context, fullName, phone string) (models.Applicant, error) {
	return s.Store.CreateApplicant(ctx, fullName, phone)
}

func (s *Service) StartTest(ctx context.Context, applicantID int64) (models.TestSession, error) {
	session, err := s.Store.CreateTestSession(ctx, applicantID, 40)
	if err != nil {
		return models.TestSession{}, err
	}
	if err := s.Store.EnsureSessionQuestions(ctx, session.ID); err != nil {
		return models.TestSession{}, err
	}
	return session, nil
}

func (s *Service) GetSessionQuestions(ctx context.Context, sessionID int64) ([]models.Question, error) {
	session, err := s.Store.GetSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if session.Status != "IN_PROGRESS" {
		return nil, fmt.Errorf("session is not active")
	}
	if time.Now().After(session.ExpiresAt) {
		return nil, fmt.Errorf("session expired")
	}
	if err := s.Store.EnsureSessionQuestions(ctx, sessionID); err != nil {
		return nil, err
	}
	return s.Store.ListSessionQuestions(ctx, sessionID)
}

func (s *Service) GetSessionAnswers(ctx context.Context, sessionID int64) ([]models.Question, map[int64]models.Answer, error) {
	session, err := s.Store.GetSession(ctx, sessionID)
	if err != nil {
		return nil, nil, err
	}
	if session.Status != "FINISHED" {
		return nil, nil, fmt.Errorf("session is not finished")
	}
	return s.Store.ListSessionAnswers(ctx, sessionID)
}

func (s *Service) SubmitAnswer(ctx context.Context, sessionID, questionID int64, chosen string) error {
	session, err := s.Store.GetSession(ctx, sessionID)
	if err != nil {
		return err
	}
	if session.Status != "IN_PROGRESS" {
		return fmt.Errorf("session is not active")
	}
	if time.Now().After(session.ExpiresAt) {
		return fmt.Errorf("session expired")
	}
	ok, err := s.Store.QuestionInSession(ctx, sessionID, questionID)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("question not in session")
	}
	return s.Store.UpsertAnswer(ctx, sessionID, questionID, chosen)
}

func (s *Service) FinishTest(ctx context.Context, sessionID int64) (models.TestScore, error) {
	session, err := s.Store.GetSession(ctx, sessionID)
	if err != nil {
		return models.TestScore{}, err
	}
	if session.Status != "IN_PROGRESS" {
		return models.TestScore{}, fmt.Errorf("session is not active")
	}

	rows, err := s.Store.GetSessionScores(ctx, sessionID)
	if err != nil {
		return models.TestScore{}, err
	}
	scoreMap := map[string]float64{}
	for _, r := range rows {
		if r.Total == 0 {
			scoreMap[r.SubjectCode] = 0
			continue
		}
		scoreMap[r.SubjectCode] = round2(float64(r.Correct) / float64(r.Total) * 100)
	}
	cleaned := ml.CleanSubjectScores(ml.SubjectScores{
		TJ:   scoreMap["TJ"],
		MATH: scoreMap["MATH"],
		CHEM: scoreMap["CHEM"],
		PHYS: scoreMap["PHYS"],
	})
	scores := ApplicantScores{
		Tajik:     cleaned.TJ,
		Math:      cleaned.MATH,
		Chemistry: cleaned.CHEM,
		Physics:   cleaned.PHYS,
	}
	total := ComputeWeightedTotal(scores, nil)
	ts, err := s.Store.CreateTestScore(ctx, models.TestScore{
		ApplicantID: session.ApplicantID,
		SessionID:   session.ID,
		Tajik:       scores.Tajik,
		Math:        scores.Math,
		Chemistry:   scores.Chemistry,
		Physics:     scores.Physics,
		Total:       total,
	})
	if err != nil {
		return models.TestScore{}, err
	}
	if err := s.Store.FinishSession(ctx, sessionID); err != nil {
		return ts, err
	}
	return ts, nil
}

func (s *Service) GetRecommendations(ctx context.Context, applicantID int64, topN int) (AlgorithmOutput, error) {
	ts, err := s.Store.GetLatestTestScore(ctx, applicantID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return AlgorithmOutput{}, fmt.Errorf("no test scores for applicant")
		}
		return AlgorithmOutput{}, err
	}

	profile := ml.BuildApplicantProfile(ml.SubjectScores{
		TJ:   ts.Tajik,
		MATH: ts.Math,
		CHEM: ts.Chemistry,
		PHYS: ts.Physics,
	})
	safeScores := ApplicantScores{
		Tajik:     profile.Raw.TJ,
		Math:      profile.Raw.MATH,
		Chemistry: profile.Raw.CHEM,
		Physics:   profile.Raw.PHYS,
	}
	if s.AdmissionModel != nil {
		preds := s.AdmissionModel.PredictTop(ml.ForecastInput{
			TJ:   safeScores.Tajik,
			MATH: safeScores.Math,
			CHEM: safeScores.Chemistry,
			PHYS: safeScores.Physics,
		}, topN)
		if len(preds) > 0 {
			recs := make([]RecommendationResult, 0, len(preds))
			subgroup := ""
			subgroupCount := map[string]int{}
			for _, p := range preds {
				recs = append(recs, RecommendationResult{
					MajorID:       0,
					MajorCode:     p.MajorCode,
					MajorTitle:    p.MajorTitle,
					MajorSubgroup: p.MajorSubgroup,
					FinalScore:    round2(p.Probability / 100),
					FitScore:      round2(p.HistoricalFit / 100),
					ProfileMatch:  round2(p.ProfileSimilarity / 100),
					Reason:        "ML forecast from historical admission data",
				})
				if p.MajorSubgroup != "" {
					subgroupCount[p.MajorSubgroup]++
					if subgroup == "" || subgroupCount[p.MajorSubgroup] > subgroupCount[subgroup] {
						subgroup = p.MajorSubgroup
					}
				}
			}
			s.applyFreeRanges(recs)
			return AlgorithmOutput{
				ModelSource:     "ml",
				Subgroup:        subgroup,
				WeightedTotal:   round2(preds[0].PredictedTotal),
				Tajik:           round2(safeScores.Tajik),
				Math:            round2(safeScores.Math),
				Chemistry:       round2(safeScores.Chemistry),
				Physics:         round2(safeScores.Physics),
				Recommendations: recs,
			}, nil
		}
	}
	if s.Engine != nil {
		rec := s.Engine.Recommend(reco.Applicant{
			FullName: "",
			A1:       safeScores.Tajik,
			A2:       safeScores.Math,
			A3:       safeScores.Chemistry,
			A4:       safeScores.Physics,
		}, topN)
		recs := make([]RecommendationResult, 0, len(rec.Top))
		subgroup := rec.Subgroup
		for _, r := range rec.Top {
			recs = append(recs, RecommendationResult{
				MajorID:       0,
				MajorCode:     r.Code,
				MajorTitle:    r.Name,
				MajorSubgroup: r.Subgroup,
				FinalScore:    round2(r.FinalPercent / 100),
				FitScore:      round2(r.Fit / 100),
				ProfileMatch:  round2(r.ProfileMatch / 100),
				Reason:        r.Comment,
			})
		}
		s.applyFreeRanges(recs)
		return AlgorithmOutput{
			ModelSource:     "legacy_csv_engine",
			Subgroup:        subgroup,
			WeightedTotal:   round2(rec.Total),
			Tajik:           round2(safeScores.Tajik),
			Math:            round2(safeScores.Math),
			Chemistry:       round2(safeScores.Chemistry),
			Physics:         round2(safeScores.Physics),
			Recommendations: recs,
		}, nil
	}

	majors, err := s.Store.ListMajors(ctx)
	if err != nil {
		return AlgorithmOutput{}, err
	}
	majorIDs := make([]int64, 0, len(majors))
	for _, m := range majors {
		majorIDs = append(majorIDs, m.ID)
	}
	profiles, err := s.Store.GetMajorProfiles(ctx, majorIDs)
	if err != nil {
		return AlgorithmOutput{}, err
	}
	history, err := s.Store.GetHistoryScores(ctx, majorIDs)
	if err != nil {
		return AlgorithmOutput{}, err
	}
	stats := buildMajorStats(majors, profiles, history)
	rules, err := s.Store.ListSubgroupRules(ctx)
	if err != nil {
		return AlgorithmOutput{}, err
	}

	out := BuildRecommendations(safeScores, stats, rules, topN)
	s.applyFreeRanges(out.Recommendations)

	recs := make([]models.Recommendation, 0, len(out.Recommendations))
	for _, r := range out.Recommendations {
		recs = append(recs, models.Recommendation{
			ApplicantID:  applicantID,
			SessionID:    ts.SessionID,
			MajorID:      r.MajorID,
			FinalScore:   r.FinalScore,
			FitScore:     r.FitScore,
			ProfileMatch: r.ProfileMatch,
		})
	}
	if err := s.Store.CreateRecommendations(ctx, recs); err != nil {
		return out, err
	}
	out.ModelSource = "legacy_store"
	return out, nil
}

func (s *Service) ImportHistory(ctx context.Context, rows []models.ImportRow) (int, error) {
	count := 0
	for _, r := range rows {
		if r.MajorCode == "" || r.Year == 0 {
			return count, fmt.Errorf("major_code and year are required")
		}
		m, err := s.Store.UpsertMajor(ctx, r)
		if err != nil {
			return count, err
		}
		if err := s.Store.UpsertMajorProfile(ctx, m.ID, r); err != nil {
			return count, err
		}
		if err := s.Store.UpsertHistoryScore(ctx, m.ID, r); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

func (s *Service) ImportQuestions(ctx context.Context, subjectCode string, rows []models.QuestionImportRow) (int, error) {
	imp, ok := s.Store.(questionImporter)
	if !ok {
		return 0, fmt.Errorf("store does not support question import")
	}
	return imp.ReplaceSubjectQuestions(ctx, subjectCode, rows)
}

func buildMajorStats(majors []models.Major, profiles map[int64]models.MajorProfile, history map[int64][]models.HistoryScore) []models.MajorStats {
	stats := make([]models.MajorStats, 0, len(majors))
	for _, m := range majors {
		h := history[m.ID]
		min, avg, max, years := aggregateHistory(h)
		profile, ok := profiles[m.ID]
		if !ok {
			profile = models.MajorProfile{
				MajorID: m.ID,
				WTajik:  defaultWeights["tajik"],
				WMath:   defaultWeights["math"],
				WChem:   defaultWeights["chemistry"],
				WPhys:   defaultWeights["physics"],
			}
		}
		stats = append(stats, models.MajorStats{
			Major:        m,
			Profile:      profile,
			MinScore:     min,
			AvgScore:     avg,
			MaxScore:     max,
			HistoryYears: years,
		})
	}
	return stats
}

func aggregateHistory(list []models.HistoryScore) (float64, float64, float64, []int) {
	if len(list) == 0 {
		return 0, 0, 0, nil
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Year > list[j].Year })
	n := len(list)
	if n > 3 {
		n = 3
	}
	var min, avg, max float64
	var years []int
	for i := 0; i < n; i++ {
		min += list[i].MinScore
		avg += list[i].AvgScore
		max += list[i].MaxScore
		years = append(years, list[i].Year)
	}
	return min / float64(n), avg / float64(n), max / float64(n), years
}
