package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// DefaultConfigPath is the default JSON file used for gomato configuration.
const DefaultConfigPath = "config.json"

// Config holds user-adjustable settings for gomato.
type Config struct {
	FocusMinutes  int    `json:"focus_minutes"`
	BreakMinutes  int    `json:"break_minutes"`
	MaxTodayTasks int    `json:"max_today_tasks"`
	StoragePath   string `json:"storage_path,omitempty"`
}

// DefaultConfig returns the default v0.x configuration.
func DefaultConfig() Config {
	return Config{
		FocusMinutes:  25,
		BreakMinutes:  5,
		MaxTodayTasks: MaxTodayTasks,
		StoragePath:   DefaultStoragePath,
	}
}

func (c Config) normalize() Config {
	def := DefaultConfig()
	if c.FocusMinutes <= 0 {
		c.FocusMinutes = def.FocusMinutes
	}
	if c.BreakMinutes <= 0 {
		c.BreakMinutes = def.BreakMinutes
	}
	if c.MaxTodayTasks <= 0 {
		c.MaxTodayTasks = def.MaxTodayTasks
	}
	if c.StoragePath == "" {
		c.StoragePath = def.StoragePath
	}
	return c
}

// FocusDuration returns the configured Pomodoro focus duration.
func (c Config) FocusDuration() time.Duration {
	return time.Duration(c.normalize().FocusMinutes) * time.Minute
}

// BreakDuration returns the configured Pomodoro break duration.
func (c Config) BreakDuration() time.Duration {
	return time.Duration(c.normalize().BreakMinutes) * time.Minute
}

// LoadConfig reads Config from path. Missing or empty files return DefaultConfig.
func LoadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return DefaultConfig(), nil
		}
		return Config{}, err
	}

	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return DefaultConfig(), nil
	}

	var cfg Config
	if err := json.Unmarshal(trimmed, &cfg); err != nil {
		return Config{}, err
	}
	return cfg.normalize(), nil
}

// SaveConfig writes Config to path as formatted JSON using an atomic rename.
func SaveConfig(path string, cfg Config) error {
	cfg = cfg.normalize()
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".config-*.json.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}

	cleanup = false
	return nil
}
