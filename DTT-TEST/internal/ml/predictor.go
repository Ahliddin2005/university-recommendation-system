package ml

import (
	"math"
	"sort"
)

const (
	HistoricalFitWeight     = 0.7
	ProfileSimilarityWeight = 0.3
)

// FinalScore combines historical-fit and profile-similarity scores.
func FinalScore(historicalFit, profileSimilarity float64) float64 {
	return HistoricalFitWeight*historicalFit + ProfileSimilarityWeight*profileSimilarity
}

type SpecialtyPrediction struct {
	MajorID           int64
	MajorCode         string
	MajorTitle        string
	MajorSubgroup     string
	HistoricalFit     float64
	ProfileSimilarity float64
	Final             float64
}

// RankPredictions sorts descending by final score and applies optional top-N cutoff.
func RankPredictions(list []SpecialtyPrediction, topN int) []SpecialtyPrediction {
	out := append([]SpecialtyPrediction(nil), list...)
	sort.Slice(out, func(i, j int) bool {
		return out[i].Final > out[j].Final
	})
	if topN > 0 && len(out) > topN {
		return out[:topN]
	}
	return out
}

func clamp(minV, maxV, v float64) float64 {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
