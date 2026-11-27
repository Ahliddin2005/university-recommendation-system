package service

import (
	"math"
	"sort"

	"dtt-assessment/internal/ml"
	"dtt-assessment/internal/models"
)

var defaultWeights = map[string]float64{
	"tajik":     0.15,
	"math":      0.35,
	"chemistry": 0.20,
	"physics":   0.30,
}

var defaultSubgroupRules = []models.SubgroupRule{
	{Name: "IT/Барномасозӣ", Subjects: []string{"math", "physics"}, MinSum: 1.40},
	{Name: "Муҳандисӣ/Энергетика", Subjects: []string{"physics"}, MinSum: 0.75},
	{Name: "Технологияи химиявӣ", Subjects: []string{"chemistry"}, MinSum: 0.75},
	{Name: "Илмҳои амалӣ", Subjects: []string{"tajik", "math", "chemistry", "physics"}, MinSum: 2.20},
}

type ApplicantScores struct {
	Tajik     float64
	Math      float64
	Chemistry float64
	Physics   float64
}

type FreeYearRange struct {
	Year     int     `json:"year"`
	MinScore float64 `json:"min_score"`
	MaxScore float64 `json:"max_score"`
}

type RecommendationResult struct {
	MajorID       int64           `json:"major_id"`
	MajorCode     string          `json:"major_code"`
	MajorTitle    string          `json:"major_title"`
	MajorSubgroup string          `json:"major_subgroup"`
	FreeByYear    []FreeYearRange `json:"free_by_year,omitempty"`
	FreeMinScore  float64         `json:"free_min_score,omitempty"`
	FreeMaxScore  float64         `json:"free_max_score,omitempty"`
	FinalScore    float64         `json:"final_score"`
	FitScore      float64         `json:"fit_score"`
	ProfileMatch  float64         `json:"profile_match"`
	Reason        string          `json:"reason"`
}

type AlgorithmOutput struct {
	ModelSource     string                 `json:"model_source,omitempty"`
	Subgroup        string                 `json:"subgroup"`
	WeightedTotal   float64                `json:"weighted_total"`
	Tajik           float64                `json:"tajik"`
	Math            float64                `json:"math"`
	Chemistry       float64                `json:"chemistry"`
	Physics         float64                `json:"physics"`
	Recommendations []RecommendationResult `json:"recommendations"`
}

func ComputeWeightedTotal(s ApplicantScores, weights map[string]float64) float64 {
	if weights == nil {
		weights = defaultWeights
	}
	return s.Tajik*weights["tajik"] +
		s.Math*weights["math"] +
		s.Chemistry*weights["chemistry"] +
		s.Physics*weights["physics"]
}

func ComputeFitScore(total, min, avg, max float64) float64 {
	if total <= 0 || max <= 0 {
		return 0
	}
	if total < min {
		return lerp(0, 0.3, clamp(total/min, 0, 1))
	}
	if total >= min && total < avg {
		if avg <= min {
			return 0.7
		}
		return lerp(0.3, 0.7, clamp((total-min)/(avg-min), 0, 1))
	}
	if max <= avg {
		return 1.0
	}
	return lerp(0.7, 1.0, clamp((total-avg)/(max-avg), 0, 1))
}

func ComputeProfileMatch(s ApplicantScores, profile models.MajorProfile) float64 {
	a := []float64{s.Tajik / 100, s.Math / 100, s.Chemistry / 100, s.Physics / 100}
	b := []float64{profile.WTajik, profile.WMath, profile.WChem, profile.WPhys}
	return cosineSimilarity(a, b)
}

func BuildRecommendations(scores ApplicantScores, majors []models.MajorStats, rules []models.SubgroupRule, topN int) AlgorithmOutput {
	total := ComputeWeightedTotal(scores, nil)
	subgroup := MatchSubgroup(scores, rules)

	recs := make([]RecommendationResult, 0, len(majors))
	for _, m := range majors {
		fit := ComputeFitScore(total, m.MinScore, m.AvgScore, m.MaxScore)
		profile := ComputeProfileMatch(scores, m.Profile)
		final := ml.FinalScore(fit, profile)
		recs = append(recs, RecommendationResult{
			MajorID:       m.Major.ID,
			MajorCode:     m.Major.Code,
			MajorTitle:    m.Major.Title,
			MajorSubgroup: m.Major.Subgroup,
			FinalScore:    round2(final),
			FitScore:      round2(fit),
			ProfileMatch:  round2(profile),
			Reason:        buildReason(fit, profile, m),
		})
	}
	sort.Slice(recs, func(i, j int) bool {
		return recs[i].FinalScore > recs[j].FinalScore
	})
	if topN > 0 && len(recs) > topN {
		recs = recs[:topN]
	}
	return AlgorithmOutput{
		Subgroup:        subgroup,
		WeightedTotal:   round2(total),
		Tajik:           round2(scores.Tajik),
		Math:            round2(scores.Math),
		Chemistry:       round2(scores.Chemistry),
		Physics:         round2(scores.Physics),
		Recommendations: recs,
	}
}

func MatchSubgroup(scores ApplicantScores, rules []models.SubgroupRule) string {
	if len(rules) == 0 {
		rules = defaultSubgroupRules
	}
	norm := map[string]float64{
		"tajik":     scores.Tajik / 100,
		"math":      scores.Math / 100,
		"chemistry": scores.Chemistry / 100,
		"physics":   scores.Physics / 100,
	}
	for _, r := range rules {
		sum := 0.0
		for _, s := range r.Subjects {
			sum += norm[s]
		}
		if sum >= r.MinSum {
			return r.Name
		}
	}
	return "Илмҳои амалӣ"
}

func buildReason(fit, profile float64, m models.MajorStats) string {
	switch {
	case fit >= 0.7 && profile >= 0.7:
		return "Холҳои умумӣ ва мувофиқати профил баланд аст."
	case fit >= 0.7:
		return "Холҳои умумӣ ба талаботи ихтисос хуб мувофиқ аст."
	case profile >= 0.7:
		return "Профили фанҳо ба ихтисос мувофиқ аст."
	default:
		return "Мутобиқати умумӣ ва профил миёна аст."
	}
}

func cosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	var dot, normA, normB float64
	for i := 0; i < len(a); i++ {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return clamp(dot/(math.Sqrt(normA)*math.Sqrt(normB)), 0, 1)
}

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

func clamp(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
