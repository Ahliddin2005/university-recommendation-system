package handlers

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"errors"
	"io"
	"mime"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"dtt-assessment/internal/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/text/encoding/charmap"
)

func (h *Handler) importQuestions(c *gin.Context) {
	contentType := c.GetHeader("Content-Type")
	mediaType, _, _ := mime.ParseMediaType(contentType)

	subjectCode := strings.TrimSpace(strings.ToUpper(c.PostForm("subject_code")))
	var rows []models.QuestionImportRow
	var err error

	switch {
	case strings.HasPrefix(mediaType, "multipart/form-data"):
		subjectCode, rows, err = parseQuestionsMultipart(c, subjectCode)
	case strings.HasPrefix(mediaType, "text/csv"):
		rows, err = parseQuestionRowsCSV(c.Request.Body)
	default:
		rows, err = parseQuestionRowsCSV(c.Request.Body)
	}
	if err != nil {
		respondError(c, 400, err.Error())
		return
	}
	if subjectCode == "" {
		respondError(c, 400, "subject_code is required (TJ/MATH/CHEM/PHYS)")
		return
	}

	count, err := h.Service.ImportQuestions(c.Request.Context(), subjectCode, rows)
	if err != nil {
		respondError(c, 500, err.Error())
		return
	}
	respondOK(c, gin.H{
		"subject_code": subjectCode,
		"imported":     count,
	})
}

func parseQuestionsMultipart(c *gin.Context, subjectCode string) (string, []models.QuestionImportRow, error) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		return subjectCode, nil, errors.New("file is required")
	}
	defer file.Close()

	name := strings.ToLower(strings.TrimSpace(header.Filename))
	if subjectCode == "" {
		subjectCode = inferSubjectCodeFromName(name)
	}
	raw, err := io.ReadAll(file)
	if err != nil {
		return subjectCode, nil, err
	}

	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".csv":
		rows, err := parseQuestionRowsCSV(bytes.NewReader(raw))
		return subjectCode, rows, err
	case ".xlsx":
		rows, err := parseQuestionRowsXLSX(raw)
		return subjectCode, rows, err
	default:
		return subjectCode, nil, errors.New("unsupported file type (use .csv or .xlsx)")
	}
}

func parseQuestionRowsCSV(r io.Reader) ([]models.QuestionImportRow, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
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
		return nil, err
	}
	return questionRowsFromRecords(records)
}

func parseQuestionRowsXLSX(raw []byte) ([]models.QuestionImportRow, error) {
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, err
	}
	shared := []string{}
	for _, f := range zr.File {
		if f.Name == "xl/sharedStrings.xml" {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			b, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return nil, err
			}
			shared = parseSharedStringsXML(b)
			break
		}
	}

	var sheetData []byte
	for _, f := range zr.File {
		if f.Name == "xl/worksheets/sheet1.xml" {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			b, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return nil, err
			}
			sheetData = b
			break
		}
	}
	if len(sheetData) == 0 {
		return nil, errors.New("xlsx: sheet1 not found")
	}
	records, err := parseSheetXML(sheetData, shared)
	if err != nil {
		return nil, err
	}
	return questionRowsFromRecords(records)
}

func questionRowsFromRecords(records [][]string) ([]models.QuestionImportRow, error) {
	if len(records) < 2 {
		return nil, errors.New("empty file")
	}
	header := records[0]
	index := map[string]int{}
	for i, h := range header {
		index[normalizeHeader(h)] = i
	}
	get := func(row []string, keys ...string) string {
		for _, k := range keys {
			if i, ok := index[k]; ok && i < len(row) {
				return strings.TrimSpace(row[i])
			}
		}
		return ""
	}

	var out []models.QuestionImportRow
	for _, rec := range records[1:] {
		text := get(rec, "савол", "question", "text")
		if text == "" && len(rec) > 1 {
			text = strings.TrimSpace(rec[1])
		}
		if text == "" {
			continue
		}
		optA := get(rec, "1", "a", "optiona", "варианта")
		optB := get(rec, "2", "b", "optionb", "вариантb")
		optC := get(rec, "3", "c", "optionc", "вариантc")
		optD := get(rec, "4", "d", "optiond", "вариантd")
		if optA == "" && len(rec) > 2 {
			optA = strings.TrimSpace(rec[2])
		}
		if optB == "" && len(rec) > 3 {
			optB = strings.TrimSpace(rec[3])
		}
		if optC == "" && len(rec) > 4 {
			optC = strings.TrimSpace(rec[4])
		}
		if optD == "" && len(rec) > 5 {
			optD = strings.TrimSpace(rec[5])
		}

		correct := get(rec, "дуруст", "жавоб", "ҷавоб", "correct", "correctoption")
		if correct == "" && len(rec) > 6 {
			correct = strings.TrimSpace(rec[6])
		}
		corr, ok := normalizeOptionLetter(correct)
		if !ok {
			continue
		}

		image := get(rec, "номифайл", "image", "imagepath", "файл")
		if image == "" && len(rec) > 7 {
			image = strings.TrimSpace(rec[7])
		}

		out = append(out, models.QuestionImportRow{
			Text:          text,
			OptionA:       stripOptionPrefix(optA),
			OptionB:       stripOptionPrefix(optB),
			OptionC:       stripOptionPrefix(optC),
			OptionD:       stripOptionPrefix(optD),
			CorrectOption: corr,
			ImagePath:     image,
			Difficulty:    1,
		})
	}
	if len(out) == 0 {
		return nil, errors.New("no valid questions parsed")
	}
	return out, nil
}

func normalizeHeader(h string) string {
	h = strings.TrimSpace(strings.ToLower(h))
	h = strings.ReplaceAll(h, " ", "")
	h = strings.ReplaceAll(h, "_", "")
	h = strings.ReplaceAll(h, ".", "")
	return h
}

func inferSubjectCodeFromName(name string) string {
	switch {
	case strings.Contains(name, "math"), strings.Contains(name, "мат"), strings.Contains(name, "матем"):
		return "MATH"
	case strings.Contains(name, "phys"), strings.Contains(name, "физ"):
		return "PHYS"
	case strings.Contains(name, "chem"), strings.Contains(name, "хим"):
		return "CHEM"
	case strings.Contains(name, "taj"), strings.Contains(name, "toj"), strings.Contains(name, "забон"), strings.Contains(name, "язык"):
		return "TJ"
	default:
		return ""
	}
}

type xmlSST struct {
	SI []struct {
		T string `xml:"t"`
		R []struct {
			T string `xml:"t"`
		} `xml:"r"`
	} `xml:"si"`
}

func parseSharedStringsXML(b []byte) []string {
	var sst xmlSST
	if err := xml.Unmarshal(b, &sst); err != nil {
		return nil
	}
	out := make([]string, 0, len(sst.SI))
	for _, si := range sst.SI {
		if si.T != "" {
			out = append(out, si.T)
			continue
		}
		var sb strings.Builder
		for _, r := range si.R {
			sb.WriteString(r.T)
		}
		out = append(out, sb.String())
	}
	return out
}

type xmlWorksheet struct {
	Rows []xmlRow `xml:"sheetData>row"`
}
type xmlRow struct {
	R string    `xml:"r,attr"`
	C []xmlCell `xml:"c"`
}
type xmlCell struct {
	R  string `xml:"r,attr"`
	T  string `xml:"t,attr"`
	V  string `xml:"v"`
	IS *struct {
		T string `xml:"t"`
	} `xml:"is"`
}

func parseSheetXML(b []byte, shared []string) ([][]string, error) {
	var ws xmlWorksheet
	if err := xml.Unmarshal(b, &ws); err != nil {
		return nil, err
	}
	records := make([][]string, 0, len(ws.Rows))
	for _, row := range ws.Rows {
		maxCol := -1
		cols := map[int]string{}
		for _, c := range row.C {
			colIdx := colIndex(cellRefColumn(c.R))
			if colIdx > maxCol {
				maxCol = colIdx
			}
			val := strings.TrimSpace(c.V)
			switch c.T {
			case "s":
				if idx, err := strconv.Atoi(val); err == nil && idx >= 0 && idx < len(shared) {
					val = shared[idx]
				}
			case "inlineStr":
				if c.IS != nil {
					val = c.IS.T
				}
			}
			cols[colIdx] = val
		}
		if maxCol < 0 {
			continue
		}
		rec := make([]string, maxCol+1)
		for i := 0; i <= maxCol; i++ {
			rec[i] = cols[i]
		}
		records = append(records, rec)
	}
	return records, nil
}

func cellRefColumn(ref string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range ref {
		if r >= 'A' && r <= 'Z' {
			b.WriteRune(r)
			continue
		}
		if r >= 'a' && r <= 'z' {
			b.WriteRune(r - 32)
			continue
		}
		break
	}
	return b.String()
}

func colIndex(col string) int {
	col = strings.TrimSpace(strings.ToUpper(col))
	if col == "" {
		return 0
	}
	n := 0
	for _, r := range col {
		if r < 'A' || r > 'Z' {
			continue
		}
		n = n*26 + int(r-'A'+1)
	}
	return n - 1
}

func normalizeOptionLetter(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", false
	}
	if idx := strings.Index(s, ")"); idx > 0 {
		s = s[:idx]
	}
	s = strings.TrimSpace(strings.ToUpper(s))
	switch s {
	case "A", "А":
		return "A", true
	case "B", "В":
		return "B", true
	case "C", "С":
		return "C", true
	case "D", "Д":
		return "D", true
	default:
		return "", false
	}
}

func stripOptionPrefix(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	if idx := strings.Index(s, ")"); idx > 0 && idx < len(s)-1 {
		letter := strings.TrimSpace(s[:idx])
		if _, ok := normalizeOptionLetter(letter); ok {
			return strings.TrimSpace(s[idx+1:])
		}
	}
	return s
}
