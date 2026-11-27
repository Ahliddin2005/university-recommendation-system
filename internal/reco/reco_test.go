package reco

import (
	"testing"

	"dtt-assessment/internal/csvstore"
)

func TestProfileMatchCosine(t *testing.T) {
	a := Applicant{A1: 50, A2: 50, A3: 0, A4: 0}
	mean := [4]float64{0.5, 0.5, 0, 0}
	v := ProfileMatch(a, mean)
	if v < 0.99 {
		t.Fatalf("expected high cosine similarity, got %v", v)
	}
}

func TestTopNRanking(t *testing.T) {
	store := &csvstore.Store{
		HistoryByCode: map[string][]csvstore.HistoryRow{
			"A": {{Code: "A", Name: "A", A1: 10, A2: 10, A3: 10, A4: 10, Total: 40}},
			"B": {{Code: "B", Name: "B", A1: 1, A2: 1, A3: 1, A4: 1, Total: 4}},
		},
		Majors: map[string]csvstore.Major{
			"A": {Code: "A", Name: "Alpha"},
			"B": {Code: "B", Name: "Beta"},
		},
		MeanShares: map[string][4]float64{
			"A": {0.25, 0.25, 0.25, 0.25},
			"B": {0.25, 0.25, 0.25, 0.25},
		},
	}
	engine := &Engine{Store: store}
	res := engine.Recommend(Applicant{A1: 10, A2: 10, A3: 10, A4: 10}, 1)
	if len(res.Top) != 1 {
		t.Fatalf("expected top 1, got %d", len(res.Top))
	}
	if res.Top[0].Code != "A" {
		t.Fatalf("expected top A, got %s", res.Top[0].Code)
	}
}
