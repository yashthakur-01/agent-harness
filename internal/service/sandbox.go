package service

import (
	"context"
	"fmt"
	"time"

	"github.com/rs/zerolog"
	"github.com/yashthakur-01/agent-harness/internal/config"
	"github.com/yashthakur-01/agent-harness/internal/repository"
	"github.com/yashthakur-01/agent-harness/internal/sandbox"
)

// CreateSandboxInput holds options for creating a new sandbox.
type CreateSandboxInput struct {
	RepoURL  string
	Branch   string
	Provider string
	Image    string
	MemoryMB int64
}

// SandboxService holds the business logic for sandbox lifecycle and workspace operations.
type SandboxService struct {
	repo *repository.SandboxRepository
	cfg  *config.Config
}

func NewSandboxService(repo *repository.SandboxRepository, cfg *config.Config) *SandboxService {
	return &SandboxService{
		repo: repo,
		cfg:  cfg,
	}
}

// CreateSandbox applies defaults, boots a Docker or Kubernetes sandbox, clones
// RepoURL if provided (rolling back on failure), saves it, and returns its ID.
func (s *SandboxService) CreateSandbox(ctx context.Context, input CreateSandboxInput) (string, error) {
	image := input.Image
	if image == "" {
		image = s.cfg.SandboxImage
	}

	memoryMB := input.MemoryMB
	if memoryMB <= 0 {
		memoryMB = s.cfg.SandboxMemoryMB
	}

	sbCfg := sandbox.Config{
		Image:    image,
		MemoryMB: memoryMB,
		CPUCores: 1.0, // Default CPU cap (1 core) per sandbox
	}

	var sb sandbox.Sandbox
	if input.Provider == "k8s" {
		k8s, err := sandbox.NewK8sSandbox(sbCfg)
		if err != nil {
			return "", fmt.Errorf("init k8s sandbox: %w", err)
		}
		sb = k8s
	} else {
		sb = sandbox.NewDockerSandbox(sbCfg)
	}

	if err := sb.Create(ctx); err != nil {
		return "", fmt.Errorf("create sandbox: %w", err)
	}

	mgr := sandbox.NewSandboxManager(sb)
	if input.RepoURL != "" {
		if err := mgr.CloneRepository(ctx, input.RepoURL, input.Branch); err != nil {
			// Roll back: destroy the container/Pod so failed clones don't leak resources.
			// Use context.Background() in case the caller's ctx was already cancelled.
			_ = mgr.Destroy(context.Background())
			return "", fmt.Errorf("clone repository: %w", err)
		}
	}

	id := fmt.Sprintf("sb-%d", time.Now().UnixNano())
	s.repo.Save(id, mgr)
	return id, nil
}

// StartReaper launches a background goroutine that periodically destroys
// sandboxes idle longer than maxIdle. It exits cleanly when ctx is cancelled.
func (s *SandboxService) StartReaper(ctx context.Context, interval, maxIdle time.Duration, log zerolog.Logger) {
	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop() // Prevent ticker resource leak on shutdown.
		for {
			select {
			case <-ctx.Done():
				return // Server is shutting down; stop reaping.
			case <-ticker.C:
				// DeleteExpired removes entries under the lock and returns them so
				// slow Docker/K8s Destroy calls run OUTSIDE the repository mutex.
				for _, mgr := range s.repo.DeleteExpired(maxIdle) {
					if err := mgr.Destroy(context.Background()); err != nil {
						log.Error().Err(err).Msg("reaper failed to destroy expired sandbox")
					} else {
						log.Info().Msg("reaped expired sandbox")
					}
				}
			}
		}
	}()
}

// DestroySandbox removes the sandbox from the repository and tears down its container/Pod.
func (s *SandboxService) DestroySandbox(ctx context.Context, id string) error {
	mgr, err := s.repo.Delete(id)
	if err != nil {
		return err
	}
	return mgr.Destroy(ctx)
}

func (s *SandboxService) GetFileTree(ctx context.Context, id string) (string, error) {
	mgr, err := s.repo.Get(id)
	if err != nil {
		return "", err
	}
	return mgr.GetFileTree(ctx)
}

func (s *SandboxService) ListFiles(ctx context.Context, id, dir string) ([]string, error) {
	mgr, err := s.repo.Get(id)
	if err != nil {
		return nil, err
	}
	return mgr.ListFiles(ctx, dir)
}

func (s *SandboxService) ReadFile(ctx context.Context, id, filePath string) (string, error) {
	mgr, err := s.repo.Get(id)
	if err != nil {
		return "", err
	}
	return mgr.ReadFile(ctx, filePath)
}

func (s *SandboxService) SearchCode(ctx context.Context, id, query string) (string, error) {
	mgr, err := s.repo.Get(id)
	if err != nil {
		return "", err
	}
	return mgr.SearchCode(ctx, query)
}

func (s *SandboxService) ApplyPatch(ctx context.Context, id, patch string) error {
	mgr, err := s.repo.Get(id)
	if err != nil {
		return err
	}
	return mgr.ApplyPatch(ctx, patch)
}

func (s *SandboxService) RunTests(ctx context.Context, id, command string) (sandbox.ExecResult, error) {
	mgr, err := s.repo.Get(id)
	if err != nil {
		return sandbox.ExecResult{}, err
	}
	return mgr.RunTests(ctx, command)
}

func (s *SandboxService) GetGitDiff(ctx context.Context, id string) (string, error) {
	mgr, err := s.repo.Get(id)
	if err != nil {
		return "", err
	}
	return mgr.GetGitDiff(ctx)
}
