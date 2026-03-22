package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ai-security-layer/internal/config"
	"ai-security-layer/internal/executor"
	"ai-security-layer/internal/gateway"
	"ai-security-layer/internal/middleware"
)

func main() {
	// Parse command line flags
	configPath := flag.String("config", "configs/server.yaml", "Path to configuration file")
	flag.Parse()

	// Setup structured logging
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	logger.Info("Starting AI Security Layer", "version", "0.1.0")

	// Load configuration
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		logger.Error("Failed to load configuration", "error", err, "path", *configPath)
		os.Exit(1)
	}

	logger.Info("Configuration loaded", "config_path", *configPath)

	// Create base executor (HTTP proxy to real tools)
	baseExecutor := executor.NewHTTPProxyExecutor(cfg, logger)

	// Build middleware chain with authentication
	secureExecutor := middleware.Chain(
		middleware.AuthMiddleware(cfg, logger),
		// TODO: Add more middleware layers here
	)(baseExecutor)

	// Create HTTP server
	server := gateway.NewServer(secureExecutor, logger)
	router := server.SetupRoutes()

	// Configure HTTP server from config
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	httpServer := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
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