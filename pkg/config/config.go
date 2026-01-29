/*
Package config provides configuration management for kubectl-oidc-login.

Purpose: Loads and manages configuration from YAML files and environment variables.
*/

package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config represents the application configuration
type Config struct {
	Keycloak KeycloakConfig `yaml:"keycloak"`
	Auth     AuthConfig     `yaml:"auth"`
}

// KeycloakConfig contains Keycloak connection settings
type KeycloakConfig struct {
	IssuerURL string `yaml:"issuer_url"`
	ClientID  string `yaml:"client_id"`
}

// AuthConfig contains authentication settings
type AuthConfig struct {
	Mode        string `yaml:"mode"`         // "oidc" or "direct"
	AutoRefresh bool   `yaml:"auto_refresh"` // Enable automatic token refresh
	CachePath   string `yaml:"cache_path"`   // Token cache file path
}

// Load reads configuration from file
func Load(path string) (*Config, error) {
	if path == "" {
		path = filepath.Join(os.Getenv("HOME"), ".kube", "oidc-login-config.yaml")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Set defaults
	if config.Auth.CachePath == "" {
		config.Auth.CachePath = filepath.Join(os.Getenv("HOME"), ".kube", "keycloak-tokens")
	}

	if config.Auth.Mode == "" {
		config.Auth.Mode = "oidc"
	}

	return &config, nil
}
