package sandbox

import "context"

// Config holds the runtime settings needed to boot an isolated sandbox.
type Config struct {
	Image    string  // Container image to run (e.g. "agent-sandbox:v1")
	MemoryMB int64   // Memory limit in megabytes (e.g. 512)
	CPUCores float64 // CPU limit in cores (e.g. 1.0 = one full core)
}

// ExecResult captures the output of a single command run inside a sandbox.
// JSON tags must have no space after `:` so encoding/json uses snake_case keys.
type ExecResult struct {
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	ExitCode int    `json:"exit_code"` // 0 = success; non-zero = command/test failure
}

// Sandbox is the shared contract implemented by both DockerSandbox and K8sSandbox.
// Higher layers (SandboxManager, service, handlers) depend only on this interface,
// so switching between Docker and Kubernetes requires no changes outside creation.
type Sandbox interface {
	Create(ctx context.Context) error
	Exec(ctx context.Context, cmd []string) (ExecResult, error)
	Destroy(ctx context.Context) error
}
