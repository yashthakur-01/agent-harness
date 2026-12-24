package mcp

import (
	"net/http"

	"github.com/mark3labs/mcp-go/server"
	"github.com/rs/zerolog"
	"github.com/yashthakur-01/agent-harness/internal/service"
)

// NewHTTPHandler creates a Streamable HTTP MCP server backed by SandboxService.
// It satisfies http.Handler and can be mounted directly in Echo with echo.WrapHandler.
func NewHTTPHandler(svc *service.SandboxService, log zerolog.Logger) http.Handler {
	// WithRecovery catches panics inside tool handlers; WithToolHandlerMiddleware
	// wraps every tool call with ToolLogger so we log the tool name and duration.
	mcpServer := server.NewMCPServer(
		"agent-sandbox-mcp",
		"1.0.0",
		server.WithToolCapabilities(true),
		server.WithRecovery(),
		server.WithToolHandlerMiddleware(ToolLogger(log)),
	)

	h := NewSandboxMCPHandler(svc)
	registerTools(mcpServer, h)

	// NewStreamableHTTPServer exposes the MCPServer over HTTP (POST/GET/DELETE).
	return server.NewStreamableHTTPServer(mcpServer)
}
