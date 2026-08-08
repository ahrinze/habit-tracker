package server

import (
	"context"
	"net/http"

	"github.com/ahrinze/habit-tracker/internal/config"
)

type Server struct {
	httpServer *http.Server
	config     config.Config
}

func New(cfg config.Config, mux *http.ServeMux) *Server {
	httpServer := &http.Server{
		Addr:              cfg.HttpServer.Addr,
		Handler:           mux,
		ReadTimeout:       cfg.HttpServer.ReadTimeout,
		IdleTimeout:       cfg.HttpServer.IdleTimeout,
		WriteTimeout:      cfg.HttpServer.WriteTimeout,
		MaxHeaderBytes:    cfg.HttpServer.MaxHeaderByte,
		ReadHeaderTimeout: cfg.HttpServer.ReadHeaderTimeout,
	}

	return &Server{
		httpServer: httpServer,
		config:     cfg,
	}
}

func (srv *Server) Start() error {
	return srv.httpServer.ListenAndServe()
}

func (srv *Server) Shutdown(ctx context.Context) error {
	return srv.httpServer.Shutdown(ctx)
}
