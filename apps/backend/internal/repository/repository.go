package repository

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NewRepositories creates and initializes all repository instances
func NewRepositories(db *pgxpool.Pool) *Repositories {
	return &Repositories{
		URL:       NewPostgreSQLURLRepository(db),
		Analytics: NewPostgreSQLAnalyticsRepository(db),
		DB:        db,
	}
}

// NewDatabasePool creates a new PostgreSQL connection pool
func NewDatabasePool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database URL: %w", err)
	}

	// Configure connection pool settings
	config.MaxConns = 30
	config.MinConns = 5
	config.MaxConnLifetime = 0 // No maximum lifetime
	config.MaxConnIdleTime = 0 // No maximum idle time

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Test the connection
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return pool, nil
}

// Close closes all repository connections
func (r *Repositories) Close() {
	if r.DB != nil {
		r.DB.Close()
	}
}