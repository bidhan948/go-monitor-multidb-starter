package httpx

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Options struct {
	EnableCORS bool
}

func NewRouter(opts Options) *chi.Mux {
	r := chi.NewRouter()

	// Common middlewares
	r.Use(middleware.RealIP)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second)) // safety for handlers

	// (Optional) CORS – enable when you expose to browser apps
	if opts.EnableCORS {
		// import "github.com/go-chi/cors"
		// r.Use(cors.Handler(cors.Options{
		// 	AllowedOrigins:   []string{"*"},
		// 	AllowedMethods:   []string{"GET","POST","PUT","DELETE","OPTIONS"},
		// 	AllowedHeaders:   []string{"Accept","Authorization","Content-Type","X-CSRF-Token"},
		// 	ExposedHeaders:   []string{"Link"},
		// 	AllowCredentials: false,
		// 	MaxAge:           300,
		// }))
	}

	// Health: keep top-level ultra-simple probes
	r.Get("/live", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	r.Get("/ready", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("warmup")) })

	return r
}
