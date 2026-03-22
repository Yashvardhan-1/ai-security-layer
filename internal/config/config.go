package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// -----------------------------------------------------------------------

// LoadConfig loads configuration from a YAML file
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Validate required fields
	if err := config.validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &config, nil
}

// -----------------------------------------------------------------------

// validate performs basic configuration validation
func (c *Config) validate() error {
	if c.Server.Port <= 0 {
		return fmt.Errorf("server port must be positive")
	}

	if c.Security.JWTSecret == "" {
		return fmt.Errorf("jwt_secret is required")
	}

	if len(c.Security.APIKeys) == 0 {
		return fmt.Errorf("at least one API key must be configured")
	}

	return nil
}

// -----------------------------------------------------------------------

// GetAPIKey retrieves API key configuration by key value
func (c *Config) GetAPIKey(key string) (*APIKey, bool) {
	for _, apiKey := range c.Security.APIKeys {
		if apiKey.Key == key {
			return &apiKey, true
		}
	}
	return nil, false
}

// -----------------------------------------------------------------------

// GetToolConfig retrieves tool configuration by name
func (c *Config) GetToolConfig(name string) (*ToolConfig, bool) {
	for _, tool := range c.Tools {
		if tool.Name == name {
			return &tool, true
		}
	}
	return nil, false
}