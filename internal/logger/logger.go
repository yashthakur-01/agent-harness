package logger

import (
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
)

// New creates a configured zerolog.Logger.
// Uses human-readable console output in development and JSON in production.
func New(appEnv string) zerolog.Logger {
	var out io.Writer = os.Stdout

	if appEnv != "production" {
		out = zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.RFC3339,
		}
	}

	return zerolog.New(out).
		With().
		Timestamp().
		Str("service", "agent-sandbox-backend").
		Logger()
}
