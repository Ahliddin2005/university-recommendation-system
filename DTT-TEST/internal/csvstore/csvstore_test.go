package csvstore

import "testing"

func TestParseFloatComma(t *testing.T) {
	v, err := parseFloat("49,3736")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v < 49.37 || v > 49.38 {
		t.Fatalf("unexpected value: %v", v)
	}
}
