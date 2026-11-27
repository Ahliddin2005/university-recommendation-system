package ml

import "testing"

func TestCleanSubjectScoresClamp(t *testing.T) {
	in := SubjectScores{TJ: -10, MATH: 150, CHEM: 50, PHYS: 100}
	out := CleanSubjectScores(in)
	if out.TJ != 0 {
		t.Fatalf("TJ expected 0, got %v", out.TJ)
	}
	if out.MATH != 100 {
		t.Fatalf("MATH expected 100, got %v", out.MATH)
	}
	if out.CHEM != 50 {
		t.Fatalf("CHEM expected 50, got %v", out.CHEM)
	}
	if out.PHYS != 100 {
		t.Fatalf("PHYS expected 100, got %v", out.PHYS)
	}
}

func TestFinalScore(t *testing.T) {
	got := FinalScore(0.8, 0.5)
	want := 0.71
	if got != want {
		t.Fatalf("expected %v, got %v", want, got)
	}
}

func TestBuildApplicantProfile(t *testing.T) {
	p := BuildApplicantProfile(SubjectScores{TJ: 70, MATH: 80, CHEM: 90, PHYS: 100})
	if p.Normalized[0] != 0.7 || p.Normalized[3] != 1.0 {
		t.Fatalf("unexpected normalized profile: %#v", p.Normalized)
	}
}

func TestPredictTop(t *testing.T) {
	model := &AdmissionModel{
		SubjectScales: [4]float64{100, 100, 100, 100},
		Regression: LinearRegression{
			Intercept: 0,
			WTJ:       1,
			WMATH:     1,
			WCHEM:     1,
			WPHYS:     1,
		},
		Majors: map[string]MajorDistribution{
			"A": {
				Code:      "A",
				Name:      "Alpha",
				P25:       150,
				P50:       200,
				P75:       250,
				Max:       300,
				MeanShare: [4]float64{0.25, 0.25, 0.25, 0.25},
			},
		},
	}
	out := model.PredictTop(ForecastInput{TJ: 80, MATH: 80, CHEM: 80, PHYS: 80}, 5)
	if len(out) != 1 {
		t.Fatalf("expected 1 result, got %d", len(out))
	}
	if out[0].MajorCode != "A" {
		t.Fatalf("unexpected major: %s", out[0].MajorCode)
	}
	if out[0].PredictedTotal <= 0 {
		t.Fatalf("expected positive total, got %v", out[0].PredictedTotal)
	}
}
