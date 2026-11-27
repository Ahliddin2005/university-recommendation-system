package reco

import (
	"math"
	"sort"
	"strings"

	"dtt-assessment/internal/csvstore"
	"dtt-assessment/internal/stats"
)

type Applicant struct {
	FullName string  `json:"full_name"`
	A1       float64 `json:"a1"`
	A2       float64 `json:"a2"`
	A3       float64 `json:"a3"`
	A4       float64 `json:"a4"`
}

type Recommendation struct {
	Code         string  `json:"code"`
	Name         string  `json:"name"`
	Subgroup     string  `json:"subgroup"`
	FinalPercent float64 `json:"final_percent"`
	Fit          float64 `json:"fit"`
	ProfileMatch float64 `json:"profile_match"`
	Comment      string  `json:"comment"`
}

type Result struct {
	Total    float64          `json:"total"`
	Subgroup string           `json:"subgroup"`
	Top      []Recommendation `json:"top"`
}

type Engine struct {
	Store *csvstore.Store
}

func (e *Engine) Recommend(a Applicant, topN int) Result {
	total := a.A1 + a.A2 + a.A3 + a.A4
	totals := csvstore.Totals(e.Store.HistoryByCode)
	out := make([]Recommendation, 0, len(totals))

	for code, list := range totals {
		if len(list) == 0 {
			continue
		}
		s := stats.Summarize(list)
		fit := FitScore(total, s)
		meanShare := e.Store.MeanShares[code]
		profile := ProfileMatch(a, meanShare)
		final := 0.7*fit + 0.3*profile

		name := ""
		subgroup := ""
		if m, ok := e.Store.Majors[code]; ok {
			name = m.Name
			subgroup = m.Subgroup
		} else if len(e.Store.HistoryByCode[code]) > 0 {
			name = e.Store.HistoryByCode[code][0].Name
		}

		out = append(out, Recommendation{
			Code:         code,
			Name:         name,
			Subgroup:     subgroup,
			FinalPercent: round(final * 100),
			Fit:          round(fit * 100),
			ProfileMatch: round(profile * 100),
			Comment:      buildComment(total, s, a, meanShare),
		})
	}

	sort.Slice(out, func(i, j int) bool { return out[i].FinalPercent > out[j].FinalPercent })
	if topN > 0 && len(out) > topN {
		out = out[:topN]
	}
	return Result{Total: round(total), Subgroup: pickSubgroup(out), Top: out}
}

func FitScore(total float64, s stats.Summary) float64 {
	if s.P25 == 0 && s.P50 == 0 && s.P75 == 0 {
		return 0
	}
	switch {
	case total < s.P25:
		if s.P25 == 0 {
			return 0
		}
		return clamp(0, 0.4, total/s.P25*0.4)
	case total < s.P50:
		return lerp(0.4, 0.6, norm(total, s.P25, s.P50))
	case total < s.P75:
		return lerp(0.6, 0.8, norm(total, s.P50, s.P75))
	default:
		upper := s.Max
		if upper <= s.P75 {
			return 1.0
		}
		return lerp(0.8, 1.0, norm(total, s.P75, upper))
	}
}

func ProfileMatch(a Applicant, meanShare [4]float64) float64 {
	sum := a.A1 + a.A2 + a.A3 + a.A4
	if sum <= 0 {
		return 0
	}
	u := []float64{a.A1 / sum, a.A2 / sum, a.A3 / sum, a.A4 / sum}
	v := []float64{meanShare[0], meanShare[1], meanShare[2], meanShare[3]}
	return cosine(u, v)
}

func buildComment(total float64, s stats.Summary, a Applicant, meanShare [4]float64) string {
	level := "миёна"
	if total >= s.P75 {
		level = "бисёр баланд"
	} else if total >= s.P50 {
		level = "баланд"
	} else if total >= s.P25 {
		level = "миёна"
	} else {
		level = "паст"
	}
	strong, weak := subjectDiffs(a, meanShare)
	parts := []string{
		"Натиҷаи умумӣ: " + level + ".",
	}
	if strong != "" {
		parts = append(parts, "Қувва: "+strong+".")
	}
	if weak != "" {
		parts = append(parts, "Беҳбудӣ: "+weak+".")
	}
	return strings.Join(parts, " ")
}

func subjectDiffs(a Applicant, meanShare [4]float64) (string, string) {
	sum := a.A1 + a.A2 + a.A3 + a.A4
	if sum <= 0 {
		return "", ""
	}
	u := []float64{a.A1 / sum, a.A2 / sum, a.A3 / sum, a.A4 / sum}
	names := []string{"A1", "A2", "A3", "A4"}
	bestIdx := -1
	worstIdx := -1
	bestDelta := -1.0
	worstDelta := 1.0
	for i := 0; i < 4; i++ {
		d := u[i] - meanShare[i]
		if d > bestDelta {
			bestDelta = d
			bestIdx = i
		}
		if d < worstDelta {
			worstDelta = d
			worstIdx = i
		}
	}
	strong := ""
	weak := ""
	if bestIdx >= 0 && bestDelta > 0.05 {
		strong = names[bestIdx]
	}
	if worstIdx >= 0 && worstDelta < -0.05 {
		weak = names[worstIdx]
	}
	return strong, weak
}

func cosine(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	var dot, na, nb float64
	for i := 0; i < len(a); i++ {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return clamp(0, 1, dot/(math.Sqrt(na)*math.Sqrt(nb)))
}

func norm(v, min, max float64) float64 {
	if max <= min {
		return 0
	}
	return (v - min) / (max - min)
}

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

func clamp(min, max, v float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func round(v float64) float64 {
	return math.Round(v*100) / 100
}

func pickSubgroup(list []Recommendation) string {
	counts := map[string]int{}
	best := ""
	bestN := 0
	for _, r := range list {
		if r.Subgroup == "" {
			continue
		}
		counts[r.Subgroup]++
		if counts[r.Subgroup] > bestN {
			bestN = counts[r.Subgroup]
			best = r.Subgroup
		}
	}
	return best
}
