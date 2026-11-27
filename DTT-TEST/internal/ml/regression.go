package ml

import "math"

// LinearRegression is a light-weight scorer for admission probability.
// It is intentionally simple and can be replaced by a trained model later.
type LinearRegression struct {
	Intercept float64
	WTJ       float64
	WMATH     float64
	WCHEM     float64
	WPHYS     float64
}

func DefaultLinearRegression() LinearRegression {
	return LinearRegression{
		Intercept: 0,
		WTJ:       0.15,
		WMATH:     0.35,
		WCHEM:     0.20,
		WPHYS:     0.30,
	}
}

// Predict returns a raw score in the same scale as the training target.
func (m LinearRegression) Predict(s SubjectScores) float64 {
	clean := SubjectScores{
		TJ:   finiteOrZero(s.TJ),
		MATH: finiteOrZero(s.MATH),
		CHEM: finiteOrZero(s.CHEM),
		PHYS: finiteOrZero(s.PHYS),
	}
	return m.Intercept +
		clean.TJ*m.WTJ +
		clean.MATH*m.WMATH +
		clean.CHEM*m.WCHEM +
		clean.PHYS*m.WPHYS
}

func finiteOrZero(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}
