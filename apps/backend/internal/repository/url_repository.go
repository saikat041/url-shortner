package repository

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"url-shortener/internal/model"
)

// PostgreSQLURLRepository implements URLRepository using PostgreSQL
type PostgreSQLURLRepository struct {
	db *pgxpool.Pool
}

// NewPostgreSQLURLRepository creates a new PostgreSQL URL repository
func NewPostgreSQLURLRepository(db *pgxpool.Pool) URLRepository {
	return &PostgreSQLURLRepository{
		db: db,
	}
}

// Save stores a URL mapping in the database
func (r *PostgreSQLURLRepository) Save(ctx context.Context, urlMapping *model.URLMapping) (*model.URLMapping, error) {
	if urlMapping == nil {
		return nil, errors.New("urlMapping cannot be nil")
	}

	query := `
		INSERT INTO urls (id, short_code, long_url, machine_id)
		VALUES ($1, $2, $3, $4)
		RETURNING id, short_code, long_url, created_at, machine_id`

	var saved model.URLMapping
	err := r.db.QueryRow(ctx, query, 
		urlMapping.ID, 
		urlMapping.ShortCode, 
		urlMapping.LongURL, 
		urlMapping.MachineID,
	).Scan(
		&saved.ID,
		&saved.ShortCode,
		&saved.LongURL,
		&saved.CreatedAt,
		&saved.MachineID,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to save URL mapping: %w", err)
	}

	return &saved, nil
}

// FindByShortCode retrieves a URL mapping by its short code
func (r *PostgreSQLURLRepository) FindByShortCode(ctx context.Context, shortCode string) (*model.URLMapping, error) {
	if shortCode == "" {
		return nil, errors.New("shortCode cannot be empty")
	}

	query := `
		SELECT id, short_code, long_url, created_at, machine_id
		FROM urls
		WHERE short_code = $1`

	var urlMapping model.URLMapping
	err := r.db.QueryRow(ctx, query, shortCode).Scan(
		&urlMapping.ID,
		&urlMapping.ShortCode,
		&urlMapping.LongURL,
		&urlMapping.CreatedAt,
		&urlMapping.MachineID,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // Not found, return nil without error
		}
		return nil, fmt.Errorf("failed to find URL by short code: %w", err)
	}

	return &urlMapping, nil
}

// FindByLongURL retrieves a URL mapping by its long URL
func (r *PostgreSQLURLRepository) FindByLongURL(ctx context.Context, longURL string) (*model.URLMapping, error) {
	if longURL == "" {
		return nil, errors.New("longURL cannot be empty")
	}

	query := `
		SELECT id, short_code, long_url, created_at, machine_id
		FROM urls
		WHERE long_url = $1
		ORDER BY created_at DESC
		LIMIT 1`

	var urlMapping model.URLMapping
	err := r.db.QueryRow(ctx, query, longURL).Scan(
		&urlMapping.ID,
		&urlMapping.ShortCode,
		&urlMapping.LongURL,
		&urlMapping.CreatedAt,
		&urlMapping.MachineID,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // Not found, return nil without error
		}
		return nil, fmt.Errorf("failed to find URL by long URL: %w", err)
	}

	return &urlMapping, nil
}