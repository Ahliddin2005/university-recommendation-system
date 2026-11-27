package stats

import "sort"

type Summary struct {
	Min  float64
	Avg  float64
	Max  float64
	P25  float64
	P50  float64
	P75  float64
}

func Summarize(values []float64) Summary {
	if len(values) == 0 {
		return Summary{}
	}
	cp := append([]float64(nil), values...)
	sort.Float64s(cp)
	min := cp[0]
	max := cp[len(cp)-1]
	sum := 0.0
	for _, v := range cp {
		sum += v
	}
	return Summary{
		Min: min,
		Avg: sum / float64(len(cp)),
		Max: max,
		P25: PercentileSorted(cp, 0.25),
		P50: PercentileSorted(cp, 0.50),
		P75: PercentileSorted(cp, 0.75),
	}
}

func PercentileSorted(sorted []float64, p float64) float64 {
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
