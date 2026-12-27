// Package server provides a default HTTP server and router factory wired with
// the recommended middleware stack and production-oriented server timeouts.
package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"backend/platform/router"
	"backend/platform/router/middleware"
)

const (
	// DefaultPort is the default listen port.
	DefaultPort = "8080"

	defaultReadTimeout       = 20 * time.Second
	defaultReadHeaderTimeout = 5 * time.Second
	defaultWriteTimeout      = 20 * time.Second
	defaultIdleTimeout       = 60 * time.Second
	defaultRequestTimeout    = 20 * time.Second
)

// CORSConfig is an alias for middleware.CORSConfig.
type CORSConfig = middleware.CORSConfig

// Config configures the default router and HTTP server.
//
// Zero-valued durations and port use defaults; negative durations disable the
// corresponding timeout.
type Config struct {
	Port              string
	ReadTimeout       time.Duration
	ReadHeaderTimeout time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	RequestTimeout    time.Duration

	// ClientIPHeader optionally trusts this header as the client IP. Only set
	// it behind a trusted reverse proxy that strips client-supplied values.
	ClientIPHeader string

	// CORS is enabled only when AllowedOrigins contains at least one origin.
	CORS CORSConfig
}

// DefaultConfig returns a Config with the default port and timeouts.
func DefaultConfig() Config {
	return Config{
		Port:              DefaultPort,
		ReadTimeout:       defaultReadTimeout,
		ReadHeaderTimeout: defaultReadHeaderTimeout,
		WriteTimeout:      defaultWriteTimeout,
		IdleTimeout:       defaultIdleTimeout,
		RequestTimeout:    defaultRequestTimeout,
	}
}

// NewDefaultRouter returns a router with the default middleware stack:
// RequestID, optional ClientIPFromHeader, AccessLog, Recover, Timeout, and
// optional CORS.
func NewDefaultRouter(cfg Config) *router.Router {
	cfg = cfg.withDefaults()

	middlewares := make([]router.Middleware, 0, 6)
	middlewares = append(middlewares, middleware.RequestID())
	if cfg.ClientIPHeader != "" {
		middlewares = append(middlewares, middleware.ClientIPFromHeader(cfg.ClientIPHeader))
	}
	middlewares = append(middlewares,
		middleware.AccessLog(),
		middleware.Recover(),
		middleware.Timeout(cfg.RequestTimeout),
	)
	if len(cfg.CORS.AllowedOrigins) > 0 {
		middlewares = append(middlewares, middleware.CORS(cfg.CORS))
	}
	return router.New(middlewares...)
}

// Server wraps the default router and an http.Server.
type Server struct {
	Router     *router.Router
	httpServer *http.Server
}

// NewDefaultServer creates a Server using NewDefaultRouter and the configured
// HTTP server timeouts.
func NewDefaultServer(cfg Config) *Server {
	cfg = cfg.withDefaults()
	rt := NewDefaultRouter(cfg)
	return &Server{
		Router: rt,
		httpServer: &http.Server{
			Addr:              ":" + strings.TrimPrefix(cfg.Port, ":"),
			Handler:           rt,
			ReadTimeout:       cfg.ReadTimeout,
			ReadHeaderTimeout: cfg.ReadHeaderTimeout,
			WriteTimeout:      cfg.WriteTimeout,
			IdleTimeout:       cfg.IdleTimeout,
		},
	}
}

// Addr returns the server listen address.
func (s *Server) Addr() string {
	return s.httpServer.Addr
}

// Start runs the HTTP server until it fails or is shut down. It returns nil
// when stopped through Shutdown.
func (s *Server) Start() error {
	slog.Info("http server listening", slog.String("addr", s.httpServer.Addr))
	err := s.httpServer.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// Shutdown gracefully stops the server, waiting for active requests until ctx
// is done.
func (s *Server) Shutdown(ctx context.Context) error {
	slog.Info("http server shutting down")
	return s.httpServer.Shutdown(ctx)
}

func (cfg Config) withDefaults() Config {
	if cfg.Port == "" {
		cfg.Port = DefaultPort
	}
	if cfg.ReadTimeout == 0 {
		cfg.ReadTimeout = defaultReadTimeout
	}
	if cfg.ReadHeaderTimeout == 0 {
		cfg.ReadHeaderTimeout = defaultReadHeaderTimeout
	}
	if cfg.WriteTimeout == 0 {
		cfg.WriteTimeout = defaultWriteTimeout
	}
	if cfg.IdleTimeout == 0 {
		cfg.IdleTimeout = defaultIdleTimeout
	}
	if cfg.RequestTimeout == 0 {
		cfg.RequestTimeout = defaultRequestTimeout
	}
	return cfg
}
