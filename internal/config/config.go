package config

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
)

// Config represents the application configuration
type Config struct {
	Todoist TodoistConfig `toml:"todoist"`
}

// TodoistConfig contains Todoist-specific configuration
type TodoistConfig struct {
	APIToken  string `toml:"api_token"`
	ProjectID string `toml:"project_id"`
}

// Load reads and parses the configuration file
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Validate required fields
	if cfg.Todoist.APIToken == "" {
		return nil, fmt.Errorf("todoist.api_token is required")
	}
	if cfg.Todoist.ProjectID == "" {
		return nil, fmt.Errorf("todoist.project_id is required")
	}

	return &cfg, nil
}
