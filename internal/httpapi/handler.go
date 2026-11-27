package httpapi

import (
	"encoding/json"
	"net/http"
	"sort"
	"strconv"

	"dtt-assessment/internal/reco"
)

type Handler struct {
	Engine *reco.Engine
}

func New(engine *reco.Engine) *Handler {
	return &Handler{Engine: engine}
}

func (h *Handler) Router() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/recommendations", h.handleRecommendations)
	mux.HandleFunc("/api/v1/majors", h.handleMajors)
	return mux
}

func (h *Handler) handleRecommendations(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req reco.Applicant
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	topN := 5
	if v := r.URL.Query().Get("top"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			topN = n
		}
	}
	result := h.Engine.Recommend(req, topN)
	writeOK(w, result)
}

func (h *Handler) handleMajors(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	codes := make([]string, 0, len(h.Engine.Store.Majors))
	for code := range h.Engine.Store.Majors {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	out := make([]map[string]string, 0, len(codes))
	for _, code := range codes {
		m := h.Engine.Store.Majors[code]
		out = append(out, map[string]string{
			"code":     m.Code,
			"title":    m.Name,
			"subgroup": m.Subgroup,
		})
	}
	writeOK(w, out)
}

func writeOK(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": data})
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": msg})
}
