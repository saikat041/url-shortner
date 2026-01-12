package repository

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"url-shortener/internal/model"
)

// URLRepository defines the interface for URL data operations
type URLRepository interface {
	Save(ctx context.Context, urlMapping *model.URLMapping) (*model.URLMapping, error)
	FindByShortCode(ctx context.Context, shortCode string) (*model.URLMapping, error)
	FindByLongURL(ctx context.Context, longURL string) (*model.URLMapping, error)
}

// AnalyticsRepository defines the interface for analytics data operations
type AnalyticsRepository interface {
	CreateAnalyticsRecord(ctx context.Context, urlID int64) (*model.URLAnalytics, error)
	IncrementClickCount(ctx context.Context, urlID int64) error
	RecordClickEvent(ctx context.Context, clickEvent *model.ClickEvent) (*model.ClickEvent, error)
	GetAnalytics(ctx context.Context, urlID int64) (*model.URLAnalytics, error)
	GetClickEvents(ctx context.Context, urlID int64, limit int) ([]model.ClickEvent, error)
	GetAnalyticsByShortCode(ctx context.Context, shortCode string) (*model.URLWithAnalytics, error)
}

// Repositories holds all repository instances
type Repositories struct {
	URL       URLRepository
	Analytics AnalyticsRepository
	DB        *pgxpool.Pool
}