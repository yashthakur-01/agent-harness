package sandbox

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

type DockerSandbox struct {
	cfg         Config
	containerID string
}

func NewDockerSandbox(cfg Config) *DockerSandbox {
	return &DockerSandbox{cfg: cfg}
}

func (d *DockerSandbox) Create(ctx context.Context) error {
	args := []string{"run", "-d"}

	if d.cfg.MemoryMB > 0 {
		args = append(args, "--memory", fmt.Sprintf("%dm", d.cfg.MemoryMB))
	}

	args = append(args, d.cfg.Image, "sleep", "infinity")

	cmd := exec.CommandContext(ctx, "docker", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker run failed: %w (stderr: %s)", err, stderr.String())
	}

	d.containerID = strings.TrimSpace(stdout.String())
	return nil
}

func (d *DockerSandbox) Exec(ctx context.Context, command []string) (ExecResult, error) {
	if d.containerID == "" {
		return ExecResult{}, errors.New("sandbox not created yet/containerID not present")
	}

	args := append([]string{"exec", d.containerID}, command...)
	cmd := exec.CommandContext(ctx, "docker", args...)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	result := ExecResult{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}

	if err != nil {

		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			result.ExitCode = exitErr.ExitCode()
			return result, nil
		}
		return result, fmt.Errorf("docker exec failed: %w", err)
	}

	return result, nil

}

func (d *DockerSandbox) Destroy(ctx context.Context) error {
	if d.containerID == "" {
		return nil
	}

	cmd := exec.CommandContext(ctx, "docker", "rm", "-f", d.containerID)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("docker rm failed: %w (%s)", err, string(out))
	}

	d.containerID = ""
	return nil
}
