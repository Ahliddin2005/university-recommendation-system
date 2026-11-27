package csvstore

import (
	"encoding/csv"
	"errors"
	"io"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type HistoryRow struct {
	Code  string
	Name  string
	A1    float64
	A2    float64
	A3    float64
	A4    float64
	Total float64
}

type Major struct {
	Code     string
	Name     string
	Subgroup string
}

type Store struct {
	HistoryByCode map[string][]HistoryRow
	Majors        map[string]Major
	MeanShares    map[string][4]float64
}

func Load(historyPath, majorsPath string) (*Store, error) {
	history, err := loadHistory(historyPath)
	if err != nil {
		return nil, err
	}
	majors, err := loadMajors(majorsPath)
	if err != nil {
		return nil, err
	}
	meanShares := computeMeanShares(history)
	return &Store{
		HistoryByCode: history,
		Majors:        majors,
		MeanShares:    meanShares,
	}, nil
}

// LoadBalho loads multiple balho_* CSV files and optional majors.csv.
// If majorsPath is empty or missing, majors will be derived from history Name1.
func LoadBalho(historyPaths []string, majorsPath string) (*Store, error) {
	history := map[string][]HistoryRow{}
	for _, p := range historyPaths {
		if p == "" {
			continue
		}
		part, err := loadHistory(p)
		if err != nil {
			return nil, err
		}
		for code, rows := range part {
			history[code] = append(history[code], rows...)
		}
	}
	majors := map[string]Major{}
	if majorsPath != "" {
		if m, err := loadMajors(majorsPath); err == nil {
			majors = m
		}
	}
	if len(majors) == 0 {
		if m, err := loadMajorsFromGroupingCSV("data/Гурухбандии ихтисосхо.csv"); err == nil {
			majors = m
		}
	}
	if len(majors) == 0 {
		if m, err := loadMajorsFromDTT("data/ДТТ М.С. Осим 2025-26 .csv", "data/Гурухбандии ихтисосхо.csv"); err == nil {
			majors = m
		}
	}
	if len(majors) == 0 {
		for code, rows := range history {
			if len(rows) == 0 {
				continue
			}
			majors[code] = Major{Code: code, Name: rows[0].Name}
		}
	}
	meanShares := computeMeanShares(history)
	return &Store{
		HistoryByCode: history,
		Majors:        majors,
		MeanShares:    meanShares,
	}, nil
}

func loadMajorsFromDTT(dttPath, groupingPath string) (map[string]Major, error) {
	delim, err := sniffDelimiter(dttPath)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(dttPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = delim
	r.TrimLeadingSpace = true
	r.FieldsPerRecord = -1

	groupRe := regexp.MustCompile(`(?i)Гурӯҳи ихтисосҳои\s*(\d+)-ум`)
	currentGroup := 0
	out := map[string]Major{}
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		for _, v := range rec {
			if m := groupRe.FindStringSubmatch(v); len(m) == 2 {
				if n, err := strconv.Atoi(m[1]); err == nil {
					currentGroup = n
				}
			}
		}
		if currentGroup != 1 || len(rec) < 3 {
			continue
		}
		code := strings.TrimSpace(rec[1])
		name := strings.TrimSpace(rec[2])
		if code == "" || name == "" {
			continue
		}
		subgroup := ""
		if len(rec) > 3 {
			subgroup = strings.TrimSpace(rec[3])
		}
		out[code] = Major{Code: code, Name: name, Subgroup: subgroup}
	}
	if len(out) == 0 {
		return nil, errors.New("no majors in dtt csv")
	}
	// optionally enrich subgroup from grouping csv
	if groupingPath != "" {
		if gm, err := loadGrouping(groupingPath); err == nil {
			for code, m := range out {
				if m.Subgroup == "" {
					if sg, ok := gm[code]; ok {
						m.Subgroup = sg
						out[code] = m
					}
				}
			}
		}
	}
	return out, nil
}

func loadMajorsFromGroupingCSV(path string) (map[string]Major, error) {
	delim, err := sniffDelimiter(path)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.Comma = delim
	r.TrimLeadingSpace = true
	r.FieldsPerRecord = -1

	out := map[string]Major{}
	currentSubgroup := ""
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(rec) < 3 {
			continue
		}
		code := strings.TrimSpace(rec[1])
		name := strings.TrimSpace(rec[2])

		// Keep last seen subgroup label from the rightmost non-empty cell.
		last := lastNonEmpty(rec)
		if strings.Contains(strings.ToLower(last), "зергурӯҳ") || strings.Contains(strings.ToLower(last), "зерг") {
			currentSubgroup = last
		}
		if code == "" || name == "" {
			continue
		}
		subgroup := currentSubgroup
		// Prefer explicit subgroup in the last column when available.
		if len(rec) >= 8 {
			if explicit := strings.TrimSpace(rec[7]); explicit != "" {
				subgroup = explicit
			}
		}
		out[code] = Major{Code: code, Name: name, Subgroup: subgroup}
	}
	if len(out) == 0 {
		return nil, errors.New("no majors in grouping csv")
	}
	return out, nil
}

func loadGrouping(path string) (map[string]string, error) {
	delim, err := sniffDelimiter(path)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = delim
	r.TrimLeadingSpace = true
	r.FieldsPerRecord = -1
	out := map[string]string{}
	var currentLabel string
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(rec) < 2 {
			continue
		}
		code := strings.TrimSpace(rec[1])
		if code == "" {
			continue
		}
		label := lastNonEmpty(rec)
		if label != "" {
			currentLabel = label
		}
		if currentLabel != "" {
			out[code] = currentLabel
		}
	}
	return out, nil
}

func lastNonEmpty(rec []string) string {
	for i := len(rec) - 1; i >= 0; i-- {
		v := strings.TrimSpace(rec[i])
		if v != "" {
			return v
		}
	}
	return ""
}

func loadHistory(path string) (map[string][]HistoryRow, error) {
	comma, err := sniffDelimiter(path)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.Comma = comma
	r.TrimLeadingSpace = true
	r.FieldsPerRecord = -1

	header, err := r.Read()
	if err != nil {
		return nil, err
	}
	col := indexColumns(header)
	if col["name1"] < 0 && col["name"] >= 0 {
		col["name1"] = col["name"]
	}
	required := []string{"code", "name1", "a1", "a2", "a3", "a4", "total"}
	for _, k := range required {
		if col[k] < 0 {
			return nil, errors.New("history csv missing column: " + k)
		}
	}

	out := map[string][]HistoryRow{}
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(rec) == 0 {
			continue
		}
		code := strings.TrimSpace(rec[col["code"]])
		name := strings.TrimSpace(rec[col["name1"]])
		if code == "" {
			continue
		}
		a1, err := parseFloat(rec[col["a1"]])
		if err != nil {
			continue
		}
		a2, err := parseFloat(rec[col["a2"]])
		if err != nil {
			continue
		}
		a3, err := parseFloat(rec[col["a3"]])
		if err != nil {
			continue
		}
		a4, err := parseFloat(rec[col["a4"]])
		if err != nil {
			continue
		}
		total, err := parseFloat(rec[col["total"]])
		if err != nil {
			total = a1 + a2 + a3 + a4
		}
		row := HistoryRow{
			Code:  code,
			Name:  name,
			A1:    a1,
			A2:    a2,
			A3:    a3,
			A4:    a4,
			Total: total,
		}
		out[code] = append(out[code], row)
	}
	return out, nil
}

func loadMajors(path string) (map[string]Major, error) {
	comma, err := sniffDelimiter(path)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = comma
	r.TrimLeadingSpace = true
	r.FieldsPerRecord = -1

	header, err := r.Read()
	if err != nil {
		return nil, err
	}
	col := indexColumns(header)
	required := []string{"code", "name"}
	for _, k := range required {
		if col[k] < 0 {
			return nil, errors.New("majors csv missing column: " + k)
		}
	}

	out := map[string]Major{}
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		code := strings.TrimSpace(rec[col["code"]])
		if code == "" {
			continue
		}
		name := strings.TrimSpace(rec[col["name"]])
		subgroup := ""
		if col["subgroup"] >= 0 && col["subgroup"] < len(rec) {
			subgroup = strings.TrimSpace(rec[col["subgroup"]])
		}
		out[code] = Major{Code: code, Name: name, Subgroup: subgroup}
	}
	return out, nil
}

func computeMeanShares(history map[string][]HistoryRow) map[string][4]float64 {
	out := map[string][4]float64{}
	for code, rows := range history {
		var sum [4]float64
		n := 0.0
		for _, r := range rows {
			if r.Total <= 0 {
				continue
			}
			sum[0] += r.A1 / r.Total
			sum[1] += r.A2 / r.Total
			sum[2] += r.A3 / r.Total
			sum[3] += r.A4 / r.Total
			n++
		}
		if n == 0 {
			continue
		}
		out[code] = [4]float64{
			sum[0] / n,
			sum[1] / n,
			sum[2] / n,
			sum[3] / n,
		}
	}
	return out
}

func parseFloat(s string) (float64, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", "."))
	if s == "" {
		return 0, errors.New("empty")
	}
	return strconv.ParseFloat(s, 64)
}

func indexColumns(header []string) map[string]int {
	out := map[string]int{
		"fullname": -1,
		"code":     -1,
		"name":     -1,
		"name1":    -1,
		"name2":    -1,
		"name3":    -1,
		"a1":       -1,
		"a2":       -1,
		"a3":       -1,
		"a4":       -1,
		"total":    -1,
		"subgroup": -1,
	}
	for i, h := range header {
		key := strings.ToLower(strings.TrimSpace(h))
		key = strings.ReplaceAll(key, " ", "")
		key = strings.ReplaceAll(key, "_", "")
		switch key {
		case "fullname":
			out["fullname"] = i
		case "code":
			out["code"] = i
		case "name":
			// handle repeated Name columns as name1/name2/name3
			if out["name1"] < 0 {
				out["name1"] = i
			} else if out["name2"] < 0 {
				out["name2"] = i
			} else if out["name3"] < 0 {
				out["name3"] = i
			} else {
				out["name"] = i
			}
		case "name1":
			out["name1"] = i
		case "name2":
			out["name2"] = i
		case "name3":
			out["name3"] = i
		case "a1":
			out["a1"] = i
		case "a2":
			out["a2"] = i
		case "a3":
			out["a3"] = i
		case "a4":
			out["a4"] = i
		case "total":
			out["total"] = i
		case "subgroup":
			out["subgroup"] = i
		}
	}
	return out
}

func sniffDelimiter(path string) (rune, error) {
	f, err := os.Open(path)
	if err != nil {
		return ',', err
	}
	defer f.Close()
	buf := make([]byte, 2048)
	n, _ := f.Read(buf)
	line := string(buf[:n])
	semi := strings.Count(line, ";")
	comma := strings.Count(line, ",")
	if semi > comma {
		return ';', nil
	}
	return ',', nil
}

func Totals(history map[string][]HistoryRow) map[string][]float64 {
	out := map[string][]float64{}
	for code, rows := range history {
		list := make([]float64, 0, len(rows))
		for _, r := range rows {
			list = append(list, r.Total)
		}
		sort.Float64s(list)
		out[code] = list
	}
	return out
}
