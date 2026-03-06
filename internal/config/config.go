package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Config represents the CLI configuration file structure.
type Config struct {
	Auth     AuthConfig     `toml:"auth"`
	Defaults DefaultsConfig `toml:"defaults"`
}

// AuthConfig holds authentication settings.
type AuthConfig struct {
	PAT string `toml:"pat"`
}

// DefaultsConfig holds default settings.
type DefaultsConfig struct {
	SharingID string `toml:"sharing_id"`
	Output    string `toml:"output"`
}

// GetConfigPath returns the path to the config file.
func GetConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "gandi-cli", "config.toml")
}

// LoadConfig reads the config file from disk.
func LoadConfig() Config {
	var cfg Config
	path := GetConfigPath()
	if path == "" {
		return cfg
	}
	_, err := toml.DecodeFile(path, &cfg)
	if err != nil {
		// If the file doesn't exist or can't be read, return empty config
		return cfg
	}
	return cfg
}

// SaveConfig writes the config to disk, creating directories as needed.
func SaveConfig(cfg Config) error {
	path := GetConfigPath()
	if path == "" {
		return fmt.Errorf("unable to determine config path")
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("opening config file: %w", err)
	}
	defer f.Close()

	encoder := toml.NewEncoder(f)
	if err := encoder.Encode(cfg); err != nil {
		return fmt.Errorf("encoding config: %w", err)
	}

	return nil
}
