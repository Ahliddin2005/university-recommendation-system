package service

import (
	"bytes"
	"encoding/csv"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

type AdmissionRange struct {
	Min float64
	Max float64
}

func LoadFreeAdmissionRanges(paths []string) (map[string]AdmissionRange, error) {
	byYear, err := LoadFreeAdmissionRangesByYear(paths)
	if err != nil {
		return nil, err
	}
	out := map[string]AdmissionRange{}
	for code, years := range byYear {
		first := true
		combined := AdmissionRange{}
		for _, rng := range years {
			if first {
				combined = rng
				first = false
				continue
			}
			if rng.Min < combined.Min {
				combined.Min = rng.Min
			}
			if rng.Max > combined.Max {
				combined.Max = rng.Max
			}
		}
		if !first {
			out[code] = combined
		}
	}
	return out, nil
}

func LoadFreeAdmissionRangesByYear(paths []string) (map[string]map[int]AdmissionRange, error) {
	out := map[string]map[int]AdmissionRange{}
	for _, p := range paths {
		if strings.TrimSpace(p) == "" {
			continue
		}
		year, ok := extractYearFromPath(p)
		if !ok {
			continue
		}
		if err := mergeFreeRangesFromCSVByYear(out, p, year); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func mergeFreeRangesFromCSVByYear(dst map[string]map[int]AdmissionRange, path string, year int) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	if !utf8.Valid(raw) {
		if decoded, err := charmap.Windows1251.NewDecoder().Bytes(raw); err == nil {
			raw = decoded
		}
	}

	comma := ';'
	if strings.Count(string(raw), ";") < strings.Count(string(raw), ",") {
		comma = ','
	}

	cr := csv.NewReader(bytes.NewReader(raw))
	cr.Comma = comma
	cr.TrimLeadingSpace = true
	cr.FieldsPerRecord = -1

	records, err := cr.ReadAll()
	if err != nil {
		return err
	}
	if len(records) < 2 {
		return nil
	}

	idxCode := 1
	idxFunding := 4
	idxTotal := 9
	header := records[0]
	for i, h := range header {
		nh := normalizeHeader(h)
		switch nh {
		case "code":
			idxCode = i
		case "total":
			idxTotal = i
		case "funding", "fund", "educationtype", "payment":
			idxFunding = i
		}
	}

	for _, rec := range records[1:] {
		if idxCode >= len(rec) || idxFunding >= len(rec) || idxTotal >= len(rec) {
			continue
		}
		code := strings.TrimSpace(rec[idxCode])
		funding := strings.ToLower(strings.TrimSpace(rec[idxFunding]))
		if code == "" || !isFreeFunding(funding) {
			continue
		}
		total, err := parseDecimal(rec[idxTotal])
		if err != nil {
			continue
		}
		if dst[code] == nil {
			dst[code] = map[int]AdmissionRange{}
		}
		cur, ok := dst[code][year]
		if !ok {
			dst[code][year] = AdmissionRange{Min: total, Max: total}
			continue
		}
		if total < cur.Min {
			cur.Min = total
		}
		if total > cur.Max {
			cur.Max = total
		}
		dst[code][year] = cur
	}

	return nil
}

func extractYearFromPath(path string) (int, bool) {
	name := filepath.Base(path)
	re := regexp.MustCompile(`(19|20)\d{2}`)
	match := re.FindString(name)
	if match == "" {
		return 0, false
	}
	year, err := strconv.Atoi(match)
	if err != nil {
		return 0, false
	}
	return year, true
}

func isFreeFunding(v string) bool {
	v = strings.ToLower(strings.TrimSpace(v))
	return strings.Contains(v, "\u0440\u043e\u0439\u0433\u043e\u043d") ||
		strings.Contains(v, "\u0431\u044e\u0434\u0436") ||
		strings.Contains(v, "rojgon") ||
		strings.Contains(v, "budget")
}

func parseDecimal(s string) (float64, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", "."))
	if s == "" {
		return 0, strconv.ErrSyntax
	}
	return strconv.ParseFloat(s, 64)
}

func normalizeHeader(h string) string {
	h = strings.TrimSpace(strings.ToLower(h))
	h = strings.ReplaceAll(h, " ", "")
	h = strings.ReplaceAll(h, "_", "")
	h = strings.ReplaceAll(h, ".", "")
	return h
}
