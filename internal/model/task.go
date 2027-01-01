package model

import (
	"time"

	"github.com/yashthakur-01/agent-harness/internal/sandbox"
)

// TaskStatus represents the lifecycle state of an autonomous coding task.
type TaskStatus string

const (
	TaskStatusPending          TaskStatus = "pending"
	TaskStatusRunning          TaskStatus = "running"
	TaskStatusAwaitingApproval TaskStatus = "awaiting_approval"
	TaskStatusApproved         TaskStatus = "approved"
	TaskStatusRejected         TaskStatus = "rejected"
	TaskStatusCancelled        TaskStatus = "cancelled"
	TaskStatusFailed           TaskStatus = "failed"
)

// TaskEvent is a single progress update saved to task history and streamed via SSE.
type TaskEvent struct {
	Stage     string    `json:"stage"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

// Task represents one autonomous coding request from submission to approval/rejection.
type Task struct {
	ID          string              `json:"id"`
	Repository  string              `json:"repository"`
	Branch      string              `json:"branch"`
	Instruction string              `json:"instruction"`
	Status      TaskStatus          `json:"status"`
	SandboxID   string              `json:"sandbox_id,omitempty"`
	Plan        string              `json:"plan,omitempty"`
	Diff        string              `json:"diff,omitempty"`
	TestResult  *sandbox.ExecResult `json:"test_result,omitempty"`
	Error       string              `json:"error,omitempty"`
	Events      []TaskEvent         `json:"events"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`
}

// CreateTaskInput holds validated fields for starting a new task.
type CreateTaskInput struct {
	Repository  string
	Branch      string
	Instruction string
	Provider    string // "docker" (default) or "k8s"
}

// AgentRunRequest is the payload Go sends to the Python LangGraph service.
// For follow-up revisions, CurrentDiff and Feedback are populated and SandboxID is reused.
type AgentRunRequest struct {
	TaskID      string `json:"task_id"`
	SandboxID   string `json:"sandbox_id"`
	Repository  string `json:"repository"`
	Branch      string `json:"branch"`
	Instruction string `json:"instruction"`
	CurrentDiff string `json:"current_diff,omitempty"`
	Feedback    string `json:"feedback,omitempty"`
	CallbackURL string `json:"callback_url"`
}

// AgentRunResult is returned by the Python LangGraph service when a run completes.
type AgentRunResult struct {
	Plan       string              `json:"plan"`
	Diff       string              `json:"diff"`
	TestResult *sandbox.ExecResult `json:"test_result,omitempty"`
}
