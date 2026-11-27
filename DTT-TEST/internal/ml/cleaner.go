package ml

import "math"

// SubjectScores stores applicant scores by subject in [0..100] scale.
type SubjectScores struct {
	TJ   float64
	MATH float64
	CHEM float64
	PHYS float64
}

// CleanSubjectScores removes NaN/Inf and clamps values into [0..100].
func CleanSubjectScores(in SubjectScores) SubjectScores {
	return SubjectScores{
		TJ:   clampScore(in.TJ),
		MATH: clampScore(in.MATH),
		CHEM: clampScore(in.CHEM),
		PHYS: clampScore(in.PHYS),
	}
}

// NormalizeSubjectScores converts [0..100] to [0..1].
func NormalizeSubjectScores(in SubjectScores) SubjectScores {
	clean := CleanSubjectScores(in)
	return SubjectScores{
		TJ:   clean.TJ / 100,
		MATH: clean.MATH / 100,
		CHEM: clean.CHEM / 100,
		PHYS: clean.PHYS / 100,
	}
}

func clampScore(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}
