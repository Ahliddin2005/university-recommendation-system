package service

import (
	"testing"

	"dtt-assessment/internal/models"
)

func TestComputeFitScoreRanges(t *testing.T) {
	min, avg, max := 40.0, 60.0, 90.0
	if v := ComputeFitScore(20, min, avg, max); v < 0 || v > 0.3 {
		t.Fatalf("expected low fit score, got %v", v)
	}
	if v := ComputeFitScore(50, min, avg, max); v < 0.3 || v > 0.7 {
		t.Fatalf("expected mid fit score, got %v", v)
	}
	if v := ComputeFitScore(80, min, avg, max); v < 0.7 || v > 1.0 {
		t.Fatalf("expected high fit score, got %v", v)
	}
}

func TestProfileMatch(t *testing.T) {
	s := ApplicantScores{Tajik: 80, Math: 90, Chemistry: 70, Physics: 85}
	p := models.MajorProfile{WTajik: 0.15, WMath: 0.35, WChem: 0.2, WPhys: 0.3}
	v := ComputeProfileMatch(s, p)
	if v <= 0.8 {
		t.Fatalf("expected high profile match, got %v", v)
	}
}

func TestBuildRecommendationsTopN(t *testing.T) {
	majors := []models.MajorStats{
		{Major: models.Major{ID: 1, Code: "IT-01", Title: "IT", Subgroup: "IT"}, MinScore: 40, AvgScore: 60, MaxScore: 90,
			Profile: models.MajorProfile{WTajik: 0.1, WMath: 0.45, WChem: 0.1, WPhys: 0.35}},
		{Major: models.Major{ID: 2, Code: "CH-01", Title: "Chem", Subgroup: "Chem"}, MinScore: 30, AvgScore: 50, MaxScore: 80,
			Profile: models.MajorProfile{WTajik: 0.1, WMath: 0.2, WChem: 0.5, WPhys: 0.2}},
	}
	out := BuildRecommendations(ApplicantScores{Tajik: 70, Math: 90, Chemistry: 60, Physics: 85}, majors, nil, 1)
	if len(out.Recommendations) != 1 {
		t.Fatalf("expected top 1, got %d", len(out.Recommendations))
	}
}
