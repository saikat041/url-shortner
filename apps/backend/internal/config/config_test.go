package config

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	// Save original environment
	originalEnv := make(map[string]string)
	envVars := []string{
		"HOST", "PORT", "BASE_URL", "DATABASE_URL", "DB_HOST", "DB_PORT", 
		"DB_NAME", "DB_USER", "DB_PASSWORD", "MACHINE_ID", "ENV", "LOG_LEVEL",
	}
	
	for _, key := range envVars {
		originalEnv[key] = os.Getenv(key)
	}
	
	// Clean environment
	for _, key := range envVars {
		os.Unsetenv(key)
	}
	
	// Restore environment after test
	defer func() {
		for key, value := range originalEnv {
			if value != "" {
				os.Setenv(key, value)
			} else {
				os.Unsetenv(key)
			}
		}
	}()

	t.Run("default configuration", func(t *testing.T) {
		config, err := Load()
		require.NoError(t, err)
		
		// Check defaults
		assert.Equal(t, "localhost", config.Server.Host)
		assert.Equal(t, "8080", config.Server.Port)
		assert.Equal(t, "http://localhost:8080", config.Server.BaseURL)
		assert.Equal(t, "development", config.App.Environment)
		assert.Equal(t, "info", config.App.LogLevel)
		assert.True(t, config.App.Debug)
		
		// Check database defaults
		assert.Contains(t, config.Database.URL, "postgres://")
		assert.Equal(t, 25, config.Database.MaxConnections)
		assert.Equal(t, 5, config.Database.MinConnections)
		
		// Check Snowflake defaults
		assert.GreaterOrEqual(t, config.Snowflake.MachineID, int64(0))
		assert.LessOrEqual(t, config.Snowflake.MachineID, int64(1023))
	})

	t.Run("custom configuration", func(t *testing.T) {
		// Set custom environment variables
		os.Setenv("HOST", "0.0.0.0")
		os.Setenv("PORT", "3000")
		os.Setenv("BASE_URL", "https://short.ly")
		os.Setenv("DATABASE_URL", "postgres://user:pass@db:5432/shortener?sslmode=require")
		os.Setenv("MACHINE_ID", "42")
		os.Setenv("ENV", "production")
		os.Setenv("LOG_LEVEL", "error")
		os.Setenv("DB_MAX_CONNECTIONS", "50")
		os.Setenv("DB_MIN_CONNECTIONS", "10")
		
		config, err := Load()
		require.NoError(t, err)
		
		// Check custom values
		assert.Equal(t, "0.0.0.0", config.Server.Host)
		assert.Equal(t, "3000", config.Server.Port)
		assert.Equal(t, "https://short.ly", config.Server.BaseURL)
		assert.Equal(t, "postgres://user:pass@db:5432/shortener?sslmode=require", config.Database.URL)
		assert.Equal(t, int64(42), config.Snowflake.MachineID)
		assert.Equal(t, "production", config.App.Environment)
		assert.Equal(t, "error", config.App.LogLevel)
		assert.False(t, config.App.Debug) // Should be false in production
		assert.Equal(t, 50, config.Database.MaxConnections)
		assert.Equal(t, 10, config.Database.MinConnections)
	})

	t.Run("invalid machine ID", func(t *testing.T) {
		os.Setenv("MACHINE_ID", "1024") // Out of range
		
		_, err := Load()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "machine ID must be between 0 and 1023")
	})

	t.Run("invalid port", func(t *testing.T) {
		// Clean all environment first
		for _, key := range envVars {
			os.Unsetenv(key)
		}
		
		os.Setenv("PORT", "invalid")
		
		_, err := Load()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid server port")
	})

	t.Run("invalid environment", func(t *testing.T) {
		// Clean all environment first
		for _, key := range envVars {
			os.Unsetenv(key)
		}
		
		os.Setenv("ENV", "invalid")
		
		_, err := Load()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid environment")
	})

	t.Run("invalid log level", func(t *testing.T) {
		// Clean all environment first
		for _, key := range envVars {
			os.Unsetenv(key)
		}
		
		os.Setenv("LOG_LEVEL", "invalid")
		
		_, err := Load()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid log level")
	})
}

func TestServerConfig(t *testing.T) {
	t.Run("timeout parsing", func(t *testing.T) {
		// Clean environment
		os.Unsetenv("SERVER_READ_TIMEOUT")
		os.Unsetenv("SERVER_WRITE_TIMEOUT")
		os.Unsetenv("SERVER_IDLE_TIMEOUT")
		
		config, err := Load()
		require.NoError(t, err)
		
		assert.Equal(t, 30*time.Second, config.Server.ReadTimeout)
		assert.Equal(t, 30*time.Second, config.Server.WriteTimeout)
		assert.Equal(t, 120*time.Second, config.Server.IdleTimeout)
	})

	t.Run("custom timeouts", func(t *testing.T) {
		os.Setenv("SERVER_READ_TIMEOUT", "10s")
		os.Setenv("SERVER_WRITE_TIMEOUT", "15s")
		os.Setenv("SERVER_IDLE_TIMEOUT", "60s")
		
		defer func() {
			os.Unsetenv("SERVER_READ_TIMEOUT")
			os.Unsetenv("SERVER_WRITE_TIMEOUT")
			os.Unsetenv("SERVER_IDLE_TIMEOUT")
		}()
		
		config, err := Load()
		require.NoError(t, err)
		
		assert.Equal(t, 10*time.Second, config.Server.ReadTimeout)
		assert.Equal(t, 15*time.Second, config.Server.WriteTimeout)
		assert.Equal(t, 60*time.Second, config.Server.IdleTimeout)
	})
}

func TestDatabaseConfig(t *testing.T) {
	t.Run("build URL from components", func(t *testing.T) {
		// Clean DATABASE_URL to force component-based building
		os.Unsetenv("DATABASE_URL")
		os.Setenv("DB_HOST", "testhost")
		os.Setenv("DB_PORT", "5433")
		os.Setenv("DB_NAME", "testdb")
		os.Setenv("DB_USER", "testuser")
		os.Setenv("DB_PASSWORD", "testpass")
		os.Setenv("DB_SSLMODE", "require")
		
		defer func() {
			for _, key := range []string{"DB_HOST", "DB_PORT", "DB_NAME", "DB_USER", "DB_PASSWORD", "DB_SSLMODE"} {
				os.Unsetenv(key)
			}
		}()
		
		config, err := Load()
		require.NoError(t, err)
		
		expected := "postgres://testuser:testpass@testhost:5433/testdb?sslmode=require"
		assert.Equal(t, expected, config.Database.URL)
		assert.Equal(t, "testhost", config.Database.Host)
		assert.Equal(t, 5433, config.Database.Port)
		assert.Equal(t, "testdb", config.Database.Name)
	})

	t.Run("connection pool validation", func(t *testing.T) {
		os.Setenv("DB_MIN_CONNECTIONS", "10")
		os.Setenv("DB_MAX_CONNECTIONS", "5") // Invalid: min > max
		
		defer func() {
			os.Unsetenv("DB_MIN_CONNECTIONS")
			os.Unsetenv("DB_MAX_CONNECTIONS")
		}()
		
		_, err := Load()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "min connections")
		assert.Contains(t, err.Error(), "cannot exceed max connections")
	})
}

func TestSnowflakeConfig(t *testing.T) {
	t.Run("machine ID from environment", func(t *testing.T) {
		os.Setenv("MACHINE_ID", "123")
		defer os.Unsetenv("MACHINE_ID")
		
		config, err := Load()
		require.NoError(t, err)
		
		assert.Equal(t, int64(123), config.Snowflake.MachineID)
	})

	t.Run("machine ID from IP fallback", func(t *testing.T) {
		os.Unsetenv("MACHINE_ID")
		
		config, err := Load()
		require.NoError(t, err)
		
		// Should generate a valid machine ID
		assert.GreaterOrEqual(t, config.Snowflake.MachineID, int64(0))
		assert.LessOrEqual(t, config.Snowflake.MachineID, int64(1023))
	})

	t.Run("custom epoch", func(t *testing.T) {
		os.Setenv("SNOWFLAKE_EPOCH", "1609459200000") // Jan 1, 2021
		defer os.Unsetenv("SNOWFLAKE_EPOCH")
		
		config, err := Load()
		require.NoError(t, err)
		
		assert.Equal(t, int64(1609459200000), config.Snowflake.Epoch)
	})
}

func TestConfigMethods(t *testing.T) {
	config := &Config{
		Server: ServerConfig{
			Host: "localhost",
			Port: "8080",
		},
		Database: DatabaseConfig{
			URL: "postgres://user:pass@host:5432/db",
		},
		App: AppConfig{
			Environment: "production",
		},
	}

	t.Run("GetServerAddress", func(t *testing.T) {
		assert.Equal(t, "localhost:8080", config.GetServerAddress())
	})

	t.Run("GetDatabaseURL", func(t *testing.T) {
		assert.Equal(t, "postgres://user:pass@host:5432/db", config.GetDatabaseURL())
	})

	t.Run("IsProduction", func(t *testing.T) {
		assert.True(t, config.IsProduction())
		assert.False(t, config.IsDevelopment())
	})

	config.App.Environment = "development"
	t.Run("IsDevelopment", func(t *testing.T) {
		assert.False(t, config.IsProduction())
		assert.True(t, config.IsDevelopment())
	})
}