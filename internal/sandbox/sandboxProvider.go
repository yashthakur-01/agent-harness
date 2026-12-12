package sandbox

import (
	"context"
	"encoding/base64"
	"fmt"
	"path"
	"strings"
)

type SandboxManager struct {
	provider Sandbox 
	workDir  string
}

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

func (s *SandboxManager) CloneRepository(ctx context.Context, repoURL, branch string) error {
	args := []string{"git", "clone", "--depth", "1"}

	if branch != "" {
		args = append(args, "--branch", branch)
	}

	args = append(args, repoURL, s.workDir)

	_, err := s.runChecked(ctx, args)

	return err
}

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

func (s *SandboxManager) ReadFile(ctx context.Context, filePath string) (string, error) {
	fullPath := path.Join(s.workDir, filePath)

	args := []string{"cat", fullPath}
	res, err := s.runChecked(ctx, args)
	if err != nil {
		return "", err
	}
	return res.Stdout, nil
}

func (s *SandboxManager) SearchCode(ctx context.Context, query string) (string, error) {
	args := []string{"rg", "--line-number", "--no-heading", "--max-count", "50", query, s.workDir}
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

func (s *SandboxManager) ApplyPatch(ctx context.Context, patch string) error {
	encoded := base64.StdEncoding.EncodeToString([]byte(patch))
	shellCmd := fmt.Sprintf("echo %s | base64 -d | git -C %s apply --whitespace=nowarn -", encoded, s.workDir)

	_, err := s.runChecked(ctx, []string{"sh", "-c", shellCmd})

	return err
}

func (s *SandboxManager) RunTests(ctx context.Context, testCmd string) (ExecResult, error) {

	shellCmd := fmt.Sprintf("cd %s && %s", s.workDir, testCmd)
	return s.provider.Exec(ctx, []string{"sh", "-c", shellCmd})

}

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

func (s *SandboxManager) GetGitDiff(ctx context.Context) (string, error) {
	if _, err := s.runChecked(ctx, []string{"git", "-C", s.workDir, "add", "-N", "."}); err != nil {
		return "", err
	}
	res, err := s.runChecked(ctx, []string{"git", "-C", s.workDir, "diff"})
	if err != nil {
		return "", err
	}
	return res.Stdout, nil
}

func (s *SandboxManager) Destroy(ctx context.Context) (error) {
	return s.provider.Destroy(ctx)
}
