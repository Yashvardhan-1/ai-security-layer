package model

import (
	"context"
	"encoding/json"
	"time"
)

// ToolCall represents an incoming tool execution request
type ToolCall struct {
	ID        string            `json:"id"`
	UserID    string            `json:"user_id"`
	SessionID string            `json:"session_id"`
	ToolName  string            `json:"tool_name"`
	Input     json.RawMessage   `json:"input"`
	Metadata  map[string]string `json:"metadata"`
	Timestamp time.Time         `json:"timestamp"`
}

// ToolResult represents the result of tool execution
type ToolResult struct {
	Output    json.RawMessage `json:"output"`
	Error     string          `json:"error,omitempty"`
	Blocked   bool            `json:"blocked"`
	RiskScore int             `json:"risk_score"`
}

// Decision represents a policy evaluation decision
type Decision struct {
	Allowed   bool   `json:"allowed"`
	Reason    string `json:"reason"`
	PolicyID  string `json:"policy_id"`
	RiskScore int    `json:"risk_score"`
}

// AuditRecord represents an immutable audit log entry
type AuditRecord struct {
	ID             string    `json:"id"`
	Timestamp      time.Time `json:"timestamp"`
	UserID         string    `json:"user_id"`
	ToolName       string    `json:"tool_name"`
	InputHash      string    `json:"input_hash"`   // SHA-256
	OutputHash     string    `json:"output_hash"`
	Decision       string    `json:"decision"`     // allowed | denied | sanitized
	PolicyVersion  string    `json:"policy_version"`
	RiskScore      int       `json:"risk_score"`
	DurationMs     int64     `json:"duration_ms"`
	PrevRecordHash string    `json:"prev_record_hash"` // Hash chain for integrity
}

// UserContext contains user authentication and authorization information
type UserContext struct {
	UserID     string            `json:"user_id"`
	Roles      []string          `json:"roles"`
	Attributes map[string]string `json:"attributes"`
}

// ToolExecutor is the core interface for executing tools
type ToolExecutor interface {
	Execute(ctx context.Context, call ToolCall) (ToolResult, error)
}

// Middleware is a function that wraps a ToolExecutor
type Middleware func(ToolExecutor) ToolExecutor

// ValidationResult represents input validation results
type ValidationResult struct {
	Valid      bool        `json:"valid"`
	Violations []Violation `json:"violations"`
}

// Violation represents a validation violation
type Violation struct {
	Field    string `json:"field"`
	Category string `json:"category"` // "schema", "injection", "boundary"
	Message  string `json:"message"`
}

// Redaction represents a sanitization action
type Redaction struct {
	Field    string `json:"field"`
	Category string `json:"category"` // "secret", "pii", "path"
	Original string `json:"original"`
	Masked   string `json:"masked"`
}