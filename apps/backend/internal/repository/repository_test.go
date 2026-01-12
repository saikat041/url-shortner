package repository

import (
	"context"
	"net"
	"testing"
	"time"
	"url-shortener/internal/model"
)

// TestRepositoryInterfaces validates that our repository implementations
// satisfy the expected interfaces
func TestRepositoryInterfaces(t *testing.T) {
	// This test ensures our implementations satisfy the interfaces
	// without requiring a database connection
	
	// Test that PostgreSQLURLRepository implements URLRepository
	var _ URLRepository = (*PostgreSQLURLRepository)(nil)
	
	// Test that PostgreSQLAnalyticsRepository implements AnalyticsRepository
	var _ AnalyticsRepository = (*PostgreSQLAnalyticsRepository)(nil)
	
	t.Log("All repository interfaces are correctly implemented")
}

// TestURLMappingModel validates the URLMapping model structure
func TestURLMappingModel(t *testing.T) {
	now := time.Now()
	
	urlMapping := &model.URLMapping{
		ID:        123456789,
		ShortCode: "abc123",
		LongURL:   "https://example.com/very/long/url",
		CreatedAt: now,
		MachineID: 1,
	}
	
	// Validate all fields are set correctly
	if urlMapping.ID != 123456789 {
		t.Errorf("Expected ID to be 123456789, got %d", urlMapping.ID)
	}
	
	if urlMapping.ShortCode != "abc123" {
		t.Errorf("Expected ShortCode to be 'abc123', got %s", urlMapping.ShortCode)
	}
	
	if urlMapping.LongURL != "https://example.com/very/long/url" {
		t.Errorf("Expected LongURL to be 'https://example.com/very/long/url', got %s", urlMapping.LongURL)
	}
	
	if urlMapping.MachineID != 1 {
		t.Errorf("Expected MachineID to be 1, got %d", urlMapping.MachineID)
	}
	
	t.Log("URLMapping model structure is valid")
}

// TestURLAnalyticsModel validates the URLAnalytics model structure
func TestURLAnalyticsModel(t *testing.T) {
	now := time.Now()
	
	analytics := &model.URLAnalytics{
		URLID:               123456789,
		ClickCount:          42,
		FirstAccessedAt:     &now,
		LastAccessedAt:      &now,
		TotalUniqueVisitors: 10,
		CreatedAt:           now,
		UpdatedAt:           now,
	}
	
	// Validate all fields are set correctly
	if analytics.URLID != 123456789 {
		t.Errorf("Expected URLID to be 123456789, got %d", analytics.URLID)
	}
	
	if analytics.ClickCount != 42 {
		t.Errorf("Expected ClickCount to be 42, got %d", analytics.ClickCount)
	}
	
	if analytics.TotalUniqueVisitors != 10 {
		t.Errorf("Expected TotalUniqueVisitors to be 10, got %d", analytics.TotalUniqueVisitors)
	}
	
	// Test nullable fields
	if analytics.FirstAccessedAt == nil {
		t.Error("Expected FirstAccessedAt to be set")
	}
	
	if analytics.LastAccessedAt == nil {
		t.Error("Expected LastAccessedAt to be set")
	}
	
	t.Log("URLAnalytics model structure is valid")
}

// TestClickEventModel validates the ClickEvent model structure
func TestClickEventModel(t *testing.T) {
	now := time.Now()
	userAgent := "Mozilla/5.0"
	ipAddress := "192.168.1.1"
	referrer := "https://google.com"
	countryCode := "US"
	sessionID := "session-123"
	
	// Parse IP address to net.IP
	parsedIP := net.ParseIP(ipAddress)
	
	clickEvent := &model.ClickEvent{
		ID:            1,
		URLID:         123456789,
		ClickedAt:     now,
		UserAgent:     &userAgent,
		IPAddress:     &parsedIP,
		Referrer:      &referrer,
		CountryCode:   &countryCode,
		UserSessionID: &sessionID,
	}
	
	// Validate all fields are set correctly
	if clickEvent.ID != 1 {
		t.Errorf("Expected ID to be 1, got %d", clickEvent.ID)
	}
	
	if clickEvent.URLID != 123456789 {
		t.Errorf("Expected URLID to be 123456789, got %d", clickEvent.URLID)
	}
	
	// Test nullable fields
	if clickEvent.UserAgent == nil || *clickEvent.UserAgent != userAgent {
		t.Errorf("Expected UserAgent to be '%s', got %v", userAgent, clickEvent.UserAgent)
	}
	
	if clickEvent.IPAddress == nil || !clickEvent.IPAddress.Equal(parsedIP) {
		t.Errorf("Expected IPAddress to be '%s', got %v", ipAddress, clickEvent.IPAddress)
	}
	
	if clickEvent.CountryCode == nil || *clickEvent.CountryCode != countryCode {
		t.Errorf("Expected CountryCode to be '%s', got %v", countryCode, clickEvent.CountryCode)
	}
	
	t.Log("ClickEvent model structure is valid")
}

// TestURLWithAnalyticsModel validates the URLWithAnalytics composite model
func TestURLWithAnalyticsModel(t *testing.T) {
	now := time.Now()
	
	urlWithAnalytics := &model.URLWithAnalytics{
		URL: model.URLMapping{
			ID:        123456789,
			ShortCode: "abc123",
			LongURL:   "https://example.com",
			CreatedAt: now,
			MachineID: 1,
		},
		Analytics: model.URLAnalytics{
			URLID:               123456789,
			ClickCount:          5,
			FirstAccessedAt:     &now,
			LastAccessedAt:      &now,
			TotalUniqueVisitors: 3,
			CreatedAt:           now,
			UpdatedAt:           now,
		},
		RecentClicks: []model.ClickEvent{
			{
				ID:        1,
				URLID:     123456789,
				ClickedAt: now,
			},
		},
	}
	
	// Validate the composite structure
	if urlWithAnalytics.URL.ID != urlWithAnalytics.Analytics.URLID {
		t.Error("URL ID and Analytics URL ID should match")
	}
	
	if len(urlWithAnalytics.RecentClicks) != 1 {
		t.Errorf("Expected 1 recent click, got %d", len(urlWithAnalytics.RecentClicks))
	}
	
	if urlWithAnalytics.RecentClicks[0].URLID != urlWithAnalytics.URL.ID {
		t.Error("Click event URL ID should match URL ID")
	}
	
	t.Log("URLWithAnalytics composite model structure is valid")
}

// TestRepositoryInputValidation tests input validation without database
func TestRepositoryInputValidation(t *testing.T) {
	ctx := context.Background()
	
	// Create repository instances with nil database (for validation testing only)
	urlRepo := &PostgreSQLURLRepository{db: nil}
	analyticsRepo := &PostgreSQLAnalyticsRepository{db: nil}
	
	// Test URL repository input validation
	t.Run("URLRepository input validation", func(t *testing.T) {
		// Test Save with nil input
		_, err := urlRepo.Save(ctx, nil)
		if err == nil {
			t.Error("Expected error when saving nil URLMapping")
		}
		
		// Test FindByShortCode with empty input
		_, err = urlRepo.FindByShortCode(ctx, "")
		if err == nil {
			t.Error("Expected error when finding by empty short code")
		}
		
		// Test FindByLongURL with empty input
		_, err = urlRepo.FindByLongURL(ctx, "")
		if err == nil {
			t.Error("Expected error when finding by empty long URL")
		}
	})
	
	// Test Analytics repository input validation
	t.Run("AnalyticsRepository input validation", func(t *testing.T) {
		// Test CreateAnalyticsRecord with invalid URL ID
		_, err := analyticsRepo.CreateAnalyticsRecord(ctx, 0)
		if err == nil {
			t.Error("Expected error when creating analytics record with zero URL ID")
		}
		
		_, err = analyticsRepo.CreateAnalyticsRecord(ctx, -1)
		if err == nil {
			t.Error("Expected error when creating analytics record with negative URL ID")
		}
		
		// Test IncrementClickCount with invalid URL ID
		err = analyticsRepo.IncrementClickCount(ctx, 0)
		if err == nil {
			t.Error("Expected error when incrementing click count with zero URL ID")
		}
		
		// Test RecordClickEvent with nil input
		_, err = analyticsRepo.RecordClickEvent(ctx, nil)
		if err == nil {
			t.Error("Expected error when recording nil click event")
		}
		
		// Test RecordClickEvent with invalid URL ID
		_, err = analyticsRepo.RecordClickEvent(ctx, &model.ClickEvent{URLID: 0})
		if err == nil {
			t.Error("Expected error when recording click event with zero URL ID")
		}
		
		// Test GetAnalytics with invalid URL ID
		_, err = analyticsRepo.GetAnalytics(ctx, 0)
		if err == nil {
			t.Error("Expected error when getting analytics with zero URL ID")
		}
		
		// Test GetClickEvents with invalid URL ID
		_, err = analyticsRepo.GetClickEvents(ctx, 0, 10)
		if err == nil {
			t.Error("Expected error when getting click events with zero URL ID")
		}
		
		// Test GetAnalyticsByShortCode with empty input
		_, err = analyticsRepo.GetAnalyticsByShortCode(ctx, "")
		if err == nil {
			t.Error("Expected error when getting analytics by empty short code")
		}
	})
	
	t.Log("All input validation tests passed")
}

// TestDatabasePoolConfiguration tests the database pool configuration
func TestDatabasePoolConfiguration(t *testing.T) {
	// Test invalid database URL
	ctx := context.Background()
	
	_, err := NewDatabasePool(ctx, "invalid-url")
	if err == nil {
		t.Error("Expected error with invalid database URL")
	}
	
	// Test empty database URL
	_, err = NewDatabasePool(ctx, "")
	if err == nil {
		t.Error("Expected error with empty database URL")
	}
	
	t.Log("Database pool configuration validation passed")
}