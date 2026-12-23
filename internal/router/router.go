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

// New configures Echo middleware, validation, and all API routes.
func New(log zerolog.Logger, sandboxHandler *handler.SandboxHandler) *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	e.Validator = validator.New()

	e.Use(echomw.Recover())
	e.Use(echomw.CORS())
	e.Use(middleware.RequestLogger(log))

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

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

	return e
}
