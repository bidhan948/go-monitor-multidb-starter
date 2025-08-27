package httpx

import (
	"context"
	"log"
	"net/http"
	"time"
)

type Server struct {
	Srv *http.Server
}

func New(addr string, handler http.Handler, readTO, writeTO, idleTO time.Duration) *Server {
	return &Server{
		Srv: &http.Server{
			Addr:         addr,
			Handler:      handler,
			ReadTimeout:  readTO,
			WriteTimeout: writeTO,
			IdleTimeout:  idleTO,
		},
	}
}

func (s *Server) Start() error {
	log.Printf("http: listening on %s", s.Srv.Addr)
	return s.Srv.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.Srv.Shutdown(ctx)
}
