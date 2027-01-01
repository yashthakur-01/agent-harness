package repository

import (
	"errors"
	"sync"
	"time"

	"github.com/yashthakur-01/agent-harness/internal/model"
)

// ErrTaskNotFound is returned when a task ID does not exist in the store.
var ErrTaskNotFound = errors.New("task not found")

// TaskRepository stores coding tasks in a thread-safe in-memory map.
// Can be swapped for PostgreSQL later without changing service or handler code.
type TaskRepository struct {
	mu    sync.RWMutex
	tasks map[string]*model.Task
}

func NewTaskRepository() *TaskRepository {
	return &TaskRepository{
		tasks: make(map[string]*model.Task),
	}
}

func (r *TaskRepository) Save(task *model.Task) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tasks[task.ID] = task
}

// Get returns a snapshot copy of the task (including a copied Events slice)
// so HTTP handlers never race with background updates.
func (r *TaskRepository) Get(id string) (*model.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.tasks[id]
	if !ok {
		return nil, ErrTaskNotFound
	}
	cp := *t
	cp.Events = append([]model.TaskEvent(nil), t.Events...)
	return &cp, nil
}

// Update mutates a task safely under the exclusive write lock.
func (r *TaskRepository) Update(id string, fn func(*model.Task)) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tasks[id]
	if !ok {
		return ErrTaskNotFound
	}
	fn(t)
	t.UpdatedAt = time.Now()
	return nil
}

// AppendEvent appends evt to the task's event history under the write lock.
func (r *TaskRepository) AppendEvent(id string, evt model.TaskEvent) error {
	return r.Update(id, func(t *model.Task) {
		t.Events = append(t.Events, evt)
	})
}
