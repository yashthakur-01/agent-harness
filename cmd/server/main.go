package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yashthakur-01/agent-harness/internal/api"
)

func main(){
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	port := os.Getenv("PORT")

	if port == ""{
		port = "8080"
	}

	apiserver := api.NewServer(logger)

	httpServer := &http.Server{}
}