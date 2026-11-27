package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Config stores user preferences for KeepCLI.
type Config struct {
	Theme        string `json:"theme"`
	DefaultColor string `json:"default_color"`
	Autosave     bool   `json:"autosave"`
}

// Default returns the default configuration.
func Default() Config {
	return Config{
		Theme:        "auto",
		DefaultColor: "default",
		Autosave:     true,
	}
}

// DefaultPath returns the default path for config.json.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "keepcli", "config.json"), nil
}

// Load reads Config from path, returning Default() if the file does not exist.
func Load(path string) (Config, error) {
	cfg := Default()
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Default(), err
	}
	if cfg.Theme == "" {
		cfg.Theme = "auto"
	}
	if cfg.DefaultColor == "" {
		cfg.DefaultColor = "default"
	}
	return cfg, nil
}

// Save writes Config to path, creating parent directories if needed.
func Save(path string, cfg Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}
