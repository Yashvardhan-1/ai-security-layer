package executor

import (
	"context"
	"log/slog"

	"ai-security-layer/internal/model"
)

// HTTPProxyExecutor proxies tool calls to upstream HTTP services
type HTTPProxyExecutor struct {
	logger *slog.Logger
	// TODO: Add tool registry and HTTP client in next iteration
}

// NewHTTPProxyExecutor creates a new HTTP proxy executor
func NewHTTPProxyExecutor(logger *slog.Logger) *HTTPProxyExecutor {
	return &HTTPProxyExecutor{
		logger: logger,
	}
}

// Execute implements the ToolExecutor interface
func (e *HTTPProxyExecutor) Execute(ctx context.Context, call model.ToolCall) (model.ToolResult, error) {
	e.logger.Info("Executing tool call", "tool", call.ToolName, "user", call.UserID)
	
	// TODO: Implement actual HTTP proxy logic
	// For now, return a mock response
	return model.ToolResult{
		Output:    []byte(`{"message": "Tool execution not yet implemented", "tool": "` + call.ToolName + `"}`),
		Error:     "",
		Blocked:   false,
		RiskScore: 0,
	}, nil
}