package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/bidhan948/go-monitor-multidb-starter/internal/config"
	"github.com/bidhan948/go-monitor-multidb-starter/internal/database"
	"github.com/bidhan948/go-monitor-multidb-starter/internal/handlers"
	"github.com/bidhan948/go-monitor-multidb-starter/internal/httpx"
	"github.com/bidhan948/go-monitor-multidb-starter/internal/ui"
	"github.com/bidhan948/go-monitor-multidb-starter/internal/version"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx := context.Background()
	mgr, err := database.NewManager(ctx, cfg)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer mgr.Close()

	base := httpx.NewRouter(mgr, httpx.Options{EnableCORS: false})

	base.Route("/api/v1", func(v1 chi.Router) {
		handlers.RegisterAll(v1, mgr)
	})

	uiSrv, err := ui.New(mgr)
	if err != nil {
		log.Fatalf("ui: %v", err)
	}

	base.Route("/", func(r chi.Router) {
		uiSrv.Mount(r)
	})

	log.Printf("version=%s commit=%s build=%s", version.Version, version.Commit, version.BuildDate)

	srv := httpx.New(cfg.HTTPAddr, base, cfg.ReadTO, cfg.WriteTO, cfg.IdleTO)

	errCh := make(chan error, 1)
	go func() { errCh <- srv.Start() }()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		log.Printf("http server exited: %v", err)
	case s := <-sigCh:
		log.Printf("signal: %s -> shutting down", s)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}
}
