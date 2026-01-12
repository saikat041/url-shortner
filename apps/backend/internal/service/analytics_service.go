package service

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"
	"url-shortener/internal/model"
	"url-shortener/internal/repository"
)

var (
	// ErrShortCodeNotFound is returned when a short code doesn't exist
	ErrShortCodeNotFound = errors.New("short code not found")
)

// AnalyticsService handles analytics operations
type AnalyticsService struct {
	analyticsRepo repository.AnalyticsRepository
}

// NewAnalyticsService creates a new analytics service
func NewAnalyticsService(analyticsRepo repository.AnalyticsRepository) *AnalyticsService {
	return &AnalyticsService{
		analyticsRepo: analyticsRepo,
	}
}

// TimeRange represents a time range for analytics queries
type TimeRange struct {
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}

// ClickTrend represents click trends over time
type ClickTrend struct {
	Date           time.Time `json:"date"`
	ClickCount     int64     `json:"click_count"`
	UniqueVisitors int64     `json:"unique_visitors"`
}

// GeographicStats represents geographic distribution of clicks
type GeographicStats struct {
	CountryCode string  `json:"country_code"`
	ClickCount  int64   `json:"click_count"`
	Percentage  float64 `json:"percentage"`
}

// RecordClick records a click event with metadata
func (s *AnalyticsService) RecordClick(ctx context.Context, urlID int64, metadata *model.ClickMetadata) error {
	if metadata == nil {
		return errors.New("metadata cannot be nil")
	}

	// Increment click count
	if err := s.analyticsRepo.IncrementClickCount(ctx, urlID); err != nil {
		return fmt.Errorf("failed to increment click count: %w", err)
	}

	// Record detailed click event
	clickEvent := &model.ClickEvent{
		URLID:         urlID,
		ClickedAt:     metadata.Timestamp,
		UserAgent:     metadata.UserAgent,
		Referrer:      metadata.Referrer,
		UserSessionID: metadata.UserSessionID,
	}

	// Convert string IP address to net.IP if available
	if metadata.IPAddress != nil && *metadata.IPAddress != "" {
		ip := net.ParseIP(*metadata.IPAddress)
		if ip != nil {
			clickEvent.IPAddress = &ip
		}
		
		// Extract country code from IP address if available
		countryCode := s.extractCountryCode(*metadata.IPAddress)
		if countryCode != "" {
			clickEvent.CountryCode = &countryCode
		}
	}

	_, err := s.analyticsRepo.RecordClickEvent(ctx, clickEvent)
	if err != nil {
		return fmt.Errorf("failed to record click event: %w", err)
	}

	return nil
}

// GetURLAnalytics retrieves analytics for a specific short code
func (s *AnalyticsService) GetURLAnalytics(ctx context.Context, shortCode string) (*model.URLWithAnalytics, error) {
	if strings.TrimSpace(shortCode) == "" {
		return nil, errors.New("short code cannot be empty")
	}

	// Get analytics with URL information
	urlWithAnalytics, err := s.analyticsRepo.GetAnalyticsByShortCode(ctx, shortCode)
	if err != nil {
		return nil, fmt.Errorf("failed to get analytics: %w", err)
	}

	if urlWithAnalytics == nil {
		return nil, ErrShortCodeNotFound
	}

	// Get recent click events (last 10)
	clickEvents, err := s.analyticsRepo.GetClickEvents(ctx, urlWithAnalytics.URL.ID, 10)
	if err != nil {
		// Log error but don't fail the request
		fmt.Printf("Warning: failed to get click events: %v\n", err)
		clickEvents = []model.ClickEvent{}
	}

	urlWithAnalytics.RecentClicks = clickEvents

	return urlWithAnalytics, nil
}

// GetClickTrends retrieves click trends for a URL over a time range
func (s *AnalyticsService) GetClickTrends(ctx context.Context, urlID int64, timeRange *TimeRange) ([]ClickTrend, error) {
	if timeRange == nil {
		return nil, errors.New("time range cannot be nil")
	}

	// Get all click events for the URL within the time range
	clickEvents, err := s.analyticsRepo.GetClickEvents(ctx, urlID, 0) // 0 = no limit
	if err != nil {
		return nil, fmt.Errorf("failed to get click events: %w", err)
	}

	// Group clicks by date
	clicksByDate := make(map[string]int64)
	uniqueVisitorsByDate := make(map[string]map[string]bool)

	for _, event := range clickEvents {
		// Filter by time range
		if event.ClickedAt.Before(timeRange.StartDate) || event.ClickedAt.After(timeRange.EndDate) {
			continue
		}

		dateKey := event.ClickedAt.Format("2006-01-02")
		clicksByDate[dateKey]++

		// Track unique visitors by session ID
		if event.UserSessionID != nil && *event.UserSessionID != "" {
			if uniqueVisitorsByDate[dateKey] == nil {
				uniqueVisitorsByDate[dateKey] = make(map[string]bool)
			}
			uniqueVisitorsByDate[dateKey][*event.UserSessionID] = true
		}
	}

	// Convert to slice of ClickTrend
	trends := make([]ClickTrend, 0, len(clicksByDate))
	for dateStr, count := range clicksByDate {
		date, _ := time.Parse("2006-01-02", dateStr)
		uniqueCount := int64(len(uniqueVisitorsByDate[dateStr]))

		trends = append(trends, ClickTrend{
			Date:           date,
			ClickCount:     count,
			UniqueVisitors: uniqueCount,
		})
	}

	return trends, nil
}

// GetGeographicStats retrieves geographic distribution of clicks for a URL
func (s *AnalyticsService) GetGeographicStats(ctx context.Context, urlID int64) ([]GeographicStats, error) {
	// Get all click events for the URL
	clickEvents, err := s.analyticsRepo.GetClickEvents(ctx, urlID, 0) // 0 = no limit
	if err != nil {
		return nil, fmt.Errorf("failed to get click events: %w", err)
	}

	// Count clicks by country
	clicksByCountry := make(map[string]int64)
	totalClicks := int64(0)

	for _, event := range clickEvents {
		if event.CountryCode != nil && *event.CountryCode != "" {
			clicksByCountry[*event.CountryCode]++
			totalClicks++
		}
	}

	// Convert to slice of GeographicStats with percentages
	stats := make([]GeographicStats, 0, len(clicksByCountry))
	for countryCode, count := range clicksByCountry {
		percentage := 0.0
		if totalClicks > 0 {
			percentage = float64(count) / float64(totalClicks) * 100.0
		}

		stats = append(stats, GeographicStats{
			CountryCode: countryCode,
			ClickCount:  count,
			Percentage:  percentage,
		})
	}

	return stats, nil
}

// extractCountryCode extracts country code from IP address
// This is a placeholder implementation - in production, use a GeoIP library
func (s *AnalyticsService) extractCountryCode(ipAddress string) string {
	// Placeholder: In production, use a GeoIP database like MaxMind GeoIP2
	// For now, return empty string
	// Example with a real library:
	// db, _ := geoip2.Open("GeoLite2-Country.mmdb")
	// record, _ := db.Country(net.ParseIP(ipAddress))
	// return record.Country.IsoCode
	return ""
}
