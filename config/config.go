package config

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/goccy/go-yaml"
)

type Alias struct {
	Package string `yaml:"package"`
	Command string `yaml:"command"`
}

type Config struct {
	ProfilesPath        string            `yaml:"profiles_path"`
	WorkspacePath       string            `yaml:"workspace_path"`
	TmuxBaseWindowIndex int               `yaml:"tmux_base_window_index"`
	Aliases             map[string]*Alias `yaml:"aliases,omitempty"`
}

// GetConfigDir follows XDG on every OS, unlike os.UserConfigDir.
func GetConfigDir() string {
	if configDir := os.Getenv("XDG_CONFIG_HOME"); configDir != "" {
		return configDir
	}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(homeDir, ".config")
}

func GetConfigPath() string {
	configDir := GetConfigDir()
	if configDir == "" {
		return ""
	}
	return filepath.Join(configDir, "np", "config.yaml")
}

func LoadConfig() (*Config, error) {
	configPath := GetConfigPath()
	if configPath == "" {
		return nil, os.ErrNotExist
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &Config{}, nil
		}
		return nil, err
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func (c *Config) GetWorkspacePath() string {
	if c != nil && c.WorkspacePath != "" {
		return c.WorkspacePath
	}

	stateDir := os.Getenv("XDG_STATE_HOME")
	if stateDir == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		stateDir = filepath.Join(homeDir, ".local", "state")
	}
	return filepath.Join(stateDir, "np", "workspace.yaml")
}
