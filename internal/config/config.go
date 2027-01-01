package config

import (
	"fmt"
	"strings"

	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/v2"
)

// Config holds all typed runtime configuration for the backend server.
type Config struct {
	Port            string `koanf:"port"`
	AppEnv          string `koanf:"app_env"`
	SandboxImage    string `koanf:"sandbox_image"`
	SandboxMemoryMB int64  `koanf:"sandbox_memory_mb"`
	AgentURL        string `koanf:"agent_url"`  // Base URL of Python LangGraph service
	PublicURL       string `koanf:"public_url"` // Callback base URL Python posts events to
}

// Load reads environment variables into Config with sensible defaults.
func Load() (*Config, error) {
	k := koanf.New(".")

	// Start with sensible defaults so the server runs locally without a .env file.
	cfg := &Config{
		Port:            "8080",
		AppEnv:          "development",
		SandboxImage:    "agent-sandbox:v1",
		SandboxMemoryMB: 512,
		AgentURL:        "http://localhost:8000",
		PublicURL:       "http://localhost:8080",
	}

	// Load environment variables, lowercasing names (e.g. SANDBOX_IMAGE -> sandbox_image)
	// to match the `koanf:"..."` struct tags above.
	if err := k.Load(env.Provider("", ".", func(s string) string {
		return strings.ToLower(s)
	}), nil); err != nil {
		return nil, fmt.Errorf("load env config: %w", err)
	}

	if err := k.Unmarshal("", cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	return cfg, nil
}
