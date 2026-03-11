package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ai-security-layer/internal/executor"
	"ai-security-layer/internal/gateway"
	"ai-security-layer/internal/middleware"
	"ai-security-layer/internal/model"
)

func main() {
	// Setup structured logging
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	
	logger.Info("Starting AI Security Layer", "version", "0.1.0")
	
	// Create base executor (HTTP proxy to real tools)
	baseExecutor := executor.NewHTTPProxyExecutor(logger)
	
	// Build middleware chain (will be implemented in subsequent todos)
	// For now, just use the base executor
	secureExecutor := middleware.Chain(
		// TODO: Add middleware layers here
	)(baseExecutor)
	
	// Create HTTP server
	server := gateway.NewServer(secureExecutor, logger)
	router := server.SetupRoutes()
	
	httpServer := &http.Server{
		Addr:         ":8080",
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	
	// Start server in goroutine
	go func() {
		logger.Info("Server starting", "addr", httpServer.Addr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Server failed to start", "error", err)
			os.Exit(1)
		}
	}()
	
	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	
	logger.Info("Shutting down server...")
	
	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	if err := httpServer.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", "error", err)
		os.Exit(1)
	}
	
	logger.Info("Server exited")
}