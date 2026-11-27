package ml

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"time"

	"dtt-assessment/internal/csvstore"
)

type MajorDistribution struct {
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Subgroup  string    `json:"subgroup"`
	Count     int       `json:"count"`
	Min       float64   `json:"min"`
	Avg       float64   `json:"avg"`
	Max       float64   `json:"max"`
	P25       float64   `json:"p25"`
	P50       float64   `json:"p50"`
	P75       float64   `json:"p75"`
	MeanShare [4]float64 `json:"mean_share"`
}

type AdmissionModel struct {
	Version       string                       `json:"version"`
	TrainedAt     time.Time                    `json:"trained_at"`
	SubjectScales [4]float64                   `json:"subject_scales"`
	Regression    LinearRegression             `json:"regression"`
	Majors        map[string]MajorDistribution `json:"majors"`
}

type ForecastInput struct {
	TJ   float64
	MATH float64
	CHEM float64
	PHYS float64
}

type ForecastResult struct {
	MajorCode         string  `json:"major_code"`
	MajorTitle        string  `json:"major_title"`
	MajorSubgroup     string  `json:"major_subgroup"`
	PredictedTotal    float64 `json:"predicted_total"`
	Probability       float64 `json:"probability"`
	HistoricalFit     float64 `json:"historical_fit"`
	ProfileSimilarity float64 `json:"profile_similarity"`
}

func TrainAdmissionModel(historyPaths []string) (*AdmissionModel, error) {
	store, err := csvstore.LoadBalho(historyPaths, "")
	if err != nil {
		return nil, err
	}
	var rows []csvstore.HistoryRow
	for _, list := range store.HistoryByCode {
		rows = append(rows, list...)
	}
	if len(rows) < 20 {
		return nil, fmt.Errorf("not enough historical rows: %d", len(rows))
	}

	scale := estimateSubjectScales(rows)
	reg := trainLinearRegression(rows)
	majors := buildMajorDistributions(store.HistoryByCode, store.Majors)

	return &AdmissionModel{
		Version:       "v1",
		TrainedAt:     time.Now(),
		SubjectScales: scale,
		Regression:    reg,
		Majors:        majors,
	}, nil
}

func (m *AdmissionModel) Save(path string) error {
	if m == nil {
		return fmt.Errorf("nil model")
	}
	dir := filepath.Dir(path)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func LoadAdmissionModel(path string) (*AdmissionModel, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m AdmissionModel
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

func (m *AdmissionModel) PredictTop(in ForecastInput, topN int) []ForecastResult {
	if m == nil || len(m.Majors) == 0 {
		return nil
	}
	s := CleanSubjectScores(SubjectScores{
		TJ:   in.TJ,
		MATH: in.MATH,
		CHEM: in.CHEM,
		PHYS: in.PHYS,
	})
	points := [4]float64{
		s.TJ / 100 * m.SubjectScales[0],
		s.MATH / 100 * m.SubjectScales[1],
		s.CHEM / 100 * m.SubjectScales[2],
		s.PHYS / 100 * m.SubjectScales[3],
	}
	predTotal := m.Regression.Predict(SubjectScores{
		TJ:   points[0],
		MATH: points[1],
		CHEM: points[2],
		PHYS: points[3],
	})
	if predTotal <= 0 {
		predTotal = points[0] + points[1] + points[2] + points[3]
	}
	profile := normalizedProfile(points)

	out := make([]ForecastResult, 0, len(m.Majors))
	for _, md := range m.Majors {
		fit := fitScore(predTotal, md.P25, md.P50, md.P75, md.Max)
		profileMatch := cosine4(profile, md.MeanShare)
		final := FinalScore(fit, profileMatch)
		out = append(out, ForecastResult{
			MajorCode:         md.Code,
			MajorTitle:        md.Name,
			MajorSubgroup:     md.Subgroup,
			PredictedTotal:    round2(predTotal),
			Probability:       round2(final * 100),
			HistoricalFit:     round2(fit * 100),
			ProfileSimilarity: round2(profileMatch * 100),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Probability > out[j].Probability })
	if topN > 0 && len(out) > topN {
		return out[:topN]
	}
	return out
}

func estimateSubjectScales(rows []csvstore.HistoryRow) [4]float64 {
	a1 := make([]float64, 0, len(rows))
	a2 := make([]float64, 0, len(rows))
	a3 := make([]float64, 0, len(rows))
	a4 := make([]float64, 0, len(rows))
	for _, r := range rows {
		a1 = append(a1, r.A1)
		a2 = append(a2, r.A2)
		a3 = append(a3, r.A3)
		a4 = append(a4, r.A4)
	}
	sort.Float64s(a1)
	sort.Float64s(a2)
	sort.Float64s(a3)
	sort.Float64s(a4)
	return [4]float64{
		max(1, percentileSorted(a1, 0.95)),
		max(1, percentileSorted(a2, 0.95)),
		max(1, percentileSorted(a3, 0.95)),
		max(1, percentileSorted(a4, 0.95)),
	}
}

func trainLinearRegression(rows []csvstore.HistoryRow) LinearRegression {
	// Normal equation with tiny ridge regularization.
	var xtx [5][5]float64
	var xty [5]float64
	for _, r := range rows {
		x := [5]float64{1, r.A1, r.A2, r.A3, r.A4}
		y := r.Total
		for i := 0; i < 5; i++ {
			xty[i] += x[i] * y
			for j := 0; j < 5; j++ {
				xtx[i][j] += x[i] * x[j]
			}
		}
	}
	for i := 0; i < 5; i++ {
		xtx[i][i] += 1e-6
	}
	w := solve5x5(xtx, xty)
	return LinearRegression{
		Intercept: w[0],
		WTJ:       w[1],
		WMATH:     w[2],
		WCHEM:     w[3],
		WPHYS:     w[4],
	}
}

func buildMajorDistributions(history map[string][]csvstore.HistoryRow, majors map[string]csvstore.Major) map[string]MajorDistribution {
	out := map[string]MajorDistribution{}
	for code, list := range history {
		if len(list) == 0 {
			continue
		}
		totals := make([]float64, 0, len(list))
		var sum [4]float64
		validShare := 0.0
		totalSum := 0.0
		for _, r := range list {
			totals = append(totals, r.Total)
			totalSum += r.Total
			if r.Total > 0 {
				sum[0] += r.A1 / r.Total
				sum[1] += r.A2 / r.Total
				sum[2] += r.A3 / r.Total
				sum[3] += r.A4 / r.Total
				validShare++
			}
		}
		sort.Float64s(totals)
		meanShare := [4]float64{}
		if validShare > 0 {
			meanShare = [4]float64{
				sum[0] / validShare,
				sum[1] / validShare,
				sum[2] / validShare,
				sum[3] / validShare,
			}
		}
		name := list[0].Name
		subgroup := ""
		if m, ok := majors[code]; ok {
			if m.Name != "" {
				name = m.Name
			}
			subgroup = m.Subgroup
		}
		out[code] = MajorDistribution{
			Code:      code,
			Name:      name,
			Subgroup:  subgroup,
			Count:     len(list),
			Min:       totals[0],
			Avg:       totalSum / float64(len(list)),
			Max:       totals[len(totals)-1],
			P25:       percentileSorted(totals, 0.25),
			P50:       percentileSorted(totals, 0.50),
			P75:       percentileSorted(totals, 0.75),
			MeanShare: meanShare,
		}
	}
	return out
}

func solve5x5(a [5][5]float64, b [5]float64) [5]float64 {
	// Gaussian elimination.
	m := make([][]float64, 5)
	for i := 0; i < 5; i++ {
		m[i] = make([]float64, 6)
		for j := 0; j < 5; j++ {
			m[i][j] = a[i][j]
		}
		m[i][5] = b[i]
	}
	for col := 0; col < 5; col++ {
		pivot := col
		for r := col + 1; r < 5; r++ {
			if math.Abs(m[r][col]) > math.Abs(m[pivot][col]) {
				pivot = r
			}
		}
		if math.Abs(m[pivot][col]) < 1e-12 {
			continue
		}
		m[col], m[pivot] = m[pivot], m[col]
		div := m[col][col]
		for c := col; c < 6; c++ {
			m[col][c] /= div
		}
		for r := 0; r < 5; r++ {
			if r == col {
				continue
			}
			f := m[r][col]
			for c := col; c < 6; c++ {
				m[r][c] -= f * m[col][c]
			}
		}
	}
	var x [5]float64
	for i := 0; i < 5; i++ {
		x[i] = m[i][5]
	}
	return x
}

func percentileSorted(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if p <= 0 {
		return sorted[0]
	}
	if p >= 1 {
		return sorted[len(sorted)-1]
	}
	idx := p * float64(len(sorted)-1)
	lo := int(idx)
	hi := lo + 1
	if hi >= len(sorted) {
		return sorted[lo]
	}
	frac := idx - float64(lo)
	return sorted[lo] + (sorted[hi]-sorted[lo])*frac
}

func normalizedProfile(points [4]float64) [4]float64 {
	sum := points[0] + points[1] + points[2] + points[3]
	if sum <= 0 {
		return [4]float64{}
	}
	return [4]float64{
		points[0] / sum,
		points[1] / sum,
		points[2] / sum,
		points[3] / sum,
	}
}

func fitScore(total, p25, p50, p75, maxV float64) float64 {
	if maxV <= 0 {
		return 0
	}
	switch {
	case total < p25:
		if p25 <= 0 {
			return 0
		}
		return clamp(0.0, 0.4, total/p25*0.4)
	case total < p50:
		return lerp(0.4, 0.6, clamp(0, 1, norm(total, p25, p50)))
	case total < p75:
		return lerp(0.6, 0.8, clamp(0, 1, norm(total, p50, p75)))
	default:
		if maxV <= p75 {
			return 1
		}
		return lerp(0.8, 1.0, clamp(0, 1, norm(total, p75, maxV)))
	}
}

func cosine4(a, b [4]float64) float64 {
	var dot, na, nb float64
	for i := 0; i < 4; i++ {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return clamp(0, 1, dot/(math.Sqrt(na)*math.Sqrt(nb)))
}

func norm(v, minV, maxV float64) float64 {
	if maxV <= minV {
		return 0
	}
	return (v - minV) / (maxV - minV)
}

func max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
