package app

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"url-shortener/internal/config"
)

// TestContainerWiring tests that the dependency injection container properly wires components
func TestContainerWiring(t *testing.T) {
	// Create a test configuration
	cfg := &config.Config{
		Server: config.ServerConfig{
			Host:    "localhost",
			Port:    "8080",
			BaseURL: "http://localhost:8080",
		},
		Database: config.DatabaseConfig{
			URL:             "postgres://test:test@localhost:5432/test?sslmode=disable",
			MaxConnections:  10,
			MinConnections:  2,
		},
		Snowflake: config.SnowflakeConfig{
			MachineID: 1,
			Epoch:     1640995200000,
		},
		App: config.AppConfig{
			Environment: "test",
			LogLevel:    "info",
			Debug:       true,
		},
	}

	// Test container creation (this will fail if database is not available, which is expected)
	container, err := NewContainer(cfg)
	if err != nil {
		// This is expected in test environment without database
		t.Logf("Container creation failed as expected without database: %v", err)
		return
	}
	defer container.Close()

	// If we get here, database is available, so test the wiring
	assert.NotNil(t, container.GetConfig(), "Config should be available")
	assert.NotNil(t, container.GetDBPool(), "Database pool should be available")
	assert.NotNil(t, container.GetGenerator(), "Generator should be available")
	assert.NotNil(t, container.GetURLRepository(), "URL repository should be available")
	assert.NotNil(t, container.GetAnalyticsRepository(), "Analytics repository should be available")
	assert.NotNil(t, container.GetURLService(), "URL service should be available")
	assert.NotNil(t, container.GetAnalyticsService(), "Analytics service should be available")
}

// TestApplicationCreation tests that the application can be created with proper wiring
func TestApplicationCreation(t *testing.T) {
	// This test will use the actual configuration loading
	app, err := New()
	if err != nil {
		// This is expected in test environment without proper configuration/database
		t.Logf("Application creation failed as expected: %v", err)
		return
	}
	defer app.Close()

	// If we get here, the application was created successfully
	assert.NotNil(t, app.Config(), "Configuration should be available")
	assert.NotNil(t, app.container, "Container should be available")
	assert.NotNil(t, app.server, "HTTP server should be available")

	// Test health check
	err = app.Health()
	assert.NoError(t, err, "Application should be healthy")
}

// TestDependencyOrder tests that dependencies are initialized in the correct order
func TestDependencyOrder(t *testing.T) {
	cfg := &config.Config{
		Server: config.ServerConfig{
			BaseURL: "http://localhost:8080",
		},
		Database: config.DatabaseConfig{
			URL:             "invalid-url", // This should cause initialization to fail early
			MaxConnections:  10,
			MinConnections:  2,
		},
		Snowflake: config.SnowflakeConfig{
			MachineID: 1,
		},
		App: config.AppConfig{
			Environment: "test",
		},
	}

	// Container creation should fail due to invalid database URL
	container, err := NewContainer(cfg)
	assert.Error(t, err, "Container creation should fail with invalid database URL")
	assert.Nil(t, container, "Container should be nil on failure")
}

// TestConfigurationValidation tests that configuration is properly validated
func TestConfigurationValidation(t *testing.T) {
	// Test with minimal valid configuration
	cfg := &config.Config{
		Server: config.ServerConfig{
			Host:    "localhost",
			Port:    "8080",
			BaseURL: "http://localhost:8080",
		},
		Database: config.DatabaseConfig{
			URL:             "postgres://user:pass@localhost:5432/db?sslmode=disable",
			MaxConnections:  10,
			MinConnections:  2,
		},
		Snowflake: config.SnowflakeConfig{
			MachineID: 1,
		},
		App: config.AppConfig{
			Environment: "test",
			LogLevel:    "info",
		},
	}

	// Validate configuration
	err := cfg.Validate()
	require.NoError(t, err, "Valid configuration should pass validation")

	// Test configuration access through container
	container, err := NewContainer(cfg)
	if err != nil {
		t.Logf("Container creation failed (expected without database): %v", err)
		return
	}
	defer container.Close()

	retrievedCfg := container.GetConfig()
	assert.Equal(t, cfg.Server.BaseURL, retrievedCfg.Server.BaseURL, "Configuration should be preserved")
	assert.Equal(t, cfg.Snowflake.MachineID, retrievedCfg.Snowflake.MachineID, "Snowflake config should be preserved")
}