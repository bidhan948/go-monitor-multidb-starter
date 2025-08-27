package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/bidhan948/go-monitor-multidb-starter/internal/database"
)

type HealthHandler struct {
	db *database.Manager
}

func NewHealth(db *database.Manager) *HealthHandler { return &HealthHandler{db: db} }

func (h *HealthHandler) Live(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	// naive: if we have at least one pool, consider ready
	status := map[string]any{
		"ok":       len(h.db.Pools) > 0,
		"services": len(h.db.Pools),
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}
