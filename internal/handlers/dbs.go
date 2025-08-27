package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/bidhan948/go-monitor-multidb-starter/internal/database"
	"github.com/go-chi/chi/v5"
)

type DBsHandler struct {
	db *database.Manager
}

func NewDBs(db *database.Manager) *DBsHandler { return &DBsHandler{db: db} }

func (h *DBsHandler) List(w http.ResponseWriter, r *http.Request) {
	names := make([]string, 0, len(h.db.Pools))
	for k := range h.db.Pools {
		names = append(names, k)
	}
	writeJSON(w, http.StatusOK, map[string]any{"services": names})
}

func (h *DBsHandler) Ping(w http.ResponseWriter, r *http.Request) {
	svc := strings.ToUpper(chi.URLParam(r, "service"))
	pool, ok := h.db.Pool(svc)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "unknown service"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	var one int
	if err := pool.QueryRow(ctx, "select 1").Scan(&one); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "fail", "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "result": one})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
