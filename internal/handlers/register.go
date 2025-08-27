package handlers

import (
	"github.com/bidhan948/go-monitor-multidb-starter/internal/database"
	"github.com/go-chi/chi/v5"
)

// RegisterAll mounts every handler group under a versioned prefix.
func RegisterAll(r chi.Router, db *database.Manager) {

	hHealth := NewHealth(db)
	r.Get("/live", hHealth.Live)
	r.Get("/ready", hHealth.Ready)

	// DBs
	hDB := NewDBs(db)
	r.Route("/dbs", func(rt chi.Router) {
		rt.Get("/", hDB.List)
		rt.Get("/{service}/ping", hDB.Ping)
	})

	// Placeholders for future modules (uncomment as you build them):
	// RegisterMetrics(rt, db)
	// RegisterAdmin(rt, db)
}
