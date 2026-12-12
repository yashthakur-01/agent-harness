package api

import (
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/yashthakur-01/agent-harness/internal/sandbox"
)

type Server struct {
	logger *slog.Logger
	mu sync.RWMutex
	sandboxes map[string]*sandbox.SandboxManager
}

func NewServer(logger *slog.Logger) *Server {
	return &Server(
		logger: logger,
		sandboxes: make(map[string]*sandbox.SandboxManager),
	)
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request){
		writeJSON(w, http.StatusOK, map[string]string{"status":"ok"})
	})

	mux.HandleFunc("POST /sandboxes", s.handleCreate)
	mux.HandleFunc("GET /sandboxes/{id}/tree", s.handleTree)
	mux.HandleFunc("POST /sandboxes/{id}/list", s.handleList)
	mux.HandleFunc("POST /sandboxes/{id}/read", s.handleRead)
	mux.HandleFunc("POST /sandboxes/{id}/search", s.handleSearch)
	mux.HandleFunc("POST /sandboxes/{id}/patch", s.handlePatch)
	mux.HandleFunc("POST /sandboxes/{id}/test", s.handleTest)
	mux.HandleFunc("GET /sandboxes/{id}/diff", s.handleDiff)
	mux.HandleFunc("DELETE /sandboxes/{id}", s.handleDestroy)

	return s.loggingMiddleware(mux)
}

func (s *Server) loggingMiddleware(next http.Handler) http.Handler{
	
}