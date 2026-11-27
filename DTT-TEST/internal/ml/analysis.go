package ml

import "math"

// ApplicantProfile is a compact vector representation of applicant knowledge.
type ApplicantProfile struct {
	Raw        SubjectScores
	Normalized [4]float64
}

func BuildApplicantProfile(scores SubjectScores) ApplicantProfile {
	clean := CleanSubjectScores(scores)
	norm := NormalizeSubjectScores(clean)
	return ApplicantProfile{
		Raw: clean,
		Normalized: [4]float64{
			norm.TJ,
			norm.MATH,
			norm.CHEM,
			norm.PHYS,
		},
	}
}

// Correlation computes Pearson correlation for two equal-length series.
func Correlation(xs, ys []float64) float64 {
	if len(xs) == 0 || len(xs) != len(ys) {
		return 0
	}
	var sumX, sumY float64
	for i := range xs {
		sumX += xs[i]
		sumY += ys[i]
	}
	meanX := sumX / float64(len(xs))
	meanY := sumY / float64(len(ys))

	var cov, varX, varY float64
	for i := range xs {
		dx := xs[i] - meanX
		dy := ys[i] - meanY
		cov += dx * dy
		varX += dx * dx
		varY += dy * dy
	}
	if varX == 0 || varY == 0 {
		return 0
	}
	return cov / math.Sqrt(varX*varY)
}
