package router

import (
	"net/http"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
	"github.com/rs/zerolog"
	"github.com/yashthakur-01/agent-harness/internal/handler"
	"github.com/yashthakur-01/agent-harness/internal/middleware"
	"github.com/yashthakur-01/agent-harness/internal/validator"
)

// New configures Echo middleware, validation, REST routes, and the MCP endpoint.
func New(
	log zerolog.Logger,
	sandboxHandler *handler.SandboxHandler,
	taskHandler *handler.TaskHandler,
	mcpHandler http.Handler,
) *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	// Attaching Validator here makes `c.Validate(&req)` work inside every handler.
	e.Validator = validator.New()

	// Global middleware runs on every incoming HTTP request in registration order.
	e.Use(echomw.Recover())
	e.Use(echomw.CORS())
	e.Use(middleware.RequestLogger(log))

	// Lightweight health check for Docker/Kubernetes readiness probes.
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	// Versioned REST API routes for frontend / curl / direct service callers.
	v1 := e.Group("/api/v1")
	sandboxes := v1.Group("/sandboxes")
	sandboxes.POST("", sandboxHandler.Create)
	sandboxes.GET("/:id/tree", sandboxHandler.Tree)
	sandboxes.POST("/:id/list", sandboxHandler.List)
	sandboxes.POST("/:id/read", sandboxHandler.Read)
	sandboxes.POST("/:id/search", sandboxHandler.Search)
	sandboxes.POST("/:id/patch", sandboxHandler.Patch)
	sandboxes.POST("/:id/test", sandboxHandler.Test)
	sandboxes.GET("/:id/diff", sandboxHandler.Diff)
	sandboxes.DELETE("/:id", sandboxHandler.Destroy)

	// User-facing task API (async execution, SSE streaming, feedback, cancel, approve/reject).
	tasks := v1.Group("/tasks")
	tasks.POST("", taskHandler.Create)
	tasks.GET("/:id", taskHandler.Get)
	tasks.GET("/:id/events", taskHandler.StreamEvents)
	tasks.POST("/:id/events", taskHandler.PublishEvent)
	tasks.POST("/:id/feedback", taskHandler.Feedback)
	tasks.POST("/:id/cancel", taskHandler.Cancel)
	tasks.POST("/:id/approve", taskHandler.Approve)
	tasks.POST("/:id/reject", taskHandler.Reject)

	// Mount MCP Streamable HTTP server. Use Any (not just POST) because Streamable
	// HTTP uses POST (calls), GET (SSE streams), and DELETE (session teardown).
	e.Any("/mcp/v1/sandbox", echo.WrapHandler(mcpHandler))

	return e
}
