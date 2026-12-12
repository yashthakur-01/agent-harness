package api

import (
	"fmt"
	"context"
	"net/http"
	"time"

	"github.com/yashthakur-01/agent-harness/sandbox"
)

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request){
	req, ok = decodeJSON[struct {
		RepoURL string `json: "repo_url"`
		Branch  string `json: "branch"`
		Provider string `json: "provider"`
		Image string `json: "image"` //default "agent-sandbox:v1"
		MemoryMB int64 `json: "memory_mb"`
	}](w, r)

	if !ok {
		return
	}

	if req.Image == "" {
		req.Image = "agent-sandbox:v1"
	}
	if req.MemoryMB == "" {
		req.MemoryMB = 512
	}

	cfg := sandbox.Config{
		Image: req.Image,
		MemoryMB: req.MemoryMB
	}

	var sb sandbox.Sandbox

	if req.provider == "k8s" {
		k8s, err := sandbox.NewK8sSandbox(cfg)
		if err!=nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		sb = k8s
	}else {
		sb = sandbox.NewDockerSandbox(cfg)
	}

	if err := sb.Create(r.Context()); err!=nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return	
	} 

	mgr := NewSandboxManager(sb)

	if req.RepoURL != "" {
		if err := mgr.CloneRepository(r.Context(), req.RepoURL, req.Branch); err != nil {
			_ = mgr.Destroy(context.Background())
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}

	id := fmt.Sprintf("sb-%d", time.Now().UnixNano())
	s.mu.Lock()
	s.sandboxes[id] = mgr
	s.mu.Unlock()

	writeJSON(w, http.StatusCreated, map[string]string{"sandbox_id":id})
}




func (s *Server) handleTree(w http.ResponseWriter, r *http.Request) {
	mgr, ok := s.requireSandbox(w, r)

	if !ok {
		return
	}

	tree, err := mgr.GetFileTree(r.Context())

	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
	}

	writeJSON(w, http.StatusOK, map[string]string{"tree": tree})
}





func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	
	req, ok = decodeJSON[struct {
		Dir string 	`json: "dir"`
	}](w,r)
		
	if !ok {
		return
	}
		
	mgr , ok := requireSandbox(w, r)
	
	if !ok {
		return
	}

	files, err := mgr.ListFiles(r.Context(), req.Dir)

	if err!=nil {
		writeError(w, http.StatusInternalServerError, err.Error())
	}

	writeJSON(w, http.StatusOK, map[string][]string{"files":files})
	return
}




func (s *Server) handleRead(w http.ResponseWriter, r *http.Request) {
	req, ok = decodeJSON[struct {
		Path string `json: "path"`
	}](w, r)

	if !ok {
		return
	}

	mgr, ok := requireSandbox(w, r)
	if !ok {
		return
	}

	content, err := mgr.ReadFile(r.Context(), req.Path)

	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
	}

	writeJSON(w, http.StatusOK, map[string]string{"content": content})
	return
}




func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	mgr, ok := requireSandbox(w ,r)
	if !ok {
		return
	}

	req, ok := decodeJSON[struct {
		Query string `json: "query"`
	}](w, r)

	if !ok {
		return 
	}

	res, err := mgr.SearchCode(r.Context(), req.Query)

	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
	}

	writeJSON(w, http.StatusOK, map[string]string{"matches":res})
	return 
}




func (s *Server) handlePatch(w http.ResponseWriter, r *http.Request) {
	mgr, ok := s.requireSandbox(w, r)
	if !ok {
		return
	}
	req, ok := decodeJSON[struct {
		Patch string `json:"patch"`
	}](w, r)
	if !ok {
		return
	}
	if err := mgr.ApplyPatch(r.Context(), req.Patch); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "applied"})
}




func (s *Server) handleTest(w http.ResponseWriter, r *http.Request) {
	mgr, ok := s.requireSandbox(w, r)
	if !ok {
		return
	}
	req, ok := decodeJSON[struct {
		Command string `json:"command"`
	}](w, r)
	if !ok {
		return
	}
	res, err := mgr.RunTests(r.Context(), req.Command)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}




func (s *Server) handleDiff(w http.ResponseWriter, r *http.Request) {
	mgr, ok := s.requireSandbox(w, r)
	if !ok {
		return
	}
	diff, err := mgr.GetGitDiff(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"diff": diff})
}




func (s *Server) handleDestroy(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.mu.Lock()
	mgr, ok := s.sandboxes[id]
	if ok {
		delete(s.sandboxes, id)
	}
	s.mu.Unlock()

	if !ok {
		writeError(w, http.StatusNotFound, "sandbox not found")
		return
	}
	if err := mgr.Destroy(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "destroyed"})
}