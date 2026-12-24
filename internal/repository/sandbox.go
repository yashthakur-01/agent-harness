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

// NewSandboxRepository initializes an empty in-memory sandbox store.
func NewSandboxRepository() *SandboxRepository {
	return &SandboxRepository{
		sandboxes: make(map[string]*sandbox.SandboxManager),
	}
}

// Save stores a sandbox manager under id using an exclusive write lock.
func (r *SandboxRepository) Save(id string, mgr *sandbox.SandboxManager) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sandboxes[id] = mgr
}

// Get retrieves a sandbox manager by id using a shared read lock
// (allows multiple concurrent readers at once).
func (r *SandboxRepository) Get(id string) (*sandbox.SandboxManager, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	mgr, ok := r.sandboxes[id]
	if !ok {
		return nil, ErrSandboxNotFound
	}
	return mgr, nil
}

// Delete removes id from the store and returns the manager so the caller can Destroy it.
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
