package httpx

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/bidhan948/go-monitor-multidb-starter/internal/database"
	"github.com/bidhan948/go-monitor-multidb-starter/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Options struct {
	EnableCORS bool
}

func NewRouter(dbManager *database.Manager, opts Options) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.RealIP)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	r.Get("/live", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	r.Get("/ready", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("warmup")) })

	r.Get("/api/v1/get-db-service/{service}", func(w http.ResponseWriter, r *http.Request) {
		svc := chi.URLParam(r, "service")
		pool, ok := dbManager.Pool(svc)
		if !ok {
			http.Error(w, `{"error":"unknown service"}`, http.StatusNotFound)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		stats, err := store.GetDBStats(ctx, pool)
		if err != nil {
			http.Error(w, `{"error":"failed to get db stats"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":   "ok",
			"service":  svc,
			"time":     time.Now().Format(time.RFC3339),
			"db_stats": stats,
		})
	})

	return r
}
