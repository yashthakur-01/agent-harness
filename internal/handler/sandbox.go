package handler

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/yashthakur-01/agent-harness/internal/repository"
	"github.com/yashthakur-01/agent-harness/internal/service"
)

// SandboxHandler exposes thin HTTP controllers over SandboxService.
type SandboxHandler struct {
	svc *service.SandboxService
}

func NewSandboxHandler(svc *service.SandboxService) *SandboxHandler {
	return &SandboxHandler{svc: svc}
}

// bindAndValidate parses the JSON request body into T (`c.Bind`) and checks
// `validate:"..."` struct tags (`c.Validate`) using the validator attached in router.go.
func bindAndValidate[T any](c echo.Context) (T, error) {
	var req T
	if err := c.Bind(&req); err != nil {
		return req, echo.NewHTTPError(http.StatusBadRequest, "invalid request body: "+err.Error())
	}
	if err := c.Validate(&req); err != nil {
		return req, err
	}
	return req, nil
}

// handleServiceError maps domain errors (like ErrSandboxNotFound) to HTTP status codes.
func handleServiceError(c echo.Context, err error) error {
	if errors.Is(err, repository.ErrSandboxNotFound) {
		return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
}

// Create handles POST /api/v1/sandboxes — provisions a sandbox and optionally clones a repo.
func (h *SandboxHandler) Create(c echo.Context) error {
	req, err := bindAndValidate[struct {
		RepoURL  string `json:"repo_url" validate:"omitempty,url"`
		Branch   string `json:"branch"`
		Provider string `json:"provider" validate:"omitempty,oneof=docker k8s"`
		Image    string `json:"image"`
		MemoryMB int64  `json:"memory_mb" validate:"omitempty,min=64"`
	}](c)
	if err != nil {
		return err
	}

	id, err := h.svc.CreateSandbox(c.Request().Context(), service.CreateSandboxInput{
		RepoURL:  req.RepoURL,
		Branch:   req.Branch,
		Provider: req.Provider,
		Image:    req.Image,
		MemoryMB: req.MemoryMB,
	})
	if err != nil {
		return handleServiceError(c, err)
	}
	return c.JSON(http.StatusCreated, map[string]string{"sandbox_id": id})
}

func (h *SandboxHandler) Tree(c echo.Context) error {
	tree, err := h.svc.GetFileTree(c.Request().Context(), c.Param("id"))
	if err != nil {
		return handleServiceError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"tree": tree})
}

func (h *SandboxHandler) List(c echo.Context) error {
	req, err := bindAndValidate[struct {
		Dir string `json:"dir"`
	}](c)
	if err != nil {
		return err
	}

	files, err := h.svc.ListFiles(c.Request().Context(), c.Param("id"), req.Dir)
	if err != nil {
		return handleServiceError(c, err)
	}
	return c.JSON(http.StatusOK, map[string][]string{"files": files})
}

func (h *SandboxHandler) Read(c echo.Context) error {
	req, err := bindAndValidate[struct {
		Path string `json:"path" validate:"required"`
	}](c)
	if err != nil {
		return err
	}

	content, err := h.svc.ReadFile(c.Request().Context(), c.Param("id"), req.Path)
	if err != nil {
		return handleServiceError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"content": content})
}

func (h *SandboxHandler) Search(c echo.Context) error {
	req, err := bindAndValidate[struct {
		Query string `json:"query" validate:"required"`
	}](c)
	if err != nil {
		return err
	}

	matches, err := h.svc.SearchCode(c.Request().Context(), c.Param("id"), req.Query)
	if err != nil {
		return handleServiceError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"matches": matches})
}

func (h *SandboxHandler) Patch(c echo.Context) error {
	req, err := bindAndValidate[struct {
		Patch string `json:"patch" validate:"required"`
	}](c)
	if err != nil {
		return err
	}

	if err := h.svc.ApplyPatch(c.Request().Context(), c.Param("id"), req.Patch); err != nil {
		return handleServiceError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "applied"})
}

func (h *SandboxHandler) Test(c echo.Context) error {
	req, err := bindAndValidate[struct {
		Command string `json:"command" validate:"required"`
	}](c)
	if err != nil {
		return err
	}

	res, err := h.svc.RunTests(c.Request().Context(), c.Param("id"), req.Command)
	if err != nil {
		return handleServiceError(c, err)
	}
	return c.JSON(http.StatusOK, res)
}

func (h *SandboxHandler) Diff(c echo.Context) error {
	diff, err := h.svc.GetGitDiff(c.Request().Context(), c.Param("id"))
	if err != nil {
		return handleServiceError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"diff": diff})
}

// Destroy handles DELETE /api/v1/sandboxes/:id — deletes the sandbox container/Pod.
func (h *SandboxHandler) Destroy(c echo.Context) error {
	if err := h.svc.DestroySandbox(c.Request().Context(), c.Param("id")); err != nil {
		return handleServiceError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "destroyed"})
}
