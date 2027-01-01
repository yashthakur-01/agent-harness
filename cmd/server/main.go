package main

import (
	"context"
	"fmt"
	"os"
	"time"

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

	taskRepo := repository.NewTaskRepository()
	agentRunner := service.NewHTTPAgentRunner(cfg.AgentURL)
	taskService := service.NewTaskService(taskRepo, sandboxService, agentRunner, cfg.PublicURL, log)
	taskHandler := handler.NewTaskHandler(taskService)

	e := router.New(log, sandboxHandler, taskHandler, mcpHandler)
	srv := server.New(e, cfg, log)

	// 4. Start serving HTTP traffic and the sandbox TTL reaper (checks every 1m,
	// destroys sandboxes idle > 30m). Blocks until Ctrl+C / SIGTERM.
	srv.Start(func(ctx context.Context) {
		sandboxService.StartReaper(ctx, time.Minute, 30*time.Minute, log)
	})
}
