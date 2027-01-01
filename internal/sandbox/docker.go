package sandbox

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// DockerSandbox implements the Sandbox interface using the local Docker CLI.
type DockerSandbox struct {
	cfg         Config
	containerID string // Saved after Create() so Exec() and Destroy() target this container
}

// NewDockerSandbox returns a Docker-backed sandbox configured with cfg.
// Pointer receiver methods below mutate containerID across calls.
func NewDockerSandbox(cfg Config) *DockerSandbox {
	return &DockerSandbox{cfg: cfg}
}

// Create starts a detached container running `sleep infinity` so multiple
// commands can be executed sequentially via Exec() in the same filesystem.
func (d *DockerSandbox) Create(ctx context.Context) error {
	args := []string{"run", "-d"}

	if d.cfg.MemoryMB > 0 {
		args = append(args, "--memory", fmt.Sprintf("%dm", d.cfg.MemoryMB))
	}

	// Cap CPU usage so runaway code/tests cannot starve the host machine.
	if d.cfg.CPUCores > 0 {
		args = append(args, "--cpus", fmt.Sprintf("%.2f", d.cfg.CPUCores))
	}

	args = append(args, d.cfg.Image, "sleep", "infinity")

	// CommandContext ties the docker CLI process to ctx for timeout/cancellation.
	cmd := exec.CommandContext(ctx, "docker", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker run failed: %w (stderr: %s)", err, stderr.String())
	}

	// `docker run -d` prints the new container ID followed by a newline.
	d.containerID = strings.TrimSpace(stdout.String())
	return nil
}

// Exec runs command inside the running container via `docker exec`.
// Non-zero command exit codes (e.g. failing tests) are returned in result.ExitCode
// with err == nil so callers can distinguish test failures from Docker failures.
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
		// errors.As checks whether the inner command exited non-zero rather than
		// docker itself failing to run.
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			result.ExitCode = exitErr.ExitCode()
			return result, nil
		}
		return result, fmt.Errorf("docker exec failed: %w", err)
	}

	return result, nil

}

// Destroy force-removes the container. Safe to call more than once (idempotent).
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
