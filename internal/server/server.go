package server

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"
	"github.com/yashthakur-01/agent-harness/internal/config"
)

// Server wraps the Echo instance, configuration, and logger for lifecycle management.
type Server struct {
	echo *echo.Echo
	cfg  *config.Config
	log  zerolog.Logger
}

func New(e *echo.Echo, cfg *config.Config, log zerolog.Logger) *Server {
	return &Server{
		echo: e,
		cfg:  cfg,
		log:  log,
	}
}

// Start runs the HTTP server and blocks until a shutdown signal is received.
func (s *Server) Start() {
	addr := ":" + s.cfg.Port

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		s.log.Info().Str("addr", addr).Str("env", s.cfg.AppEnv).Msg("sandbox server started")
		if err := s.echo.Start(addr); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.log.Fatal().Err(err).Msg("server failed")
		}
	}()

	<-ctx.Done()
	s.log.Info().Msg("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := s.echo.Shutdown(shutdownCtx); err != nil {
		s.log.Error().Err(err).Msg("graceful shutdown failed")
	}
}
