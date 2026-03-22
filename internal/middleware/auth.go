package middleware

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"ai-security-layer/internal/config"
	"ai-security-layer/internal/model"

	"github.com/golang-jwt/jwt/v5"
)

// AuthMiddleware creates authentication middleware
func AuthMiddleware(cfg *config.Config, logger *slog.Logger) model.Middleware {
	return func(next model.ToolExecutor) model.ToolExecutor {
		return &authExecutor{
			next:   next,
			config: cfg,
			logger: logger,
		}
	}
}

type authExecutor struct {
	next   model.ToolExecutor
	config *config.Config
	logger *slog.Logger
}

func (a *authExecutor) Execute(ctx context.Context, call model.ToolCall) (model.ToolResult, error) {
	// Extract auth token from context
	authToken, ok := ctx.Value("auth_token").(string)
	if !ok || authToken == "" {
		a.logger.Warn("Missing authorization token", "tool", call.ToolName, "user", call.UserID)
		return model.ToolResult{
			Blocked: true,
			Error:   "Authorization required",
		}, nil
	}

	// Authenticate and get user context
	userCtx, err := a.authenticate(authToken)
	if err != nil {
		a.logger.Warn("Authentication failed", 
			"error", err, 
			"tool", call.ToolName, 
			"user", call.UserID)
		return model.ToolResult{
			Blocked: true,
			Error:   "Authentication failed: " + err.Error(),
		}, nil
	}

	// Verify user ID matches
	if userCtx.UserID != call.UserID {
		a.logger.Warn("User ID mismatch", 
			"token_user", userCtx.UserID, 
			"call_user", call.UserID,
			"tool", call.ToolName)
		return model.ToolResult{
			Blocked: true,
			Error:   "User ID mismatch",
		}, nil
	}

	// Perform RBAC check
	if !a.checkRBAC(userCtx, call.ToolName) {
		a.logger.Warn("RBAC check failed", 
			"user", userCtx.UserID, 
			"roles", userCtx.Roles,
			"tool", call.ToolName)
		return model.ToolResult{
			Blocked: true,
			Error:   "Access denied: insufficient permissions",
		}, nil
	}

	a.logger.Info("Authentication successful", 
		"user", userCtx.UserID, 
		"roles", userCtx.Roles,
		"tool", call.ToolName)

	// Add user context to the context for downstream middleware
	ctx = context.WithValue(ctx, "user_context", userCtx)

	// Continue to next middleware
	return a.next.Execute(ctx, call)
}

// authenticate validates the auth token and returns user context
func (a *authExecutor) authenticate(authToken string) (*model.UserContext, error) {
	// Remove "Bearer " prefix if present
	if strings.HasPrefix(authToken, "Bearer ") {
		authToken = strings.TrimPrefix(authToken, "Bearer ")
	}

	// Try API key authentication first
	if userCtx, err := a.authenticateAPIKey(authToken); err == nil {
		return userCtx, nil
	}

	// Try JWT authentication
	if userCtx, err := a.authenticateJWT(authToken); err == nil {
		return userCtx, nil
	}

	return nil, errors.New("invalid authentication token")
}

// authenticateAPIKey validates API key and returns user context
func (a *authExecutor) authenticateAPIKey(token string) (*model.UserContext, error) {
	apiKey, exists := a.config.GetAPIKey(token)
	if !exists {
		return nil, errors.New("invalid API key")
	}

	return &model.UserContext{
		UserID:     apiKey.UserID,
		Roles:      apiKey.Roles,
		Attributes: apiKey.Attributes,
	}, nil
}

// authenticateJWT validates JWT token and returns user context
func (a *authExecutor) authenticateJWT(tokenString string) (*model.UserContext, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(a.config.Security.JWTSecret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse JWT: %w", err)
	}

	if !token.Valid {
		return nil, errors.New("invalid JWT token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid JWT claims")
	}

	// Extract user information from claims
	userID, ok := claims["user_id"].(string)
	if !ok {
		return nil, errors.New("missing user_id in JWT claims")
	}

	// Extract roles (optional)
	var roles []string
	if rolesInterface, exists := claims["roles"]; exists {
		if rolesSlice, ok := rolesInterface.([]interface{}); ok {
			for _, role := range rolesSlice {
				if roleStr, ok := role.(string); ok {
					roles = append(roles, roleStr)
				}
			}
		}
	}

	// Extract attributes (optional)
	attributes := make(map[string]string)
	if attrsInterface, exists := claims["attributes"]; exists {
		if attrsMap, ok := attrsInterface.(map[string]interface{}); ok {
			for key, value := range attrsMap {
				if valueStr, ok := value.(string); ok {
					attributes[key] = valueStr
				}
			}
		}
	}

	return &model.UserContext{
		UserID:     userID,
		Roles:      roles,
		Attributes: attributes,
	}, nil
}

// checkRBAC performs role-based access control check
func (a *authExecutor) checkRBAC(userCtx *model.UserContext, toolName string) bool {
	// For now, implement basic RBAC based on tool sensitivity
	// This will be enhanced when we implement the full policy engine
	
	// Get tool configuration
	toolConfig, exists := a.config.GetToolConfig(toolName)
	if !exists {
		// Unknown tools are denied by default
		return false
	}

	// Basic role-based checks based on tool sensitivity
	switch {
	case toolConfig.Sensitivity >= 9:
		// High-risk tools require admin role
		return a.hasRole(userCtx, "admin")
	case toolConfig.Sensitivity >= 5:
		// Medium-risk tools require admin or developer role
		return a.hasRole(userCtx, "admin") || a.hasRole(userCtx, "developer")
	default:
		// Low-risk tools allow admin, developer, or viewer
		return a.hasRole(userCtx, "admin") || 
			   a.hasRole(userCtx, "developer") || 
			   a.hasRole(userCtx, "viewer")
	}
}

// hasRole checks if user has a specific role
func (a *authExecutor) hasRole(userCtx *model.UserContext, role string) bool {
	for _, userRole := range userCtx.Roles {
		if userRole == role {
			return true
		}
	}
	return false
}