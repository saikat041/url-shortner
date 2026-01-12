package app

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"url-shortener/internal/config"
	"url-shortener/internal/repository"
	"url-shortener/internal/service"
	"url-shortener/pkg/snowflake"
)

// Container holds all application dependencies and provides dependency injection
type Container struct {
	config           *config.Config
	dbPool           *pgxpool.Pool
	generator        *snowflake.Generator
	urlRepo          repository.URLRepository
	analyticsRepo    repository.AnalyticsRepository
	urlService       *service.URLService
	analyticsService *service.AnalyticsService
}

// NewContainer creates a new dependency injection container
func NewContainer(cfg *config.Config) (*Container, error) {
	container := &Container{
		config: cfg,
	}

	// Initialize dependencies in order
	if err := container.initDatabase(); err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	if err := container.initGenerator(); err != nil {
		container.Close() // Clean up database if generator fails
		return nil, fmt.Errorf("failed to initialize generator: %w", err)
	}

	if err := container.initRepositories(); err != nil {
		container.Close()
		return nil, fmt.Errorf("failed to initialize repositories: %w", err)
	}

	if err := container.initServices(); err != nil {
		container.Close()
		return nil, fmt.Errorf("failed to initialize services: %w", err)
	}

	return container, nil
}

// initDatabase initializes the database connection pool
func (c *Container) initDatabase() error {
	ctx := context.Background()
	
	poolConfig, err := pgxpool.ParseConfig(c.config.GetDatabaseURL())
	if err != nil {
		return fmt.Errorf("failed to parse database URL: %w", err)
	}

	// Configure connection pool settings
	poolConfig.MaxConns = int32(c.config.Database.MaxConnections)
	poolConfig.MinConns = int32(c.config.Database.MinConnections)
	poolConfig.MaxConnLifetime = c.config.Database.MaxConnLifetime
	poolConfig.MaxConnIdleTime = c.config.Database.MaxConnIdleTime

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Test connection
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return fmt.Errorf("failed to ping database: %w", err)
	}

	c.dbPool = pool
	return nil
}

// initGenerator initializes the Snowflake ID generator
func (c *Container) initGenerator() error {
	generator, err := snowflake.New(c.config.Snowflake.MachineID)
	if err != nil {
		return fmt.Errorf("failed to create Snowflake generator: %w", err)
	}

	c.generator = generator
	return nil
}

// initRepositories initializes all repository implementations
func (c *Container) initRepositories() error {
	c.urlRepo = repository.NewPostgreSQLURLRepository(c.dbPool)
	c.analyticsRepo = repository.NewPostgreSQLAnalyticsRepository(c.dbPool)
	return nil
}

// initServices initializes all service implementations with dependency injection
func (c *Container) initServices() error {
	c.urlService = service.NewURLService(
		c.urlRepo,
		c.analyticsRepo,
		c.generator,
		c.config.Server.BaseURL,
	)

	c.analyticsService = service.NewAnalyticsService(c.analyticsRepo)
	return nil
}

// GetConfig returns the application configuration
func (c *Container) GetConfig() *config.Config {
	return c.config
}

// GetDBPool returns the database connection pool
func (c *Container) GetDBPool() *pgxpool.Pool {
	return c.dbPool
}

// GetGenerator returns the Snowflake ID generator
func (c *Container) GetGenerator() *snowflake.Generator {
	return c.generator
}

// GetURLRepository returns the URL repository
func (c *Container) GetURLRepository() repository.URLRepository {
	return c.urlRepo
}

// GetAnalyticsRepository returns the analytics repository
func (c *Container) GetAnalyticsRepository() repository.AnalyticsRepository {
	return c.analyticsRepo
}

// GetURLService returns the URL service
func (c *Container) GetURLService() *service.URLService {
	return c.urlService
}

// GetAnalyticsService returns the analytics service
func (c *Container) GetAnalyticsService() *service.AnalyticsService {
	return c.analyticsService
}

// HealthCheck performs a health check on all components
func (c *Container) HealthCheck(ctx context.Context) error {
	// Check database connection
	if err := c.dbPool.Ping(ctx); err != nil {
		return fmt.Errorf("database health check failed: %w", err)
	}

	// Check Snowflake generator (generate a test ID)
	if _, err := c.generator.Generate(); err != nil {
		return fmt.Errorf("generator health check failed: %w", err)
	}

	return nil
}

// Close gracefully closes all resources
func (c *Container) Close() error {
	if c.dbPool != nil {
		c.dbPool.Close()
	}
	return nil
}