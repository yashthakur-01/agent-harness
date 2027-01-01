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
// Optional onStart callbacks receive the server's signal-bound context so
// background workers (like the sandbox TTL reaper) stop cleanly on Ctrl+C / SIGTERM.
func (s *Server) Start(onStart ...func(context.Context)) {
	addr := ":" + s.cfg.Port

	// OS signals (Ctrl+C / SIGTERM) target the entire process. signal.NotifyContext
	// cancels `ctx` (closing ctx.Done()) when either signal arrives.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop() // Unregisters signal listener and cancels ctx on exit to avoid leaks.

	for _, fn := range onStart {
		fn(ctx)
	}

	// Run Echo in a separate goroutine because s.echo.Start blocks forever;
	// keeping the main goroutine free lets us wait on `<-ctx.Done()` below.
	go func() {
		s.log.Info().Str("addr", addr).Str("env", s.cfg.AppEnv).Msg("sandbox server started")
		// http.ErrServerClosed is returned normally during Shutdown, so ignore it.
		if err := s.echo.Start(addr); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.log.Fatal().Err(err).Msg("server failed")
		}
	}()

	// Block here until Ctrl+C / SIGTERM closes ctx.Done().
	<-ctx.Done()
	s.log.Info().Msg("shutting down server...")

	// Use a fresh context (since `ctx` is already cancelled) to give active requests
	// up to 10 seconds to finish before force-closing.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel() // Free the 10s timer immediately if Shutdown finishes early.
	if err := s.echo.Shutdown(shutdownCtx); err != nil {
		s.log.Error().Err(err).Msg("graceful shutdown failed")
	}
}
