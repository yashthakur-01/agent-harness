package middleware

import (
	"time"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"
)

// RequestLogger logs every incoming HTTP request with zerolog.
//
// A middleware is a function that:
//  1. Receives the next HTTP handler in the chain (`next`).
//  2. Wraps extra behavior around it (timing + logging).
//  3. Returns a new Echo handler function.
func RequestLogger(log zerolog.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			err := next(c)
			// Forward any handler error to Echo's error handler so res.Status is populated
			// before we log it below.
			if err != nil {
				c.Error(err)
			}

			req := c.Request()
			res := c.Response()
			log.Info().
				Str("method", req.Method).
				Str("path", req.URL.Path).
				Int("status", res.Status).
				Dur("duration", time.Since(start)).
				Msg("http_request")

			return nil
		}
	}
}
