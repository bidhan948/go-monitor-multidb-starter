package ui

import (
	"context"
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"sort"
	"time"

	"github.com/bidhan948/go-monitor-multidb-starter/internal/database"
	"github.com/bidhan948/go-monitor-multidb-starter/internal/store"
	"github.com/go-chi/chi/v5"
)

//go:embed templates/*.tmpl
var tplFS embed.FS

func tplDict(values ...any) (map[string]any, error) {
	if len(values)%2 != 0 {
		return nil, fmt.Errorf("dict requires an even number of args (key, value ...)")
	}
	m := make(map[string]any, len(values)/2)
	for i := 0; i < len(values); i += 2 {
		k, ok := values[i].(string)
		if !ok {
			return nil, fmt.Errorf("dict keys must be strings (arg %d)", i)
		}
		m[k] = values[i+1]
	}
	return m, nil
}

type Server struct {
	db *database.Manager
	tp *template.Template
}

func New(db *database.Manager) (*Server, error) {
	funcs := template.FuncMap{
		"dict": tplDict,
	}
	tp, err := template.New("base").Funcs(funcs).ParseFS(tplFS, "templates/*.tmpl")
	if err != nil {
		return nil, err
	}
	return &Server{db: db, tp: tp}, nil
}

// Mount registers /ui and partial endpoints.
func (s *Server) Mount(r chi.Router) {
	r.Get("/ui", s.Index)
	r.Get("/ui/partials/services", s.PartialServices)
	r.Get("/ui/partials/ping/{service}", s.PartialPing)
	r.Get("/ui/partials/stats/{service}", s.PartialStats)
}

// Index: full page (Tailwind CDN + HTMX)
func (s *Server) Index(w http.ResponseWriter, r *http.Request) {
	s.render(w, "index.tmpl", map[string]any{
		"Title": "Multi-DB Monitor",
	})
}

// PartialServices: returns the grid of service cards
func (s *Server) PartialServices(w http.ResponseWriter, r *http.Request) {
	names := make([]string, 0, len(s.db.Pools))
	for k := range s.db.Pools {
		names = append(names, k)
	}
	sort.Strings(names)
	s.render(w, "services.tmpl", map[string]any{"Services": names})
}

// PartialPing: pings a specific DB and returns a single card HTML
func (s *Server) PartialPing(w http.ResponseWriter, r *http.Request) {
	svc := chi.URLParam(r, "service")
	pool, ok := s.db.Pool(svc)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("unknown service"))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	var one int
	err := pool.QueryRow(ctx, "select 1").Scan(&one)

	data := map[string]any{
		"Service": svc,
		"OK":      err == nil,
		"Now":     time.Now().Format("15:04:05"),
		"Err": func() string {
			if err != nil {
				return err.Error()
			}
			return ""
		}(),
	}

	s.render(w, "service_card.tmpl", data)
}

func (s *Server) PartialStats(w http.ResponseWriter, r *http.Request) {
	svc := chi.URLParam(r, "service")
	pool, ok := s.db.Pool(svc)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("unknown service"))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	stats, err := store.GetDBStats(ctx, pool)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("failed to get db stats"))
		return
	}
	s.render(w, "service_stats.tmpl", stats)
}

func (s *Server) render(w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tp.ExecuteTemplate(w, name, data); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(err.Error()))
	}
}
