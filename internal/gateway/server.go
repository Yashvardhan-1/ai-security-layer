package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"ai-security-layer/internal/model"

	"github.com/gorilla/mux"
)

// Server represents the HTTP gateway server
type Server struct {
	executor model.ToolExecutor
	logger   *slog.Logger
}

// NewServer creates a new HTTP gateway server
func NewServer(executor model.ToolExecutor, logger *slog.Logger) *Server {
	return &Server{
		executor: executor,
		logger:   logger,
	}
}

// SetupRoutes configures the HTTP routes
func (s *Server) SetupRoutes() *mux.Router {
	r := mux.NewRouter()
	
	// API routes
	api := r.PathPrefix("/v1").Subrouter()
	api.HandleFunc("/tool/execute", s.handleToolExecute).Methods("POST")
	api.HandleFunc("/health", s.handleHealth).Methods("GET")
	
	return r
}

// handleToolExecute handles tool execution requests
func (s *Server) handleToolExecute(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	
	// Parse request
	var toolCall model.ToolCall
	if err := json.NewDecoder(r.Body).Decode(&toolCall); err != nil {
		s.writeError(w, http.StatusBadRequest, "Invalid JSON: %v", err)
		return
	}
	
	// Set timestamp if not provided
	if toolCall.Timestamp.IsZero() {
		toolCall.Timestamp = time.Now()
	}
	
	// Extract auth token from header and add to context
	authToken := r.Header.Get("Authorization")
	if authToken != "" {
		ctx = context.WithValue(ctx, "auth_token", authToken)
	}
	
	s.logger.Info("Processing tool call",
		"tool", toolCall.ToolName,
		"user", toolCall.UserID,
		"id", toolCall.ID)
	
	// Execute through middleware chain
	result, err := s.executor.Execute(ctx, toolCall)
	if err != nil {
		s.logger.Error("Tool execution failed",
			"error", err,
			"tool", toolCall.ToolName,
			"user", toolCall.UserID)
		s.writeError(w, http.StatusInternalServerError, "Execution failed: %v", err)
		return
	}
	
	// Return result
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		s.logger.Error("Failed to encode response", "error", err)
	}
}

// handleHealth handles health check requests
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().UTC(),
		"service":   "ai-security-layer",
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// writeError writes an error response
func (s *Server) writeError(w http.ResponseWriter, status int, format string, args ...interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	
	response := map[string]string{
		"error": fmt.Sprintf(format, args...),
	}
	
	json.NewEncoder(w).Encode(response)
}