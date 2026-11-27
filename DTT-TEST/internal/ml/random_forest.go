package ml

// RandomForest is a placeholder for future tree-based model integration.
// Current implementation delegates to baseline linear regression.
type RandomForest struct {
	Baseline LinearRegression
}

func DefaultRandomForest() RandomForest {
	return RandomForest{Baseline: DefaultLinearRegression()}
}

func (m RandomForest) Predict(s SubjectScores) float64 {
	return m.Baseline.Predict(s)
}
