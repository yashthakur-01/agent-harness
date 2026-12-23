package repository

import (
	"errors"
	"sync"

	"github.com/yashthakur-01/agent-harness/internal/sandbox"
)

// ErrSandboxNotFound is returned when a sandbox ID does not exist in the store.
var ErrSandboxNotFound = errors.New("sandbox not found")

// SandboxRepository manages active sandbox instances.
// Currently backed by a thread-safe in-memory map; can be swapped for Postgres/Redis later.
type SandboxRepository struct {
	mu        sync.RWMutex
	sandboxes map[string]*sandbox.SandboxManager
}

func NewSandboxRepository() *SandboxRepository {
	return &SandboxRepository{
		sandboxes: make(map[string]*sandbox.SandboxManager),
	}
}

func (r *SandboxRepository) Save(id string, mgr *sandbox.SandboxManager) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sandboxes[id] = mgr
}

func (r *SandboxRepository) Get(id string) (*sandbox.SandboxManager, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	mgr, ok := r.sandboxes[id]
	if !ok {
		return nil, ErrSandboxNotFound
	}
	return mgr, nil
}

func (r *SandboxRepository) Delete(id string) (*sandbox.SandboxManager, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	mgr, ok := r.sandboxes[id]
	if !ok {
		return nil, ErrSandboxNotFound
	}
	delete(r.sandboxes, id)
	return mgr, nil
}
