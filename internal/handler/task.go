package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/yashthakur-01/agent-harness/internal/model"
	"github.com/yashthakur-01/agent-harness/internal/repository"
	"github.com/yashthakur-01/agent-harness/internal/service"
)

// TaskHandler exposes thin HTTP controllers for the user-facing /api/v1/tasks API.
type TaskHandler struct {
	svc *service.TaskService
}

func NewTaskHandler(svc *service.TaskService) *TaskHandler {
	return &TaskHandler{svc: svc}
}

func handleTaskError(c echo.Context, err error) error {
	switch {
	case errors.Is(err, repository.ErrTaskNotFound):
		return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, service.ErrInvalidTaskState):
		return c.JSON(http.StatusConflict, map[string]string{"error": err.Error()})
	default:
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
}

// Create handles POST /api/v1/tasks — starts a task asynchronously and returns 202 Accepted.
func (h *TaskHandler) Create(c echo.Context) error {
	req, err := bindAndValidate[struct {
		Repository  string `json:"repository" validate:"required,url"`
		Branch      string `json:"branch"`
		Instruction string `json:"instruction" validate:"required"`
		Provider    string `json:"provider" validate:"omitempty,oneof=docker k8s"`
	}](c)
	if err != nil {
		return err
	}

	task := h.svc.CreateTask(model.CreateTaskInput{
		Repository:  req.Repository,
		Branch:      req.Branch,
		Instruction: req.Instruction,
		Provider:    req.Provider,
	})
	return c.JSON(http.StatusAccepted, map[string]string{
		"task_id": task.ID,
		"status":  string(task.Status),
	})
}

// Get handles GET /api/v1/tasks/:id — returns full task state including diff and test results.
func (h *TaskHandler) Get(c echo.Context) error {
	task, err := h.svc.GetTask(c.Param("id"))
	if err != nil {
		return handleTaskError(c, err)
	}
	return c.JSON(http.StatusOK, task)
}

// PublishEvent handles POST /api/v1/tasks/:id/events — callback endpoint called by Python nodes.
func (h *TaskHandler) PublishEvent(c echo.Context) error {
	req, err := bindAndValidate[struct {
		Stage   string `json:"stage" validate:"required"`
		Message string `json:"message" validate:"required"`
	}](c)
	if err != nil {
		return err
	}

	if err := h.svc.Publish(c.Param("id"), model.TaskEvent{
		Stage:   req.Stage,
		Message: req.Message,
	}); err != nil {
		return handleTaskError(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}

// StreamEvents handles GET /api/v1/tasks/:id/events — streams task progress via SSE.
func (h *TaskHandler) StreamEvents(c echo.Context) error {
	taskID := c.Param("id")
	history, ch, err := h.svc.Subscribe(taskID)
	if err != nil {
		return handleTaskError(c, err)
	}
	defer h.svc.Unsubscribe(taskID, ch)

	res := c.Response()
	res.Header().Set("Content-Type", "text/event-stream")
	res.Header().Set("Cache-Control", "no-cache")
	res.Header().Set("Connection", "keep-alive")

	writeEvent := func(evt model.TaskEvent) {
		b, _ := json.Marshal(evt)
		fmt.Fprintf(res, "data: %s\n\n", b)
		res.Flush()
	}

	// 1. Replay past events so refreshing the page never loses logs.
	for _, evt := range history {
		writeEvent(evt)
	}

	// 2. Stream live events until the client disconnects or close(ch) is called.
	for {
		select {
		case <-c.Request().Context().Done():
			return nil
		case evt, ok := <-ch:
			if !ok {
				return nil
			}
			writeEvent(evt)
		}
	}
}

// Feedback handles POST /api/v1/tasks/:id/feedback — re-runs agent in the same sandbox.
func (h *TaskHandler) Feedback(c echo.Context) error {
	req, err := bindAndValidate[struct {
		Feedback string `json:"feedback" validate:"required"`
	}](c)
	if err != nil {
		return err
	}

	if err := h.svc.SubmitFeedback(c.Param("id"), req.Feedback); err != nil {
		return handleTaskError(c, err)
	}
	return c.JSON(http.StatusAccepted, map[string]string{"status": "running"})
}

// Cancel handles POST /api/v1/tasks/:id/cancel — cancels a running task's context tree.
func (h *TaskHandler) Cancel(c echo.Context) error {
	if err := h.svc.CancelTask(c.Param("id")); err != nil {
		return handleTaskError(c, err)
	}
	return c.JSON(http.StatusAccepted, map[string]string{"status": "cancelling"})
}

// Approve handles POST /api/v1/tasks/:id/approve — approves changes and destroys sandbox.
func (h *TaskHandler) Approve(c echo.Context) error {
	task, err := h.svc.ApproveTask(c.Request().Context(), c.Param("id"))
	if err != nil {
		return handleTaskError(c, err)
	}
	return c.JSON(http.StatusOK, task)
}

// Reject handles POST /api/v1/tasks/:id/reject — discards changes and destroys sandbox.
func (h *TaskHandler) Reject(c echo.Context) error {
	task, err := h.svc.RejectTask(c.Request().Context(), c.Param("id"))
	if err != nil {
		return handleTaskError(c, err)
	}
	return c.JSON(http.StatusOK, task)
}
