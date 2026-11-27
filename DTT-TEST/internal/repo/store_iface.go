package repo

import (
	"context"

	"dtt-assessment/internal/models"
)

type Store interface {
	CreateApplicant(ctx context.Context, fullName, phone string) (models.Applicant, error)
	GetApplicant(ctx context.Context, id int64) (models.Applicant, error)
	CreateTestScore(ctx context.Context, ts models.TestScore) (models.TestScore, error)
	GetLatestTestScore(ctx context.Context, applicantID int64) (models.TestScore, error)
	CreateTestSession(ctx context.Context, applicantID int64, durationMinutes int) (models.TestSession, error)
	GetSession(ctx context.Context, sessionID int64) (models.TestSession, error)
	EnsureSessionQuestions(ctx context.Context, sessionID int64) error
	ListSubjects(ctx context.Context) ([]models.Subject, error)
	ListSessionQuestions(ctx context.Context, sessionID int64) ([]models.Question, error)
	ListSessionAnswers(ctx context.Context, sessionID int64) ([]models.Question, map[int64]models.Answer, error)
	QuestionInSession(ctx context.Context, sessionID, questionID int64) (bool, error)
	UpsertAnswer(ctx context.Context, sessionID, questionID int64, chosen string) error
	GetSessionScores(ctx context.Context, sessionID int64) ([]SessionScoreRow, error)
	FinishSession(ctx context.Context, sessionID int64) error
	ListMajors(ctx context.Context) ([]models.Major, error)
	GetMajorProfiles(ctx context.Context, majorIDs []int64) (map[int64]models.MajorProfile, error)
	GetHistoryScores(ctx context.Context, majorIDs []int64) (map[int64][]models.HistoryScore, error)
	CreateRecommendations(ctx context.Context, recs []models.Recommendation) error
	UpsertMajor(ctx context.Context, row models.ImportRow) (models.Major, error)
	UpsertMajorProfile(ctx context.Context, majorID int64, row models.ImportRow) error
	UpsertHistoryScore(ctx context.Context, majorID int64, row models.ImportRow) error
	ListSubgroupRules(ctx context.Context) ([]models.SubgroupRule, error)
	ReplaceSubgroupRules(ctx context.Context, rules []models.SubgroupRule) error
	ResetHistory(ctx context.Context) error
}
