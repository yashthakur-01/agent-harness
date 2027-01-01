package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/rs/zerolog"
	"github.com/yashthakur-01/agent-harness/internal/model"
	"github.com/yashthakur-01/agent-harness/internal/repository"
)

// ErrInvalidTaskState is returned when an action (approve, feedback, cancel) is
// not valid for the task's current status.
var ErrInvalidTaskState = errors.New("invalid task state")

// AgentRunner abstracts the Python LangGraph service so tests or local dev can
// swap implementations without modifying TaskService.
type AgentRunner interface {
	Run(ctx context.Context, req model.AgentRunRequest) (*model.AgentRunResult, error)
}

// HTTPAgentRunner invokes the Python LangGraph service over HTTP.
type HTTPAgentRunner struct {
	baseURL string
	client  *http.Client
}

func NewHTTPAgentRunner(baseURL string) *HTTPAgentRunner {
	return &HTTPAgentRunner{
		baseURL: baseURL,
		client:  &http.Client{Timeout: 10 * time.Minute},
	}
}

func (a *HTTPAgentRunner) Run(ctx context.Context, req model.AgentRunRequest) (*model.AgentRunResult, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	// NewRequestWithContext ensures cancelling the task's ctx aborts the HTTP call to Python.
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, a.baseURL+"/run", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := a.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("agent request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("agent returned status %d", resp.StatusCode)
	}

	var result model.AgentRunResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode agent result: %w", err)
	}
	return &result, nil
}

// TaskService orchestrates async coding tasks, cancellation, follow-up feedback,
// and live SSE event broadcasting to frontend subscribers.
type TaskService struct {
	repo       *repository.TaskRepository
	sandboxSvc *SandboxService
	agent      AgentRunner
	publicURL  string // Base URL Python calls back for /api/v1/tasks/:id/events
	log        zerolog.Logger

	subsMu sync.Mutex
	subs   map[string][]chan model.TaskEvent // taskID -> active SSE subscriber channels

	cancelsMu sync.Mutex
	cancels   map[string]context.CancelFunc // taskID -> cancel function for running task
}

func NewTaskService(
	repo *repository.TaskRepository,
	sandboxSvc *SandboxService,
	agent AgentRunner,
	publicURL string,
	log zerolog.Logger,
) *TaskService {
	return &TaskService{
		repo:       repo,
		sandboxSvc: sandboxSvc,
		agent:      agent,
		publicURL:  publicURL,
		log:        log,
		subs:       make(map[string][]chan model.TaskEvent),
		cancels:    make(map[string]context.CancelFunc),
	}
}

// CreateTask persists a new task, starts runTask in a background goroutine,
// and returns immediately so the handler can respond with 202 Accepted.
func (s *TaskService) CreateTask(input model.CreateTaskInput) *model.Task {
	now := time.Now()
	task := &model.Task{
		ID:          fmt.Sprintf("task-%d", now.UnixNano()),
		Repository:  input.Repository,
		Branch:      input.Branch,
		Instruction: input.Instruction,
		Status:      model.TaskStatusPending,
		Events:      []model.TaskEvent{},
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.repo.Save(task)

	// Background goroutine creates a fresh context.Background() because the HTTP
	// request's ctx cancels as soon as 202 Accepted is sent.
	go s.runTask(task.ID, input)
	return task
}

func (s *TaskService) GetTask(id string) (*model.Task, error) {
	return s.repo.Get(id)
}

// SubmitFeedback re-runs the Python agent inside the EXISTING sandbox with the
// user's review feedback (skips CreateSandbox so prior edits are preserved).
func (s *TaskService) SubmitFeedback(taskID, feedback string) error {
	task, err := s.repo.Get(taskID)
	if err != nil {
		return err
	}
	if task.Status != model.TaskStatusAwaitingApproval {
		return fmt.Errorf("%w: task is %q, expected %q", ErrInvalidTaskState, task.Status, model.TaskStatusAwaitingApproval)
	}
	if task.SandboxID == "" {
		return fmt.Errorf("%w: sandbox no longer available", ErrInvalidTaskState)
	}

	_ = s.repo.Update(taskID, func(t *model.Task) {
		t.Status = model.TaskStatusRunning
		t.Error = ""
	})
	_ = s.Publish(taskID, model.TaskEvent{Stage: "feedback", Message: "Applying review feedback in existing sandbox..."})

	req := model.AgentRunRequest{
		TaskID:      taskID,
		SandboxID:   task.SandboxID,
		Repository:  task.Repository,
		Branch:      task.Branch,
		Instruction: task.Instruction,
		CurrentDiff: task.Diff,
		Feedback:    feedback,
		CallbackURL: fmt.Sprintf("%s/api/v1/tasks/%s/events", s.publicURL, taskID),
	}
	go s.runAgent(taskID, task.SandboxID, req)
	return nil
}

// CancelTask triggers cancellation of a running task's context tree.
func (s *TaskService) CancelTask(taskID string) error {
	s.cancelsMu.Lock()
	cancel, ok := s.cancels[taskID]
	s.cancelsMu.Unlock()
	if !ok {
		return fmt.Errorf("%w: task %q is not running", ErrInvalidTaskState, taskID)
	}
	cancel() // Closes ctx.Done() and cancels all child contexts for this task.
	return nil
}

// ApproveTask marks the task approved (GitHub PR creation plugs in next) and destroys the sandbox.
func (s *TaskService) ApproveTask(ctx context.Context, id string) (*model.Task, error) {
	task, err := s.repo.Get(id)
	if err != nil {
		return nil, err
	}
	if task.Status != model.TaskStatusAwaitingApproval {
		return nil, fmt.Errorf("%w: task is %q, expected %q", ErrInvalidTaskState, task.Status, model.TaskStatusAwaitingApproval)
	}
	if task.SandboxID != "" {
		_ = s.sandboxSvc.DestroySandbox(ctx, task.SandboxID)
	}
	_ = s.repo.Update(id, func(t *model.Task) {
		t.Status = model.TaskStatusApproved
		t.SandboxID = ""
	})
	return s.repo.Get(id)
}

// RejectTask discards all changes and destroys the sandbox immediately.
func (s *TaskService) RejectTask(ctx context.Context, id string) (*model.Task, error) {
	task, err := s.repo.Get(id)
	if err != nil {
		return nil, err
	}
	if task.Status != model.TaskStatusAwaitingApproval {
		return nil, fmt.Errorf("%w: task is %q, expected %q", ErrInvalidTaskState, task.Status, model.TaskStatusAwaitingApproval)
	}
	if task.SandboxID != "" {
		_ = s.sandboxSvc.DestroySandbox(ctx, task.SandboxID)
	}
	_ = s.repo.Update(id, func(t *model.Task) {
		t.Status = model.TaskStatusRejected
		t.SandboxID = ""
	})
	return s.repo.Get(id)
}

// runTask creates a brand-new sandbox, clones the repo, and then delegates to runAgent.
func (s *TaskService) runTask(taskID string, input model.CreateTaskInput) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	s.registerCancel(taskID, cancel)
	defer s.clearCancel(taskID)

	_ = s.repo.Update(taskID, func(t *model.Task) { t.Status = model.TaskStatusRunning })
	_ = s.Publish(taskID, model.TaskEvent{Stage: "sandbox", Message: "Creating sandbox and cloning repository..."})

	sbID, err := s.sandboxSvc.CreateSandbox(ctx, CreateSandboxInput{
		RepoURL:  input.Repository,
		Branch:   input.Branch,
		Provider: input.Provider,
	})
	if err != nil {
		s.handleRunError(taskID, "", err)
		return
	}
	_ = s.repo.Update(taskID, func(t *model.Task) { t.SandboxID = sbID })

	req := model.AgentRunRequest{
		TaskID:      taskID,
		SandboxID:   sbID,
		Repository:  input.Repository,
		Branch:      input.Branch,
		Instruction: input.Instruction,
		CallbackURL: fmt.Sprintf("%s/api/v1/tasks/%s/events", s.publicURL, taskID),
	}
	s.runAgentWithContext(ctx, taskID, sbID, req)
}

// runAgent wraps runAgentWithContext with its own cancellable context (used by SubmitFeedback).
func (s *TaskService) runAgent(taskID, sbID string, req model.AgentRunRequest) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	s.registerCancel(taskID, cancel)
	defer s.clearCancel(taskID)

	s.runAgentWithContext(ctx, taskID, sbID, req)
}

func (s *TaskService) runAgentWithContext(ctx context.Context, taskID, sbID string, req model.AgentRunRequest) {
	_ = s.Publish(taskID, model.TaskEvent{Stage: "agent", Message: "Starting AI agent..."})

	res, err := s.agent.Run(ctx, req)
	if err != nil {
		s.handleRunError(taskID, sbID, err)
		return
	}

	// Keep the sandbox alive during awaiting_approval so the user can approve
	// (push + PR) or send follow-up feedback in the same workspace.
	_ = s.repo.Update(taskID, func(t *model.Task) {
		t.Status = model.TaskStatusAwaitingApproval
		t.Plan = res.Plan
		t.Diff = res.Diff
		t.TestResult = res.TestResult
	})
	_ = s.Publish(taskID, model.TaskEvent{Stage: "done", Message: "Changes ready for review (awaiting approval)."})
	s.closeSubscribers(taskID)
}

func (s *TaskService) handleRunError(taskID, sbID string, err error) {
	// Clean up the sandbox using a fresh context.Background() because the task's
	// own `ctx` may already be cancelled.
	if sbID != "" {
		_ = s.sandboxSvc.DestroySandbox(context.Background(), sbID)
	}

	if errors.Is(err, context.Canceled) {
		s.log.Info().Str("task_id", taskID).Msg("task cancelled by user")
		_ = s.repo.Update(taskID, func(t *model.Task) {
			t.Status = model.TaskStatusCancelled
			t.SandboxID = ""
		})
		_ = s.Publish(taskID, model.TaskEvent{Stage: "cancelled", Message: "Task cancelled by user."})
	} else {
		s.log.Error().Err(err).Str("task_id", taskID).Msg("task failed")
		_ = s.repo.Update(taskID, func(t *model.Task) {
			t.Status = model.TaskStatusFailed
			t.Error = err.Error()
			t.SandboxID = ""
		})
		_ = s.Publish(taskID, model.TaskEvent{Stage: "error", Message: err.Error()})
	}

	s.closeSubscribers(taskID)
}

func (s *TaskService) registerCancel(taskID string, cancel context.CancelFunc) {
	s.cancelsMu.Lock()
	defer s.cancelsMu.Unlock()
	s.cancels[taskID] = cancel
}

func (s *TaskService) clearCancel(taskID string) {
	s.cancelsMu.Lock()
	cancel, ok := s.cancels[taskID]
	delete(s.cancels, taskID)
	s.cancelsMu.Unlock()
	if ok {
		cancel() // Free timer resources if the run finished before timeout.
	}
}

// --- SSE Event Hub ---

// Publish saves evt to history and broadcasts it non-blockingly to open SSE clients.
func (s *TaskService) Publish(taskID string, evt model.TaskEvent) error {
	if evt.Timestamp.IsZero() {
		evt.Timestamp = time.Now()
	}
	if err := s.repo.AppendEvent(taskID, evt); err != nil {
		return err
	}

	s.subsMu.Lock()
	defer s.subsMu.Unlock()
	for _, ch := range s.subs[taskID] {
		select {
		case ch <- evt:
		default: // Skip slow client instead of blocking the agent or other tabs.
		}
	}
	return nil
}

// Subscribe snapshots past events and registers a live buffered channel atomically
// (under one lock) so no event can be missed between replay and live streaming.
func (s *TaskService) Subscribe(taskID string) ([]model.TaskEvent, chan model.TaskEvent, error) {
	s.subsMu.Lock()
	defer s.subsMu.Unlock()

	task, err := s.repo.Get(taskID)
	if err != nil {
		return nil, nil, err
	}

	ch := make(chan model.TaskEvent, 32)
	s.subs[taskID] = append(s.subs[taskID], ch)
	return task.Events, ch, nil
}

// Unsubscribe removes target from the task's subscriber list when a client disconnects.
func (s *TaskService) Unsubscribe(taskID string, target chan model.TaskEvent) {
	s.subsMu.Lock()
	defer s.subsMu.Unlock()

	list := s.subs[taskID]
	for i, ch := range list {
		if ch == target {
			s.subs[taskID] = append(list[:i], list[i+1:]...)
			return
		}
	}
}

// closeSubscribers closes all open SSE channels for taskID when a run reaches a terminal state.
func (s *TaskService) closeSubscribers(taskID string) {
	s.subsMu.Lock()
	defer s.subsMu.Unlock()
	for _, ch := range s.subs[taskID] {
		close(ch)
	}
	delete(s.subs, taskID)
}
