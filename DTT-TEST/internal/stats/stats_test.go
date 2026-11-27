package stats

import "testing"

func TestPercentileSorted(t *testing.T) {
	values := []float64{1, 2, 3, 4}
	p25 := PercentileSorted(values, 0.25)
	p50 := PercentileSorted(values, 0.50)
	p75 := PercentileSorted(values, 0.75)
	if p25 != 1.75 {
		t.Fatalf("p25 expected 1.75, got %v", p25)
	}
	if p50 != 2.5 {
		t.Fatalf("p50 expected 2.5, got %v", p50)
	}
	if p75 != 3.25 {
		t.Fatalf("p75 expected 3.25, got %v", p75)
	}
}
