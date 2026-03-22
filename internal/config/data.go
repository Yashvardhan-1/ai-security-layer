package config

import "time"

// Config represents the application configuration
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Security SecurityConfig `yaml:"security"`
	Tools    []ToolConfig   `yaml:"tools"`
	Audit    AuditConfig    `yaml:"audit"`
	Risk     RiskConfig     `yaml:"risk"`
}

// ServerConfig holds server-related configuration
type ServerConfig struct {
	Port         int           `yaml:"port"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
	IdleTimeout  time.Duration `yaml:"idle_timeout"`
}

// SecurityConfig holds security-related configuration
type SecurityConfig struct {
	JWTSecret string    `yaml:"jwt_secret"`
	APIKeys   []APIKey  `yaml:"api_keys"`
}

// APIKey represents an API key configuration
type APIKey struct {
	Key        string            `yaml:"key"`
	UserID     string            `yaml:"user_id"`
	Roles      []string          `yaml:"roles"`
	Attributes map[string]string `yaml:"attributes"`
}

// ToolConfig represents a tool configuration
type ToolConfig struct {
	Name        string        `yaml:"name"`
	Upstream    string        `yaml:"upstream"`
	Timeout     time.Duration `yaml:"timeout"`
	Sensitivity int           `yaml:"sensitivity"`
}

// AuditConfig holds audit-related configuration
type AuditConfig struct {
	Storage       string `yaml:"storage"`
	SQLitePath    string `yaml:"sqlite_path"`
	EncryptionKey string `yaml:"encryption_key"`
}

// RiskConfig holds risk scoring configuration
type RiskConfig struct {
	Thresholds RiskThresholds `yaml:"thresholds"`
	Weights    RiskWeights    `yaml:"weights"`
}

// RiskThresholds defines risk score thresholds
type RiskThresholds struct {
	Low  int `yaml:"low"`
	High int `yaml:"high"`
}

// RiskWeights defines risk scoring weights
type RiskWeights struct {
	ToolSensitivity float64 `yaml:"tool_sensitivity"`
	InputEntropy    float64 `yaml:"input_entropy"`
	UserTrust       float64 `yaml:"user_trust"`
	RateAnomaly     float64 `yaml:"rate_anomaly"`
	ParameterFlags  float64 `yaml:"parameter_flags"`
}

