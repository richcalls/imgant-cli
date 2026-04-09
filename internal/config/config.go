// Package config manages on-disk configuration for the imgant CLI.
//
// Config is stored at ~/.imgant/config.json with mode 0600.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// DefaultEndpoint is the production ImgAnt API base URL.
const DefaultEndpoint = "https://api.imgant.com"

// Config is the on-disk configuration shape.
type Config struct {
	APIKey        string `json:"api_key,omitempty"`
	Endpoint      string `json:"endpoint,omitempty"`
	DefaultFormat string `json:"default_format,omitempty"`
}

// Path returns the absolute path to the config file.
func Path() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("locate home directory: %w", err)
	}
	return filepath.Join(home, ".imgant", "config.json"), nil
}

// Load reads the config file. A missing file returns an empty config and no error.
func Load() (*Config, error) {
	path, err := Path()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &Config{}, nil
		}
		return nil, fmt.Errorf("read config: %w", err)
	}
	cfg := &Config{}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	return cfg, nil
}

// Save writes the config to disk with mode 0600, creating the parent directory if needed.
func Save(cfg *Config) error {
	path, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}

// Resolved holds the effective settings after layering env vars over the file.
type Resolved struct {
	APIKey   string
	Endpoint string
	Format   string
}

// Resolve merges file config with environment variables. Env wins.
//
// Precedence (highest to lowest):
//  1. IMGANT_API_KEY / IMGANT_ENDPOINT environment variables
//  2. ~/.imgant/config.json
//  3. Built-in defaults
func Resolve() (*Resolved, error) {
	cfg, err := Load()
	if err != nil {
		return nil, err
	}
	r := &Resolved{
		APIKey:   cfg.APIKey,
		Endpoint: cfg.Endpoint,
		Format:   cfg.DefaultFormat,
	}
	if v := os.Getenv("IMGANT_API_KEY"); v != "" {
		r.APIKey = v
	}
	if v := os.Getenv("IMGANT_ENDPOINT"); v != "" {
		r.Endpoint = v
	}
	if r.Endpoint == "" {
		r.Endpoint = DefaultEndpoint
	}
	if r.Format == "" {
		r.Format = "url"
	}
	return r, nil
}
