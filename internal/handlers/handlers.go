package handlers

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"dtt-assessment/internal/models"
	"dtt-assessment/internal/service"

	"github.com/gin-gonic/gin"
	"golang.org/x/text/encoding/charmap"
)

type Handler struct {
	Service *service.Service
}

func New(s *service.Service) *Handler {
	return &Handler{Service: s}
}

func (h *Handler) Register(r *gin.Engine, adminAuth gin.HandlerFunc) {
	api := r.Group("/api/v1")
	{
		api.POST("/applicants", h.createApplicant)
		api.POST("/tests/start", h.startTest)
		api.GET("/tests/:session_id/questions", h.getQuestions)
		api.GET("/tests/:session_id/answers", h.getAnswers)
		api.POST("/tests/:session_id/answer", h.submitAnswer)
		api.POST("/tests/:session_id/finish", h.finishTest)
		api.GET("/recommendations/:id", h.getRecommendations)
		api.GET("/majors", h.listMajors)
	}

	adminAPI := r.Group("/api/v1", adminAuth)
	{
		adminAPI.POST("/history/import", h.importHistory)
		adminAPI.POST("/history/reset", h.resetHistory)
		adminAPI.POST("/subgroups", h.replaceSubgroups)
		adminAPI.POST("/questions/import", h.importQuestions)
	}
}

type createApplicantReq struct {
	FullName string `json:"full_name"`
	Phone    string `json:"phone"`
}

func (h *Handler) createApplicant(c *gin.Context) {
	var req createApplicantReq
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.FullName) == "" || strings.TrimSpace(req.Phone) == "" {
		respondError(c, http.StatusBadRequest, "full_name and phone are required")
		return
	}
	app, err := h.Service.CreateApplicant(c.Request.Context(), strings.TrimSpace(req.FullName), strings.TrimSpace(req.Phone))
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondOK(c, app)
}

type startTestReq struct {
	ApplicantID int64 `json:"applicant_id"`
}

func (h *Handler) startTest(c *gin.Context) {
	var req startTestReq
	if err := c.ShouldBindJSON(&req); err != nil || req.ApplicantID == 0 {
		respondError(c, http.StatusBadRequest, "invalid applicant_id")
		return
	}
	session, err := h.Service.StartTest(c.Request.Context(), req.ApplicantID)
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}
	respondOK(c, session)
}

func (h *Handler) getQuestions(c *gin.Context) {
	sessionID, err := strconv.ParseInt(c.Param("session_id"), 10, 64)
	if err != nil || sessionID <= 0 {
		respondError(c, http.StatusBadRequest, "invalid session_id")
		return
	}
	qs, err := h.Service.GetSessionQuestions(c.Request.Context(), sessionID)
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}
	respondOK(c, qs)
}

func (h *Handler) getAnswers(c *gin.Context) {
	sessionID, err := strconv.ParseInt(c.Param("session_id"), 10, 64)
	if err != nil || sessionID <= 0 {
		respondError(c, http.StatusBadRequest, "invalid session_id")
		return
	}
	qs, ans, err := h.Service.GetSessionAnswers(c.Request.Context(), sessionID)
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}
	type answerView struct {
		QuestionID   int64  `json:"question_id"`
		SubjectID    int64  `json:"subject_id"`
		Text         string `json:"text"`
		OptionA      string `json:"option_a"`
		OptionB      string `json:"option_b"`
		OptionC      string `json:"option_c"`
		OptionD      string `json:"option_d"`
		ImagePath    string `json:"image_path,omitempty"`
		ChosenOption string `json:"chosen_option"`
		IsCorrect    bool   `json:"is_correct"`
	}
	out := make([]answerView, 0, len(qs))
	for _, q := range qs {
		a := ans[q.ID]
		out = append(out, answerView{
			QuestionID:   q.ID,
			SubjectID:    q.SubjectID,
			Text:         q.Text,
			OptionA:      q.OptionA,
			OptionB:      q.OptionB,
			OptionC:      q.OptionC,
			OptionD:      q.OptionD,
			ImagePath:    q.ImagePath,
			ChosenOption: a.ChosenOption,
			IsCorrect:    a.IsCorrect,
		})
	}
	respondOK(c, out)
}

type answerReq struct {
	QuestionID   int64  `json:"question_id"`
	ChosenOption string `json:"chosen_option"`
}

func (h *Handler) submitAnswer(c *gin.Context) {
	sessionID, err := strconv.ParseInt(c.Param("session_id"), 10, 64)
	if err != nil || sessionID <= 0 {
		respondError(c, http.StatusBadRequest, "invalid session_id")
		return
	}
	var req answerReq
	if err := c.ShouldBindJSON(&req); err != nil || req.QuestionID == 0 || !validOption(req.ChosenOption) {
		respondError(c, http.StatusBadRequest, "invalid payload")
		return
	}
	if err := h.Service.SubmitAnswer(c.Request.Context(), sessionID, req.QuestionID, strings.ToUpper(req.ChosenOption)); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}
	respondOK(c, gin.H{"saved": true})
}

func (h *Handler) finishTest(c *gin.Context) {
	sessionID, err := strconv.ParseInt(c.Param("session_id"), 10, 64)
	if err != nil || sessionID <= 0 {
		respondError(c, http.StatusBadRequest, "invalid session_id")
		return
	}
	ts, err := h.Service.FinishTest(c.Request.Context(), sessionID)
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}
	respondOK(c, ts)
}

func (h *Handler) getRecommendations(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		respondError(c, http.StatusBadRequest, "invalid applicant id")
		return
	}
	out, err := h.Service.GetRecommendations(c.Request.Context(), id, 5)
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}
	respondOK(c, out)
}

func (h *Handler) listMajors(c *gin.Context) {
	majors, err := h.Service.Store.ListMajors(c.Request.Context())
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondOK(c, majors)
}

func (h *Handler) importHistory(c *gin.Context) {
	contentType := c.GetHeader("Content-Type")
	mediaType, _, _ := mime.ParseMediaType(contentType)

	var rows []models.ImportRow
	var err error

	switch {
	case strings.HasPrefix(mediaType, "application/json"):
		err = c.ShouldBindJSON(&rows)
	case strings.HasPrefix(mediaType, "multipart/form-data"):
		rows, err = parseMultipartImport(c)
	case strings.HasPrefix(mediaType, "text/csv"):
		rows, err = parseCSV(c.Request.Body)
	default:
		rows, err = parseCSV(c.Request.Body)
	}
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	count, err := h.Service.ImportHistory(c.Request.Context(), rows)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondOK(c, gin.H{"imported": count})
}

func (h *Handler) replaceSubgroups(c *gin.Context) {
	var rules []models.SubgroupRule
	if err := c.ShouldBindJSON(&rules); err != nil || len(rules) == 0 {
		respondError(c, http.StatusBadRequest, "rules payload required")
		return
	}
	if err := h.Service.Store.ReplaceSubgroupRules(c.Request.Context(), rules); err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondOK(c, gin.H{"updated": len(rules)})
}

func (h *Handler) resetHistory(c *gin.Context) {
	if err := h.Service.Store.ResetHistory(c.Request.Context()); err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondOK(c, gin.H{"reset": true})
}

func parseMultipartImport(c *gin.Context) ([]models.ImportRow, error) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		return nil, errors.New("file is required")
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	switch ext {
	case ".json":
		var rows []models.ImportRow
		if err := json.NewDecoder(file).Decode(&rows); err != nil {
			return nil, err
		}
		return rows, nil
	case ".csv":
		return parseCSV(file)
	default:
		return nil, errors.New("unsupported file type")
	}
}

func parseCSV(r io.Reader) ([]models.ImportRow, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	if !utf8.Valid(raw) {
		decoded, err := charmap.Windows1251.NewDecoder().Bytes(raw)
		if err == nil {
			raw = decoded
		}
	}
	cr := csv.NewReader(bytes.NewReader(raw))
	cr.TrimLeadingSpace = true
	records, err := cr.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) < 2 {
		return nil, errors.New("empty csv")
	}

	header := records[0]
	index := map[string]int{}
	for i, h := range header {
		index[strings.ToLower(strings.TrimSpace(h))] = i
	}

	get := func(row []string, key string) string {
		i, ok := index[key]
		if !ok || i >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[i])
	}

	var rows []models.ImportRow
	for _, rec := range records[1:] {
		year, _ := strconv.Atoi(get(rec, "year"))
		minScore, _ := strconv.ParseFloat(get(rec, "min_score"), 64)
		avgScore, _ := strconv.ParseFloat(get(rec, "avg_score"), 64)
		maxScore, _ := strconv.ParseFloat(get(rec, "max_score"), 64)
		row := models.ImportRow{
			MajorCode: get(rec, "major_code"),
			Title:     get(rec, "title"),
			Subgroup:  get(rec, "subgroup"),
			Year:      year,
			MinScore:  minScore,
			AvgScore:  avgScore,
			MaxScore:  maxScore,
		}
		if v := get(rec, "w_tajik"); v != "" {
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				row.WTajik = &f
			}
		}
		if v := get(rec, "w_math"); v != "" {
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				row.WMath = &f
			}
		}
		if v := get(rec, "w_chem"); v != "" {
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				row.WChem = &f
			}
		}
		if v := get(rec, "w_phys"); v != "" {
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				row.WPhys = &f
			}
		}
		if v := get(rec, "is_active"); v != "" {
			if b, err := strconv.ParseBool(v); err == nil {
				row.IsActive = &b
			}
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func validOption(v string) bool {
	switch strings.ToUpper(strings.TrimSpace(v)) {
	case "A", "B", "C", "D":
		return true
	default:
		return false
	}
}

func respondOK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, gin.H{"data": data})
}

func respondError(c *gin.Context, status int, msg string) {
	c.JSON(status, gin.H{"error": msg})
}
