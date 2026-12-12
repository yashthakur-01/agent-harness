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

	return http.HandlerFunc(func (w http.ResponseWriter, r http.Request){
		start := time.Now()

		next.ServeHTTP(w,r)

		s.logger.Info("http_request",
			"method", r.Method,
			"path", r.URL.Path,
			"duration", time.Since(start).string(),	
		)
	})
}

func (s *Server) requireSandbox(w http.ResponseWriter, r *http.Request) (*sandbox.SandboxManager, bool) {
	id := r.PathValue("id")

	s.mu.RLock()
	mgr, ok := s.sandboxes[id]
	s.mu.RUnlock()

	if !ok {
		writeError(w, http.StatusNotFound, "sandbox not found")
		return nil, false
	}

	return mgr, true
}

func decodeJSON[T any](w http.ResponseWriter, r *http.Request) (T, bool) {
	var body T

	r.Body = http.MaxBytesReader(w, r.Body, 2<<20) //2mb limit

	if err := json.NewDecoder(r.Body).Decode(&body); err!=nil {
		writeError(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return body, false
	} 
	return body, true
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg any) {
	writeJSON(w, status, map[string]string{"error":msg})
}