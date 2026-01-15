package config

import (
	"fmt"
	"os"

	"github.com/mikehostetler/wreckit_go/pkg/fs"
	"github.com/mikehostetler/wreckit_go/pkg/models"
)

// DefaultConfig is the default configuration
var DefaultConfig = &models.Config{
	SchemaVersion: 1,
	BaseBranch:    "main",
	BranchPrefix:  "wreckit/",
	MergeMode:     models.MergeModePR,
	Agent: models.AgentConfig{
		Mode:             models.AgentModeSDK,
		Command:          "claude",
		Args:             []string{},
		CompletionSignal: "<promise>COMPLETE</promise>",
	},
	MaxIterations:  100,
	TimeoutSeconds: 3600,
}

// LoadConfig loads the configuration from .wreckit/config.json
// If the file doesn't exist, returns default config
func LoadConfig(root string) (*models.Config, error) {
	configPath := fs.GetConfigPath(root)

	var cfg models.Config
	if err := fs.ReadJSON(configPath, &cfg); err != nil {
		if os.IsNotExist(err) {
			return DefaultConfig, nil
		}
		return nil, fmt.Errorf("failed to load config from %s: %w", configPath, err)
	}

	// Validate the loaded config
	if err := models.ValidateConfig(&cfg); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &cfg, nil
}

// SaveConfig saves the configuration to .wreckit/config.json
func SaveConfig(root string, cfg *models.Config) error {
	if err := models.ValidateConfig(cfg); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	configPath := fs.GetConfigPath(root)
	return fs.WriteJSON(configPath, cfg)
}

// InitConfig initializes a new config.json file with defaults
func InitConfig(root string) error {
	configPath := fs.GetConfigPath(root)

	// Check if config already exists
	if fs.FileExists(configPath) {
		return fmt.Errorf("config already exists at %s", configPath)
	}

	return SaveConfig(root, DefaultConfig)
}

// LoadOrCreateConfig loads config or creates it if it doesn't exist
func LoadOrCreateConfig(root string) (*models.Config, error) {
	cfg, err := LoadConfig(root)
	if err != nil {
		return nil, err
	}

	// If config doesn't exist, create it
	if cfg == DefaultConfig {
		if err := InitConfig(root); err != nil {
			return nil, fmt.Errorf("failed to create config: %w", err)
		}
	}

	return cfg, nil
}
