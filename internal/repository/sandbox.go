package repository

import (
	"errors"
	"sync"
	"time"

	"github.com/yashthakur-01/agent-harness/internal/sandbox"
)

// ErrSandboxNotFound is returned when a sandbox ID does not exist in the store.
var ErrSandboxNotFound = errors.New("sandbox not found")

// sandboxEntry pairs a sandbox manager with the last time it was accessed so
// the TTL reaper can clean up abandoned sandboxes.
type sandboxEntry struct {
	mgr      *sandbox.SandboxManager
	lastUsed time.Time
}

// SandboxRepository manages active sandbox instances.
// Currently backed by a thread-safe in-memory map; can be swapped for Postgres/Redis later.
type SandboxRepository struct {
	mu        sync.RWMutex
	sandboxes map[string]*sandboxEntry
}

// NewSandboxRepository initializes an empty in-memory sandbox store.
func NewSandboxRepository() *SandboxRepository {
	return &SandboxRepository{
		sandboxes: make(map[string]*sandboxEntry),
	}
}

// Save stores a sandbox manager under id using an exclusive write lock.
func (r *SandboxRepository) Save(id string, mgr *sandbox.SandboxManager) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sandboxes[id] = &sandboxEntry{
		mgr:      mgr,
		lastUsed: time.Now(),
	}
}

// Get retrieves a sandbox manager by id and refreshes lastUsed so active sandboxes
// are not reaped while in use.
func (r *SandboxRepository) Get(id string) (*sandbox.SandboxManager, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	entry, ok := r.sandboxes[id]
	if !ok {
		return nil, ErrSandboxNotFound
	}
	entry.lastUsed = time.Now()
	return entry.mgr, nil
}

// Delete removes id from the store and returns the manager so the caller can Destroy it.
func (r *SandboxRepository) Delete(id string) (*sandbox.SandboxManager, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	entry, ok := r.sandboxes[id]
	if !ok {
		return nil, ErrSandboxNotFound
	}
	delete(r.sandboxes, id)
	return entry.mgr, nil
}

// DeleteExpired removes sandboxes idle longer than maxIdle and returns them so
// the caller can call Destroy() OUTSIDE the lock (slow Docker/K8s calls will
// not block other HTTP requests).
func (r *SandboxRepository) DeleteExpired(maxIdle time.Duration) []*sandbox.SandboxManager {
	cutoff := time.Now().Add(-maxIdle)
	var expired []*sandbox.SandboxManager

	r.mu.Lock()
	defer r.mu.Unlock()
	for id, entry := range r.sandboxes {
		if entry.lastUsed.Before(cutoff) {
			expired = append(expired, entry.mgr)
			delete(r.sandboxes, id)
		}
	}
	return expired
}
