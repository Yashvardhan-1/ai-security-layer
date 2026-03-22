package middleware

import (
	"context"
	"log/slog"
	"os"
	"testing"
	"time"

	"ai-security-layer/internal/auth"
	"ai-security-layer/internal/config"
	"ai-security-layer/internal/model"
)

// mockExecutor is a test implementation of ToolExecutor
type mockExecutor struct {
	result model.ToolResult
	err    error
}

func (m *mockExecutor) Execute(ctx context.Context, call model.ToolCall) (model.ToolResult, error) {
	return m.result, m.err
}

func TestAuthMiddleware_APIKey(t *testing.T) {
	// Setup test config
	cfg := &config.Config{
		Security: config.SecurityConfig{
			JWTSecret: "test-secret",
			APIKeys: []config.APIKey{
				{
					Key:    "test-key-123",
					UserID: "testuser",
					Roles:  []string{"developer"},
					Attributes: map[string]string{
						"department": "engineering",
					},
				},
			},
		},
		Tools: []config.ToolConfig{
			{
				Name:        "readFile",
				Sensitivity: 2,
			},
		},
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	
	// Create mock executor
	mockExec := &mockExecutor{
		result: model.ToolResult{Output: []byte(`{"success": true}`)},
	}

	// Create auth middleware
	authMW := AuthMiddleware(cfg, logger)
	executor := authMW(mockExec)

	// Test valid API key
	ctx := context.WithValue(context.Background(), "auth_token", "test-key-123")
	call := model.ToolCall{
		UserID:   "testuser",
		ToolName: "readFile",
	}

	result, err := executor.Execute(ctx, call)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if result.Blocked {
		t.Errorf("Expected call to be allowed, but it was blocked: %s", result.Error)
	}
}

func TestAuthMiddleware_InvalidAPIKey(t *testing.T) {
	cfg := &config.Config{
		Security: config.SecurityConfig{
			APIKeys: []config.APIKey{
				{Key: "valid-key", UserID: "testuser", Roles: []string{"developer"}},
			},
		},
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	mockExec := &mockExecutor{}
	
	authMW := AuthMiddleware(cfg, logger)
	executor := authMW(mockExec)

	// Test invalid API key
	ctx := context.WithValue(context.Background(), "auth_token", "invalid-key")
	call := model.ToolCall{UserID: "testuser", ToolName: "readFile"}

	result, err := executor.Execute(ctx, call)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if !result.Blocked {
		t.Errorf("Expected call to be blocked, but it was allowed")
	}
}

func TestAuthMiddleware_JWT(t *testing.T) {
	secret := "test-jwt-secret"
	cfg := &config.Config{
		Security: config.SecurityConfig{
			JWTSecret: secret,
		},
		Tools: []config.ToolConfig{
			{Name: "readFile", Sensitivity: 2},
		},
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	mockExec := &mockExecutor{
		result: model.ToolResult{Output: []byte(`{"success": true}`)},
	}

	authMW := AuthMiddleware(cfg, logger)
	executor := authMW(mockExec)

	// Generate valid JWT
	token, err := auth.CreateJWT("testuser", []string{"developer"}, map[string]string{"dept": "eng"}, secret, time.Hour)
	if err != nil {
		t.Fatalf("Failed to create JWT: %v", err)
	}

	// Test valid JWT
	ctx := context.WithValue(context.Background(), "auth_token", "Bearer "+token)
	call := model.ToolCall{UserID: "testuser", ToolName: "readFile"}

	result, err := executor.Execute(ctx, call)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if result.Blocked {
		t.Errorf("Expected call to be allowed, but it was blocked: %s", result.Error)
	}
}

func TestAuthMiddleware_UserIDMismatch(t *testing.T) {
	cfg := &config.Config{
		Security: config.SecurityConfig{
			APIKeys: []config.APIKey{
				{Key: "test-key", UserID: "user1", Roles: []string{"developer"}},
			},
		},
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	mockExec := &mockExecutor{}
	
	authMW := AuthMiddleware(cfg, logger)
	executor := authMW(mockExec)

	// Test user ID mismatch
	ctx := context.WithValue(context.Background(), "auth_token", "test-key")
	call := model.ToolCall{UserID: "user2", ToolName: "readFile"} // Different user ID

	result, err := executor.Execute(ctx, call)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if !result.Blocked {
		t.Errorf("Expected call to be blocked due to user ID mismatch, but it was allowed")
	}
}