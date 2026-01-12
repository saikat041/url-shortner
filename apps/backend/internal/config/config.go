package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all configuration for the URL shortener application
type Config struct {
	Server    ServerConfig
	Database  DatabaseConfig
	Snowflake SnowflakeConfig
	App       AppConfig
}

// ServerConfig holds HTTP server configuration
type ServerConfig struct {
	Host         string
	Port         string
	BaseURL      string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

// DatabaseConfig holds PostgreSQL database configuration
type DatabaseConfig struct {
	URL             string
	Host            string
	Port            int
	Name            string
	User            string
	Password        string
	SSLMode         string
	MaxConnections  int
	MinConnections  int
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
}

// SnowflakeConfig holds Snowflake ID generator configuration
type SnowflakeConfig struct {
	MachineID int64
	Epoch     int64 // Custom epoch timestamp in milliseconds
}

// AppConfig holds general application configuration
type AppConfig struct {
	Environment string
	LogLevel    string
	Debug       bool
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	// Try to load .env file (ignore error if file doesn't exist)
	_ = godotenv.Load()

	config := &Config{}

	// Load server configuration
	if err := loadServerConfig(&config.Server); err != nil {
		return nil, fmt.Errorf("failed to load server config: %w", err)
	}

	// Load database configuration
	if err := loadDatabaseConfig(&config.Database); err != nil {
		return nil, fmt.Errorf("failed to load database config: %w", err)
	}

	// Load Snowflake configuration
	if err := loadSnowflakeConfig(&config.Snowflake); err != nil {
		return nil, fmt.Errorf("failed to load Snowflake config: %w", err)
	}

	// Load app configuration
	if err := loadAppConfig(&config.App); err != nil {
		return nil, fmt.Errorf("failed to load app config: %w", err)
	}

	// Validate configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return config, nil
}

// loadServerConfig loads server-related configuration
func loadServerConfig(config *ServerConfig) error {
	config.Host = getEnvWithDefault("HOST", "localhost")
	config.Port = getEnvWithDefault("PORT", "8080")
	config.BaseURL = getEnvWithDefault("BASE_URL", fmt.Sprintf("http://%s:%s", config.Host, config.Port))

	// Parse timeout configurations
	readTimeout, err := parseDurationWithDefault("SERVER_READ_TIMEOUT", "30s")
	if err != nil {
		return fmt.Errorf("invalid SERVER_READ_TIMEOUT: %w", err)
	}
	config.ReadTimeout = readTimeout

	writeTimeout, err := parseDurationWithDefault("SERVER_WRITE_TIMEOUT", "30s")
	if err != nil {
		return fmt.Errorf("invalid SERVER_WRITE_TIMEOUT: %w", err)
	}
	config.WriteTimeout = writeTimeout

	idleTimeout, err := parseDurationWithDefault("SERVER_IDLE_TIMEOUT", "120s")
	if err != nil {
		return fmt.Errorf("invalid SERVER_IDLE_TIMEOUT: %w", err)
	}
	config.IdleTimeout = idleTimeout

	return nil
}

// loadDatabaseConfig loads database-related configuration
func loadDatabaseConfig(config *DatabaseConfig) error {
	// Check for DATABASE_URL first (takes precedence)
	config.URL = os.Getenv("DATABASE_URL")
	
	if config.URL == "" {
		// Build URL from individual components
		config.Host = getEnvWithDefault("DB_HOST", "localhost")
		config.Name = getEnvWithDefault("DB_NAME", "url_shortener")
		config.User = getEnvWithDefault("DB_USER", "postgres")
		config.Password = getEnvWithDefault("DB_PASSWORD", "postgres")
		config.SSLMode = getEnvWithDefault("DB_SSLMODE", "disable")

		port, err := parseIntWithDefault("DB_PORT", 5432)
		if err != nil {
			return fmt.Errorf("invalid DB_PORT: %w", err)
		}
		config.Port = port

		// Build DATABASE_URL from components
		config.URL = fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
			config.User, config.Password, config.Host, config.Port, config.Name, config.SSLMode)
	} else {
		// Parse individual components from URL for validation
		if err := parseDatabaseURL(config); err != nil {
			return fmt.Errorf("failed to parse DATABASE_URL: %w", err)
		}
	}

	// Connection pool settings
	maxConn, err := parseIntWithDefault("DB_MAX_CONNECTIONS", 25)
	if err != nil {
		return fmt.Errorf("invalid DB_MAX_CONNECTIONS: %w", err)
	}
	config.MaxConnections = maxConn

	minConn, err := parseIntWithDefault("DB_MIN_CONNECTIONS", 5)
	if err != nil {
		return fmt.Errorf("invalid DB_MIN_CONNECTIONS: %w", err)
	}
	config.MinConnections = minConn

	maxLifetime, err := parseDurationWithDefault("DB_MAX_CONN_LIFETIME", "1h")
	if err != nil {
		return fmt.Errorf("invalid DB_MAX_CONN_LIFETIME: %w", err)
	}
	config.MaxConnLifetime = maxLifetime

	maxIdleTime, err := parseDurationWithDefault("DB_MAX_CONN_IDLE_TIME", "30m")
	if err != nil {
		return fmt.Errorf("invalid DB_MAX_CONN_IDLE_TIME: %w", err)
	}
	config.MaxConnIdleTime = maxIdleTime

	return nil
}

// loadSnowflakeConfig loads Snowflake ID generator configuration
func loadSnowflakeConfig(config *SnowflakeConfig) error {
	// Machine ID assignment strategies
	machineIDStr := os.Getenv("MACHINE_ID")
	if machineIDStr != "" {
		// Strategy 1: Explicit environment variable
		machineID, err := strconv.ParseInt(machineIDStr, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid MACHINE_ID: %w", err)
		}
		config.MachineID = machineID
	} else {
		// Strategy 2: Generate from IP address hash
		machineID, err := generateMachineIDFromIP()
		if err != nil {
			return fmt.Errorf("failed to generate machine ID from IP: %w", err)
		}
		config.MachineID = machineID
	}

	// Validate machine ID range (10 bits = 0-1023)
	if config.MachineID < 0 || config.MachineID > 1023 {
		return fmt.Errorf("machine ID must be between 0 and 1023, got %d", config.MachineID)
	}

	// Custom epoch (default: Jan 1, 2022 00:00:00 UTC)
	epoch, err := parseIntWithDefault("SNOWFLAKE_EPOCH", 1640995200000)
	if err != nil {
		return fmt.Errorf("invalid SNOWFLAKE_EPOCH: %w", err)
	}
	config.Epoch = int64(epoch)

	return nil
}

// loadAppConfig loads general application configuration
func loadAppConfig(config *AppConfig) error {
	config.Environment = getEnvWithDefault("ENV", "development")
	config.LogLevel = getEnvWithDefault("LOG_LEVEL", "info")
	
	// Set debug mode based on environment
	config.Debug = config.Environment == "development"
	
	// Override debug mode if explicitly set
	if debugStr := os.Getenv("DEBUG"); debugStr != "" {
		debug, err := strconv.ParseBool(debugStr)
		if err != nil {
			return fmt.Errorf("invalid DEBUG value: %w", err)
		}
		config.Debug = debug
	}

	return nil
}

// Validate validates the entire configuration
func (c *Config) Validate() error {
	// Validate server configuration
	if c.Server.Port == "" {
		return fmt.Errorf("server port cannot be empty")
	}
	
	if _, err := strconv.Atoi(c.Server.Port); err != nil {
		return fmt.Errorf("invalid server port: %s", c.Server.Port)
	}

	// Validate database configuration
	if c.Database.URL == "" {
		return fmt.Errorf("database URL cannot be empty")
	}

	if c.Database.MaxConnections <= 0 {
		return fmt.Errorf("max connections must be positive, got %d", c.Database.MaxConnections)
	}

	if c.Database.MinConnections < 0 {
		return fmt.Errorf("min connections cannot be negative, got %d", c.Database.MinConnections)
	}

	if c.Database.MinConnections > c.Database.MaxConnections {
		return fmt.Errorf("min connections (%d) cannot exceed max connections (%d)", 
			c.Database.MinConnections, c.Database.MaxConnections)
	}

	// Validate Snowflake configuration
	if c.Snowflake.MachineID < 0 || c.Snowflake.MachineID > 1023 {
		return fmt.Errorf("machine ID must be between 0 and 1023, got %d", c.Snowflake.MachineID)
	}

	// Validate app configuration
	validEnvs := map[string]bool{
		"development": true,
		"staging":     true,
		"production":  true,
		"test":        true,
	}
	if !validEnvs[c.App.Environment] {
		return fmt.Errorf("invalid environment: %s (must be development, staging, production, or test)", c.App.Environment)
	}

	validLogLevels := map[string]bool{
		"debug": true,
		"info":  true,
		"warn":  true,
		"error": true,
	}
	if !validLogLevels[c.App.LogLevel] {
		return fmt.Errorf("invalid log level: %s (must be debug, info, warn, or error)", c.App.LogLevel)
	}

	return nil
}

// GetDatabaseURL returns the complete database URL
func (c *Config) GetDatabaseURL() string {
	return c.Database.URL
}

// GetServerAddress returns the server address in host:port format
func (c *Config) GetServerAddress() string {
	return c.Server.Host + ":" + c.Server.Port
}

// IsProduction returns true if running in production environment
func (c *Config) IsProduction() bool {
	return c.App.Environment == "production"
}

// IsDevelopment returns true if running in development environment
func (c *Config) IsDevelopment() bool {
	return c.App.Environment == "development"
}

// Helper functions

// getEnvWithDefault returns environment variable value or default if not set
func getEnvWithDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// parseIntWithDefault parses integer from environment variable or returns default
func parseIntWithDefault(key string, defaultValue int) (int, error) {
	if value := os.Getenv(key); value != "" {
		return strconv.Atoi(value)
	}
	return defaultValue, nil
}

// parseDurationWithDefault parses duration from environment variable or returns default
func parseDurationWithDefault(key, defaultValue string) (time.Duration, error) {
	value := getEnvWithDefault(key, defaultValue)
	return time.ParseDuration(value)
}

// generateMachineIDFromIP generates a machine ID from the local IP address
func generateMachineIDFromIP() (int64, error) {
	// Get local IP address
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		// Fallback to localhost if can't determine IP
		return 1, nil
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)
	ip := localAddr.IP.To4()
	if ip == nil {
		// Fallback for IPv6 or other cases
		return 1, nil
	}

	// Hash IP address to machine ID (0-1023)
	hash := int64(ip[0]) + int64(ip[1]) + int64(ip[2]) + int64(ip[3])
	return hash % 1024, nil
}

// parseDatabaseURL extracts components from DATABASE_URL for validation
func parseDatabaseURL(config *DatabaseConfig) error {
	// This is a simplified parser - in production you might want to use url.Parse
	// For now, we'll just validate that the URL is not empty and looks reasonable
	if !strings.HasPrefix(config.URL, "postgres://") && !strings.HasPrefix(config.URL, "postgresql://") {
		return fmt.Errorf("DATABASE_URL must start with postgres:// or postgresql://")
	}
	return nil
}