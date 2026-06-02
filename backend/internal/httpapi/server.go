package httpapi

import (
	"context"
	"net/http"
	"time"
)

// Server wraps http.Server with production-safe timeouts.
type Server struct {
	*http.Server
}

// NewServer creates an HTTP server with the given address and handler.
func NewServer(addr string, handler http.Handler) *Server {
	return &Server{
		&http.Server{
			Addr:              addr,
			Handler:           handler,
			ReadTimeout:       10 * time.Second,
			ReadHeaderTimeout: 5 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
		},
	}
}

// Start begins listening and serving HTTP requests.
func (s *Server) Start() error {
	return s.ListenAndServe()
}

// Shutdown gracefully shuts down the server with a context timeout.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.Server.Shutdown(ctx)
}
