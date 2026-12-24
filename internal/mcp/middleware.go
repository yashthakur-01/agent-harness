package mcp

import (
	"context"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/rs/zerolog"
)

// This is the signature that every MCP tool handler follows:
//
//	type ToolHandlerFunc func(
//		ctx context.Context,
//		req mcp.CallToolRequest,
//	) (*mcp.CallToolResult, error)
//
// ToolLogger logs every MCP tool call with its name, duration, and error status.
//
// A middleware is a function that:
//  1. Receives an existing tool handler (`next`).
//  2. Wraps additional functionality around it (timing + logging).
//  3. Returns a new tool handler.
func ToolLogger(log zerolog.Logger) server.ToolHandlerMiddleware {
	// Outer layer: captures `log` once at startup when registered via
	// server.WithToolHandlerMiddleware(ToolLogger(log)).
	return func(next server.ToolHandlerFunc) server.ToolHandlerFunc {
		// Middle layer: receives the existing tool handler (`next`) and
		// returns a new wrapped handler.
		return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			// Inner layer: runs on every tool call from an MCP client / AI agent.
			start := time.Now()
			res, err := next(ctx, req)

			// An MCP tool can fail in two ways:
			//  - A hard Go error (`err != nil`)
			//  - A recoverable tool error via mcp.NewToolResultError (`res.IsError == true`)
			isError := err != nil || (res != nil && res.IsError)
			event := log.Info()
			if isError {
				event = log.Error().Err(err)
			}

			event.
				Str("tool", req.Params.Name).
				Dur("duration", time.Since(start)).
				Bool("is_error", isError).
				Msg("mcp_tool_call")

			// Return the original tool result and error untouched.
			return res, err
		}
	}
}
