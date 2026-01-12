package app

import (
	"context"
	"url-shortener/internal/config"
)

// Application defines the interface for the main application
type Application interface {
	// Run starts the application and blocks until shutdown
	Run() error
	
	// Health returns the current health status of the application
	Health() error
	
	// Config returns the application configuration
	Config() *config.Config
	
	// Close gracefully shuts down the application and releases resources
	Close() error
}

// HealthChecker defines the interface for health checking components
type HealthChecker interface {
	// HealthCheck returns nil if the component is healthy, error otherwise
	HealthCheck(ctx context.Context) error
}

// Shutdowner defines the interface for components that need graceful shutdown
type Shutdowner interface {
	// Shutdown gracefully shuts down the component
	Shutdown(ctx context.Context) error
}

// Component represents a generic application component
type Component interface {
	// Name returns the component name for logging and identification
	Name() string
	
	// Start initializes and starts the component
	Start(ctx context.Context) error
	
	// Stop gracefully stops the component
	Stop(ctx context.Context) error
}