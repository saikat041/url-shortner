package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"url-shortener/internal/config"
	"url-shortener/internal/handler"
)

// App represents the main application with all dependencies
type App struct {
	container *Container
	server    *http.Server
}

// New creates a new application instance with all dependencies wired together
func New() (*App, error) {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load configuration: %w", err)
	}

	// Initialize dependency injection container
	container, err := NewContainer(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize container: %w", err)
	}

	// Create HTTP server with dependency injection
	router := handler.SetupRouter(
		container.GetURLService(),
		container.GetAnalyticsService(),
	)
	
	server := &http.Server{
		Addr:         cfg.GetServerAddress(),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	return &App{
		container: container,
		server:    server,
	}, nil
}

// Run starts the application and handles graceful shutdown
func (a *App) Run() error {
	cfg := a.container.GetConfig()
	
	// Log startup information
	log.Printf("Starting URL Shortener server...")
	log.Printf("Environment: %s", cfg.App.Environment)
	log.Printf("Log Level: %s", cfg.App.LogLevel)
	log.Printf("Base URL: %s", cfg.Server.BaseURL)
	log.Printf("Machine ID: %d", cfg.Snowflake.MachineID)
	log.Printf("Database: Connected with %d max connections", cfg.Database.MaxConnections)

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start server in a goroutine
	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("Server starting on %s", a.server.Addr)
		if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverErrors <- fmt.Errorf("server failed to start: %w", err)
		}
	}()

	// Wait for interrupt signal or server error
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		return fmt.Errorf("server error: %w", err)
	case sig := <-shutdown:
		log.Printf("Received signal %v, initiating graceful shutdown...", sig)
		return a.gracefulShutdown(ctx)
	}
}

// gracefulShutdown handles graceful shutdown of all application components
func (a *App) gracefulShutdown(ctx context.Context) error {
	log.Println("Starting graceful shutdown...")

	// Create shutdown context with timeout
	shutdownCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Shutdown HTTP server
	log.Println("Shutting down HTTP server...")
	if err := a.server.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP server shutdown error: %v", err)
		// Force close if graceful shutdown fails
		if closeErr := a.server.Close(); closeErr != nil {
			log.Printf("HTTP server force close error: %v", closeErr)
		}
	} else {
		log.Println("HTTP server shutdown completed")
	}

	// Wait for any ongoing background operations to complete
	// This gives time for analytics goroutines to finish
	log.Println("Waiting for background operations to complete...")
	time.Sleep(2 * time.Second)

	// Close container resources
	log.Println("Closing application resources...")
	if err := a.container.Close(); err != nil {
		log.Printf("Error closing container resources: %v", err)
	} else {
		log.Println("Application resources closed successfully")
	}

	log.Println("Graceful shutdown completed")
	return nil
}

// Health returns the health status of the application
func (a *App) Health() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return a.container.HealthCheck(ctx)
}

// Config returns the application configuration
func (a *App) Config() *config.Config {
	return a.container.GetConfig()
}

// Close closes all application resources
func (a *App) Close() error {
	return a.container.Close()
}