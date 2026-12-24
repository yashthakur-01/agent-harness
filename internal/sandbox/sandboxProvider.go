package sandbox

import (
	"context"
	"encoding/base64"
	"fmt"
	"path"
	"strings"
)

// SandboxManager wraps a Sandbox provider (Docker or K8s) with high-level
// workspace operations used by the AI coding agent.
type SandboxManager struct {
	provider Sandbox // Interface value (never *Sandbox)
	workDir  string  // Root directory inside the container where repos are cloned
}

// NewSandboxManager creates a manager targeting /workspace inside provider.
func NewSandboxManager(provider Sandbox) *SandboxManager {
	return &SandboxManager{
		provider: provider,
		workDir:  "/workspace",
	}
}

// runChecked is a small helper for commands where any non-zero exit code is an error.
func (s *SandboxManager) runChecked(ctx context.Context, cmd []string) (ExecResult, error) {
	res, err := s.provider.Exec(ctx, cmd)
	if err != nil {
		return res, err
	}
	if res.ExitCode != 0 {
		return res, fmt.Errorf("command %v failed (exit %d): %s", cmd, res.ExitCode, res.Stderr)
	}
	return res, nil
}

// CloneRepository performs a shallow clone (--depth 1) of repoURL into workDir.
func (s *SandboxManager) CloneRepository(ctx context.Context, repoURL, branch string) error {
	args := []string{"git", "clone", "--depth", "1"}

	if branch != "" {
		args = append(args, "--branch", branch)
	}

	args = append(args, repoURL, s.workDir)

	_, err := s.runChecked(ctx, args)

	return err
}

// ListFiles returns files and folders under dir (up to depth 2), excluding .git.
func (s *SandboxManager) ListFiles(ctx context.Context, dir string) ([]string, error) {
	target := s.workDir
	if dir != "" && dir != "." {
		target = path.Join(s.workDir, dir)
	}

	args := []string{"find", target, "-maxdepth", "2", "-not", "-path", "*/.git*"}
	res, err := s.runChecked(ctx, args)

	if err != nil {
		return nil, err
	}

	var files []string
	for _, line := range strings.Split(strings.TrimSpace(res.Stdout), "\n") {
		if line != "" {
			files = append(files, line)
		}
	}

	return files, nil
}

// ReadFile returns the contents of filePath relative to workDir.
func (s *SandboxManager) ReadFile(ctx context.Context, filePath string) (string, error) {
	fullPath := path.Join(s.workDir, filePath)

	args := []string{"cat", fullPath}
	res, err := s.runChecked(ctx, args)
	if err != nil {
		return "", err
	}
	return res.Stdout, nil
}

// SearchCode searches workDir using ripgrep (`rg`), returning up to 50 matches per file.
func (s *SandboxManager) SearchCode(ctx context.Context, query string) (string, error) {
	args := []string{"rg", "--line-number", "--no-heading", "--max-count", "50", query, s.workDir}
	// Call Exec directly (not runChecked) because rg exits 1 when 0 matches are found.
	res, err := s.provider.Exec(ctx, args)

	if err != nil {
		return "", err
	}

	if res.ExitCode == 1 {
		return "", nil
	}

	if res.ExitCode > 1 {
		return "", fmt.Errorf("rg failed (exit %d): %s", res.ExitCode, res.Stderr)
	}

	return res.Stdout, nil
}

// ApplyPatch applies a unified diff patch using base64 encoding so quotes,
// newlines, and `$` characters in code patches cannot break the shell command.
func (s *SandboxManager) ApplyPatch(ctx context.Context, patch string) error {
	encoded := base64.StdEncoding.EncodeToString([]byte(patch))
	shellCmd := fmt.Sprintf("echo %s | base64 -d | git -C %s apply --whitespace=nowarn -", encoded, s.workDir)

	_, err := s.runChecked(ctx, []string{"sh", "-c", shellCmd})

	return err
}

// RunTests executes testCmd inside workDir and always returns ExecResult (even on
// non-zero exit code) so the AI agent can read stderr/stdout and fix failures.
func (s *SandboxManager) RunTests(ctx context.Context, testCmd string) (ExecResult, error) {

	shellCmd := fmt.Sprintf("cd %s && %s", s.workDir, testCmd)
	return s.provider.Exec(ctx, []string{"sh", "-c", shellCmd})

}

// GetFileTree returns a visual directory tree of workDir (ignoring .git and common build dirs).
func (s *SandboxManager) GetFileTree(ctx context.Context) (string, error) {
	args := []string{
		"tree", "-a", "-I", ".git|node_modules|__pycache__|.venv", "-L", "4", s.workDir,
	}
	res, err := s.runChecked(ctx, args)
	if err != nil {
		return "", err
	}

	return res.Stdout, nil
}

// GetGitDiff returns the unified diff against HEAD, including newly created files.
func (s *SandboxManager) GetGitDiff(ctx context.Context) (string, error) {
	// `git add -N .` marks untracked files as intent-to-add so `git diff` includes them.
	if _, err := s.runChecked(ctx, []string{"git", "-C", s.workDir, "add", "-N", "."}); err != nil {
		return "", err
	}
	res, err := s.runChecked(ctx, []string{"git", "-C", s.workDir, "diff"})
	if err != nil {
		return "", err
	}
	return res.Stdout, nil
}

// Destroy tears down the underlying Docker container or Kubernetes Pod.
func (s *SandboxManager) Destroy(ctx context.Context) error {
	return s.provider.Destroy(ctx)
}
