package executor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"ai-security-layer/internal/config"
	"ai-security-layer/internal/model"
)

// HTTPProxyExecutor proxies tool calls to upstream HTTP services
type HTTPProxyExecutor struct {
	config     *config.Config
	logger     *slog.Logger
	httpClient *http.Client
}

// NewHTTPProxyExecutor creates a new HTTP proxy executor
func NewHTTPProxyExecutor(cfg *config.Config, logger *slog.Logger) *HTTPProxyExecutor {
	return &HTTPProxyExecutor{
		config: cfg,
		logger: logger,
		httpClient: &http.Client{
			Timeout: 30 * time.Second, // Default timeout
		},
	}
}

// Execute implements the ToolExecutor interface
func (e *HTTPProxyExecutor) Execute(ctx context.Context, call model.ToolCall) (model.ToolResult, error) {
	e.logger.Info("Executing tool call", "tool", call.ToolName, "user", call.UserID)

	// Get tool configuration
	toolConfig, exists := e.config.GetToolConfig(call.ToolName)
	if !exists {
		e.logger.Warn("Unknown tool", "tool", call.ToolName)
		return model.ToolResult{
			Blocked: true,
			Error:   fmt.Sprintf("Unknown tool: %s", call.ToolName),
		}, nil
	}

	// For now, return a mock response since we don't have real upstream services
	// In a real implementation, this would proxy to toolConfig.Upstream
	mockResponse := map[string]interface{}{
		"message":     "Tool executed successfully (mock)",
		"tool":        call.ToolName,
		"upstream":    toolConfig.Upstream,
		"sensitivity": toolConfig.Sensitivity,
		"input":       json.RawMessage(call.Input),
	}

	output, err := json.Marshal(mockResponse)
	if err != nil {
		e.logger.Error("Failed to marshal mock response", "error", err)
		return model.ToolResult{
			Error: "Internal error: failed to create response",
		}, err
	}

	return model.ToolResult{
		Output:    output,
		Error:     "",
		Blocked:   false,
		RiskScore: toolConfig.Sensitivity * 10, // Simple risk score based on sensitivity, this will be replaced with the actual risk score
	}, nil
}

// proxyToUpstream would implement the actual HTTP proxy logic
// This is a placeholder for the real implementation
func (e *HTTPProxyExecutor) proxyToUpstream(ctx context.Context, call model.ToolCall, upstream string, timeout time.Duration) (model.ToolResult, error) {
	// Create HTTP request
	reqBody, err := json.Marshal(call)
	if err != nil {
		return model.ToolResult{}, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", upstream, bytes.NewBuffer(reqBody))
	if err != nil {
		return model.ToolResult{}, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// Set timeout for this specific request
	client := &http.Client{Timeout: timeout}

	// Execute request
	resp, err := client.Do(req)
	if err != nil {
		return model.ToolResult{}, fmt.Errorf("upstream request failed: %w", err)
	}
	defer resp.Body.Close()

	// Handle response
	var result model.ToolResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return model.ToolResult{}, fmt.Errorf("failed to decode upstream response: %w", err)
	}

	return result, nil
}