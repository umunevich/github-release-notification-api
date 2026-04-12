package httpserver

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/umunevich/github-release-notification-api/pkg/logger"
)

type Server struct {
	App     *chi.Mux
	server  *http.Server
	logger  logger.ZapLogger
	errChan chan error
	addr    string
}

type Option func(*Server)

// Port sets server address port
func Port(port string) Option {
	return func(s *Server) {
		s.addr = ":" + port
	}
}

// Timeout adds middleware timeout
func Timeout(timeout time.Duration) Option {
	return func(s *Server) {
		if s.App != nil {
			s.App.Use(middleware.Timeout(timeout))
		}
	}
}

// New creates base server (NO handler yet)
func New(log logger.ZapLogger, opts ...Option) *Server {
	s := &Server{
		logger:  log,
		errChan: make(chan error, 1),
		addr:    ":8080",
	}

	for _, opt := range opts {
		opt(s)
	}

	return s
}

func (s *Server) SetHandler(router http.Handler) {
	s.server = &http.Server{
		Addr:         s.addr,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}

func (s *Server) Start() {
	go func() {
		s.logger.Info("http server started", logger.String("addr", s.addr))

		err := s.server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			select {
			case s.errChan <- err:
			default:
			}
		}

		close(s.errChan)
	}()
}

func (s *Server) Notify() <-chan error {
	return s.errChan
}

func (s *Server) Shutdown() error {
	s.logger.Info("shutting down http server")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.server.Shutdown(ctx)
}
