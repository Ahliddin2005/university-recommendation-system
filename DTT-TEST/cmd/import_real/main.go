package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"dtt-assessment/internal/models"
	"dtt-assessment/internal/repo"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"golang.org/x/text/encoding/charmap"
)

type stat struct {
	Min   float64
	Max   float64
	Sum   float64
	Count int
}

type majorInfo struct {
	Title    string
	Subgroup string
	Active   bool
}

func main() {
	loadEnvFiles()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_URL is required")
		os.Exit(1)
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		fmt.Fprintln(os.Stderr, "db open:", err)
		os.Exit(1)
	}
	defer db.Close()

	store := repo.NewSQLStore(db)
	ctx := context.Background()

	dataDir := "data"
	groupingPath := filepath.Join(dataDir, "Гурухбандии ихтисосхо.csv")
	dttPath := filepath.Join(dataDir, "ДТТ М.С. Осим 2025-26 .csv")

	subgroupByCode, err := parseGroupingCSV(groupingPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "parse grouping:", err)
		os.Exit(1)
	}

	majors, err := parseDTTCSV(dttPath, subgroupByCode)
	if err != nil {
		fmt.Fprintln(os.Stderr, "parse DTT plan:", err)
		os.Exit(1)
	}

	stats := map[int]map[string]*stat{}
	if err := parseBalhoCSV(filepath.Join(dataDir, "balho_2022.csv"), 2022, majors, stats); err != nil {
		fmt.Fprintln(os.Stderr, "parse balho_2022:", err)
		os.Exit(1)
	}
	if err := parseBalhoCSV(filepath.Join(dataDir, "balho_2023.csv"), 2023, majors, stats); err != nil {
		fmt.Fprintln(os.Stderr, "parse balho_2023:", err)
		os.Exit(1)
	}
	if err := parseBalhoCSV(filepath.Join(dataDir, "balho_2024.csv"), 2024, majors, stats); err != nil {
		fmt.Fprintln(os.Stderr, "parse balho_2024:", err)
		os.Exit(1)
	}

	for code, info := range majors {
		if info.Subgroup == "" {
			if sg := subgroupByCode[code]; sg != "" {
				info.Subgroup = sg
				majors[code] = info
			}
		}
	}

	codes := make([]string, 0, len(majors))
	for code := range majors {
		codes = append(codes, code)
	}
	sort.Strings(codes)

	importedMajors := 0
	importedHistory := 0
	for _, code := range codes {
		info := majors[code]
		if info.Title == "" {
			info.Title = code
		}
		row := models.ImportRow{
			MajorCode: code,
			Title:     info.Title,
			Subgroup:  info.Subgroup,
			IsActive:  &info.Active,
		}
		m, err := store.UpsertMajor(ctx, row)
		if err != nil {
			fmt.Fprintln(os.Stderr, "upsert major:", code, err)
			os.Exit(1)
		}
		importedMajors++

		years := make([]int, 0, len(stats))
		for y := range stats {
			years = append(years, y)
		}
		sort.Ints(years)
		for _, y := range years {
			s := stats[y][code]
			if s == nil || s.Count == 0 {
				continue
			}
			row := models.ImportRow{
				Year:     y,
				MinScore: s.Min,
				AvgScore: s.Sum / float64(s.Count),
				MaxScore: s.Max,
			}
			if err := store.UpsertHistoryScore(ctx, m.ID, row); err != nil {
				fmt.Fprintln(os.Stderr, "upsert history:", code, y, err)
				os.Exit(1)
			}
			importedHistory++
		}
	}

	fmt.Println("imported majors:", importedMajors)
	fmt.Println("imported history scores:", importedHistory)
}

func parseGroupingCSV(path string) (map[string]string, error) {
	records, err := readCSV(path, ';')
	if err != nil {
		return nil, err
	}
	subgroupByCode := map[string]string{}
	var currentGroup string
	var currentLabel string
	for _, rec := range records {
		if len(rec) < 2 {
			continue
		}
		col0 := strings.TrimSpace(rec[0])
		if col0 != "" {
			currentGroup = col0
		}
		code := strings.TrimSpace(rec[1])
		if code == "" {
			continue
		}
		label := lastNonEmpty(rec)
		if label != "" {
			currentLabel = label
		}
		subgroup := currentLabel
		if subgroup == "" {
			subgroup = currentGroup
		}
		if subgroup != "" {
			subgroupByCode[code] = subgroup
		}
	}
	return subgroupByCode, nil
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

func parseDTTCSV(path string, subgroupByCode map[string]string) (map[string]majorInfo, error) {
	records, err := readCSV(path, ';')
	if err != nil {
		return nil, err
	}
	groupRe := regexp.MustCompile(`(?i)Гурӯҳи ихтисосҳои\\s*(\\d+)-ум`)
	currentGroup := 0
	majors := map[string]majorInfo{}

	for _, rec := range records {
		for _, v := range rec {
			v = strings.TrimSpace(v)
			m := groupRe.FindStringSubmatch(v)
			if len(m) == 2 {
				if n, err := strconv.Atoi(m[1]); err == nil {
					currentGroup = n
				}
			}
		}
		if len(rec) < 3 {
			continue
		}
		code := strings.TrimSpace(rec[1])
		title := strings.TrimSpace(rec[2])
		if code == "" || title == "" {
			continue
		}
		if currentGroup != 1 {
			continue
		}
		subgroup := ""
		if len(rec) > 3 {
			subgroup = strings.TrimSpace(rec[3])
			if subgroup == "-" {
				subgroup = ""
			}
		}
		if subgroupByCode[code] != "" {
			subgroup = subgroupByCode[code]
		}
		majors[code] = majorInfo{
			Title:    title,
			Subgroup: subgroup,
			Active:   true,
		}
	}
	return majors, nil
}

func parseBalhoCSV(path string, year int, majors map[string]majorInfo, stats map[int]map[string]*stat) error {
	records, err := readCSV(path, ';')
	if err != nil {
		return err
	}
	if _, ok := stats[year]; !ok {
		stats[year] = map[string]*stat{}
	}
	for i, rec := range records {
		if i == 0 {
			continue
		}
		if len(rec) < 10 {
			continue
		}
		code := strings.TrimSpace(rec[1])
		title := strings.TrimSpace(rec[2])
		totalRaw := strings.TrimSpace(rec[9])
		if code == "" || totalRaw == "" {
			continue
		}
		total, err := parseDecimal(totalRaw)
		if err != nil {
			continue
		}
		if _, ok := majors[code]; !ok {
			majors[code] = majorInfo{
				Title:    title,
				Subgroup: "",
				Active:   false,
			}
		} else if majors[code].Title == "" {
			info := majors[code]
			info.Title = title
			majors[code] = info
		}
		s := stats[year][code]
		if s == nil {
			stats[year][code] = &stat{Min: total, Max: total, Sum: total, Count: 1}
			continue
		}
		if total < s.Min {
			s.Min = total
		}
		if total > s.Max {
			s.Max = total
		}
		s.Sum += total
		s.Count++
	}
	return nil
}

func parseDecimal(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, errors.New("empty")
	}
	s = strings.ReplaceAll(s, ",", ".")
	return strconv.ParseFloat(s, 64)
}

func readCSV(path string, comma rune) ([][]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	b = trimBOM(b)
	if !utf8.Valid(b) {
		if decoded, err := charmap.Windows1251.NewDecoder().Bytes(b); err == nil {
			b = decoded
		}
	}
	r := csv.NewReader(bytes.NewReader(b))
	r.Comma = comma
	r.TrimLeadingSpace = true
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	var records [][]string
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		records = append(records, rec)
	}
	return records, nil
}

func trimBOM(b []byte) []byte {
	if len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		return b[3:]
	}
	return b
}

func loadEnvFiles() {
	files := []string{"cmd/.env", ".env"}
	for _, f := range files {
		envMap, err := godotenv.Read(f)
		if err != nil {
			continue
		}
		for k, v := range envMap {
			if os.Getenv(k) == "" {
				_ = os.Setenv(k, v)
			}
		}
	}
}
