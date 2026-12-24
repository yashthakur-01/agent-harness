package main

import (
	"fmt"
	"os"

	"github.com/yashthakur-01/agent-harness/internal/config"
	"github.com/yashthakur-01/agent-harness/internal/handler"
	"github.com/yashthakur-01/agent-harness/internal/logger"
	"github.com/yashthakur-01/agent-harness/internal/mcp"
	"github.com/yashthakur-01/agent-harness/internal/repository"
	"github.com/yashthakur-01/agent-harness/internal/router"
	"github.com/yashthakur-01/agent-harness/internal/server"
	"github.com/yashthakur-01/agent-harness/internal/service"
)

func main() {
	// 1. Load typed configuration from environment variables (with defaults).
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	// 2. Initialize structured logger (console format in dev, JSON in production).
	log := logger.New(cfg.AppEnv)

	// 3. Wire dependency layers: Repository -> Service -> REST & MCP Handlers -> Router -> Server.
	sandboxRepo := repository.NewSandboxRepository()
	sandboxService := service.NewSandboxService(sandboxRepo, cfg)
	sandboxHandler := handler.NewSandboxHandler(sandboxService)
	mcpHandler := mcp.NewHTTPHandler(sandboxService, log)

	e := router.New(log, sandboxHandler, mcpHandler)
	srv := server.New(e, cfg, log)

	// 4. Start serving HTTP traffic and block until Ctrl+C / SIGTERM.
	srv.Start()
}
