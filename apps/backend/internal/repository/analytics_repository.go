package repository

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
	"url-shortener/internal/model"
)

// PostgreSQLAnalyticsRepository implements AnalyticsRepository using PostgreSQL
type PostgreSQLAnalyticsRepository struct {
	db *pgxpool.Pool
}

// NewPostgreSQLAnalyticsRepository creates a new PostgreSQL analytics repository
func NewPostgreSQLAnalyticsRepository(db *pgxpool.Pool) AnalyticsRepository {
	return &PostgreSQLAnalyticsRepository{
		db: db,
	}
}

// CreateAnalyticsRecord creates a new analytics record for a URL
func (r *PostgreSQLAnalyticsRepository) CreateAnalyticsRecord(ctx context.Context, urlID int64) (*model.URLAnalytics, error) {
	if urlID <= 0 {
		return nil, errors.New("urlID must be positive")
	}

	query := `
		INSERT INTO url_analytics (url_id, click_count, total_unique_visitors)
		VALUES ($1, 0, 0)
		RETURNING url_id, click_count, first_accessed_at, last_accessed_at, 
		          total_unique_visitors, created_at, updated_at`

	var analytics model.URLAnalytics
	err := r.db.QueryRow(ctx, query, urlID).Scan(
		&analytics.URLID,
		&analytics.ClickCount,
		&analytics.FirstAccessedAt,
		&analytics.LastAccessedAt,
		&analytics.TotalUniqueVisitors,
		&analytics.CreatedAt,
		&analytics.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create analytics record: %w", err)
	}

	return &analytics, nil
}

// IncrementClickCount increments the click count for a URL and updates timestamps
func (r *PostgreSQLAnalyticsRepository) IncrementClickCount(ctx context.Context, urlID int64) error {
	if urlID <= 0 {
		return errors.New("urlID must be positive")
	}

	now := time.Now()
	
	query := `
		UPDATE url_analytics 
		SET click_count = click_count + 1,
		    last_accessed_at = $2,
		    first_accessed_at = COALESCE(first_accessed_at, $2),
		    updated_at = $2
		WHERE url_id = $1`

	result, err := r.db.Exec(ctx, query, urlID, now)
	if err != nil {
		return fmt.Errorf("failed to increment click count: %w", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("no analytics record found for URL ID %d", urlID)
	}

	return nil
}

// RecordClickEvent records a detailed click event
func (r *PostgreSQLAnalyticsRepository) RecordClickEvent(ctx context.Context, clickEvent *model.ClickEvent) (*model.ClickEvent, error) {
	if clickEvent == nil {
		return nil, errors.New("clickEvent cannot be nil")
	}
	if clickEvent.URLID <= 0 {
		return nil, errors.New("clickEvent.URLID must be positive")
	}

	query := `
		INSERT INTO click_events (url_id, clicked_at, user_agent, ip_address, referrer, country_code, user_session_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, url_id, clicked_at, user_agent, ip_address, referrer, country_code, user_session_id`

	var saved model.ClickEvent
	err := r.db.QueryRow(ctx, query,
		clickEvent.URLID,
		clickEvent.ClickedAt,
		clickEvent.UserAgent,
		clickEvent.IPAddress,
		clickEvent.Referrer,
		clickEvent.CountryCode,
		clickEvent.UserSessionID,
	).Scan(
		&saved.ID,
		&saved.URLID,
		&saved.ClickedAt,
		&saved.UserAgent,
		&saved.IPAddress,
		&saved.Referrer,
		&saved.CountryCode,
		&saved.UserSessionID,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to record click event: %w", err)
	}

	return &saved, nil
}

// GetAnalytics retrieves analytics data for a URL
func (r *PostgreSQLAnalyticsRepository) GetAnalytics(ctx context.Context, urlID int64) (*model.URLAnalytics, error) {
	if urlID <= 0 {
		return nil, errors.New("urlID must be positive")
	}

	query := `
		SELECT url_id, click_count, first_accessed_at, last_accessed_at, 
		       total_unique_visitors, created_at, updated_at
		FROM url_analytics
		WHERE url_id = $1`

	var analytics model.URLAnalytics
	err := r.db.QueryRow(ctx, query, urlID).Scan(
		&analytics.URLID,
		&analytics.ClickCount,
		&analytics.FirstAccessedAt,
		&analytics.LastAccessedAt,
		&analytics.TotalUniqueVisitors,
		&analytics.CreatedAt,
		&analytics.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // Not found, return nil without error
		}
		return nil, fmt.Errorf("failed to get analytics: %w", err)
	}

	return &analytics, nil
}

// GetClickEvents retrieves recent click events for a URL
func (r *PostgreSQLAnalyticsRepository) GetClickEvents(ctx context.Context, urlID int64, limit int) ([]model.ClickEvent, error) {
	if urlID <= 0 {
		return nil, errors.New("urlID must be positive")
	}
	if limit <= 0 {
		limit = 100 // Default limit
	}

	query := `
		SELECT id, url_id, clicked_at, user_agent, ip_address, referrer, country_code, user_session_id
		FROM click_events
		WHERE url_id = $1
		ORDER BY clicked_at DESC
		LIMIT $2`

	rows, err := r.db.Query(ctx, query, urlID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query click events: %w", err)
	}
	defer rows.Close()

	var events []model.ClickEvent
	for rows.Next() {
		var event model.ClickEvent
		err := rows.Scan(
			&event.ID,
			&event.URLID,
			&event.ClickedAt,
			&event.UserAgent,
			&event.IPAddress,
			&event.Referrer,
			&event.CountryCode,
			&event.UserSessionID,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan click event: %w", err)
		}
		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating click events: %w", err)
	}

	return events, nil
}

// GetAnalyticsByShortCode retrieves complete analytics data by short code
func (r *PostgreSQLAnalyticsRepository) GetAnalyticsByShortCode(ctx context.Context, shortCode string) (*model.URLWithAnalytics, error) {
	if shortCode == "" {
		return nil, errors.New("shortCode cannot be empty")
	}

	// Query to get URL and analytics data in one go
	query := `
		SELECT u.id, u.short_code, u.long_url, u.created_at, u.machine_id,
		       a.url_id, a.click_count, a.first_accessed_at, a.last_accessed_at,
		       a.total_unique_visitors, a.created_at, a.updated_at
		FROM urls u
		LEFT JOIN url_analytics a ON u.id = a.url_id
		WHERE u.short_code = $1`

	var result model.URLWithAnalytics
	var analyticsURLID *int64
	
	err := r.db.QueryRow(ctx, query, shortCode).Scan(
		&result.URL.ID,
		&result.URL.ShortCode,
		&result.URL.LongURL,
		&result.URL.CreatedAt,
		&result.URL.MachineID,
		&analyticsURLID,
		&result.Analytics.ClickCount,
		&result.Analytics.FirstAccessedAt,
		&result.Analytics.LastAccessedAt,
		&result.Analytics.TotalUniqueVisitors,
		&result.Analytics.CreatedAt,
		&result.Analytics.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // Not found, return nil without error
		}
		return nil, fmt.Errorf("failed to get analytics by short code: %w", err)
	}

	// If analytics record exists, set the URL ID
	if analyticsURLID != nil {
		result.Analytics.URLID = *analyticsURLID
		
		// Get recent click events (limit to 10 for performance)
		events, err := r.GetClickEvents(ctx, result.URL.ID, 10)
		if err != nil {
			// Log error but don't fail the entire request
			// In a real application, you'd use a proper logger here
			fmt.Printf("Warning: failed to get click events for URL %d: %v\n", result.URL.ID, err)
		} else {
			result.RecentClicks = events
		}
	}

	return &result, nil
}