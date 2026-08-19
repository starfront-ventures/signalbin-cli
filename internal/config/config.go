// Package config reads and writes signalbin-cli's local config file
// (~/.config/signalbin/config.json), holding the saved server URL and token
// from `signalbin auth login`.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const DefaultServer = "https://signalbin.work"

type Config struct {
	Server string `json:"server"`
	Token  string `json:"token"`
}

func path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "signalbin", "config.json"), nil
}

// Load reads the saved config. A missing file is not an error - it returns
// a zero-value Config so callers can fall back to flags/env vars.
func Load() (Config, error) {
	p, err := path()
	if err != nil {
		return Config{}, err
	}
	b, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := json.Unmarshal(b, &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func Save(cfg Config) error {
	p, err := path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, b, 0o600)
}

func Clear() error {
	p, err := path()
	if err != nil {
		return err
	}
	err = os.Remove(p)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
