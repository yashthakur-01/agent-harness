package sandbox

import "context"

type Config struct {
	Image    string
	MemoryMB int64
}

type ExecResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

type Sandbox interface {
	Create(ctx context.Context) error
	Exec(ctx context.Context, cmd []string) (ExecResult, error)
	Destroy(ctx context.Context) error
}
