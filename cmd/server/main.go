package main

import (
	"fmt"
	"os"

	"github.com/yashthakur-01/agent-harness/internal/config"
	"github.com/yashthakur-01/agent-harness/internal/handler"
	"github.com/yashthakur-01/agent-harness/internal/logger"
	"github.com/yashthakur-01/agent-harness/internal/repository"
	"github.com/yashthakur-01/agent-harness/internal/router"
	"github.com/yashthakur-01/agent-harness/internal/server"
	"github.com/yashthakur-01/agent-harness/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	log := logger.New(cfg.AppEnv)

	// Wire layers: Repository -> Service -> Handler -> Router -> Server
	sandboxRepo := repository.NewSandboxRepository()
	sandboxService := service.NewSandboxService(sandboxRepo, cfg)
	sandboxHandler := handler.NewSandboxHandler(sandboxService)

	e := router.New(log, sandboxHandler)
	srv := server.New(e, cfg, log)
	srv.Start()
}
