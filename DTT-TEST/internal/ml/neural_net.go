package ml

// NeuralNet is a placeholder for future NN integration.
// Current implementation delegates to baseline linear regression.
type NeuralNet struct {
	Baseline LinearRegression
}

func DefaultNeuralNet() NeuralNet {
	return NeuralNet{Baseline: DefaultLinearRegression()}
}

func (m NeuralNet) Predict(s SubjectScores) float64 {
	return m.Baseline.Predict(s)
}
