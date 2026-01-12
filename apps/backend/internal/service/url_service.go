package service

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"url-shortener/internal/model"
	"url-shortener/internal/repository"
	"url-shortener/pkg/snowflake"
)

var (
	// ErrInvalidURL is returned when the provided URL is invalid
	ErrInvalidURL = errors.New("invalid URL format")
	// ErrEmptyURL is returned when the provided URL is empty
	ErrEmptyURL = errors.New("URL cannot be empty")
	// ErrURLTooLong is returned when the URL exceeds maximum length
	ErrURLTooLong = errors.New("URL exceeds maximum length")
)

const (
	// MaxURLLength is the maximum allowed length for a URL
	MaxURLLength = 2048
)

// URLService handles URL shortening operations
type URLService struct {
	urlRepo       repository.URLRepository
	analyticsRepo repository.AnalyticsRepository
	generator     *snowflake.Generator
	baseURL       string
}

// NewURLService creates a new URL service
func NewURLService(
	urlRepo repository.URLRepository,
	analyticsRepo repository.AnalyticsRepository,
	generator *snowflake.Generator,
	baseURL string,
) *URLService {
	return &URLService{
		urlRepo:       urlRepo,
		analyticsRepo: analyticsRepo,
		generator:     generator,
		baseURL:       baseURL,
	}
}

// ShortenResult represents the result of a URL shortening operation
type ShortenResult struct {
	ShortCode string    `json:"short_code"`
	ShortURL  string    `json:"short_url"`
	LongURL   string    `json:"long_url"`
	CreatedAt string    `json:"created_at"`
}

// ShortenURL creates a shortened URL for the given long URL
// It validates the URL, checks for duplicates (idempotency), and generates a new short code if needed
func (s *URLService) ShortenURL(ctx context.Context, longURL string) (*ShortenResult, error) {
	// Validate the URL
	if err := s.validateURL(longURL); err != nil {
		return nil, err
	}

	// Check if this URL has already been shortened (idempotency)
	existing, err := s.urlRepo.FindByLongURL(ctx, longURL)
	if err != nil {
		return nil, fmt.Errorf("failed to check for existing URL: %w", err)
	}

	// If URL already exists, return the existing short code
	if existing != nil {
		return &ShortenResult{
			ShortCode: existing.ShortCode,
			ShortURL:  s.buildShortURL(existing.ShortCode),
			LongURL:   existing.LongURL,
			CreatedAt: existing.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}, nil
	}

	// Generate a new Snowflake ID
	id, err := s.generator.Generate()
	if err != nil {
		return nil, fmt.Errorf("failed to generate ID: %w", err)
	}

	// Encode the ID as a Base62 short code
	shortCode := snowflake.EncodeBase62(id)

	// Extract machine ID from the Snowflake ID
	machineID := int(snowflake.ExtractMachineID(id))

	// Create the URL mapping
	urlMapping := &model.URLMapping{
		ID:        id,
		ShortCode: shortCode,
		LongURL:   longURL,
		MachineID: machineID,
	}

	// Save to database
	saved, err := s.urlRepo.Save(ctx, urlMapping)
	if err != nil {
		return nil, fmt.Errorf("failed to save URL mapping: %w", err)
	}

	// Create analytics record for the new URL
	_, err = s.analyticsRepo.CreateAnalyticsRecord(ctx, saved.ID)
	if err != nil {
		// Log the error but don't fail the request
		// Analytics creation failure shouldn't prevent URL shortening
		fmt.Printf("Warning: failed to create analytics record: %v\n", err)
	}

	return &ShortenResult{
		ShortCode: saved.ShortCode,
		ShortURL:  s.buildShortURL(saved.ShortCode),
		LongURL:   saved.LongURL,
		CreatedAt: saved.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}, nil
}

// validateURL validates the format and length of a URL
func (s *URLService) validateURL(longURL string) error {
	// Check if URL is empty
	if strings.TrimSpace(longURL) == "" {
		return ErrEmptyURL
	}

	// Check URL length
	if len(longURL) > MaxURLLength {
		return ErrURLTooLong
	}

	// Parse and validate URL format
	parsedURL, err := url.Parse(longURL)
	if err != nil {
		return ErrInvalidURL
	}

	// Ensure URL has a valid scheme (http or https)
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return ErrInvalidURL
	}

	// Ensure URL has a host
	if parsedURL.Host == "" {
		return ErrInvalidURL
	}

	return nil
}

// buildShortURL constructs the complete shortened URL
func (s *URLService) buildShortURL(shortCode string) string {
	baseURL := strings.TrimSuffix(s.baseURL, "/")
	return fmt.Sprintf("%s/%s", baseURL, shortCode)
}

// ResolveResult represents the result of a URL resolution operation
type ResolveResult struct {
	LongURL string `json:"long_url"`
	Found   bool   `json:"found"`
}

// ResolveURL resolves a short code to its original long URL and tracks the click
func (s *URLService) ResolveURL(ctx context.Context, shortCode string, metadata *model.ClickMetadata) (*ResolveResult, error) {
	// Validate short code
	if strings.TrimSpace(shortCode) == "" {
		return &ResolveResult{Found: false}, nil
	}

	// Look up the URL mapping
	urlMapping, err := s.urlRepo.FindByShortCode(ctx, shortCode)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve short code: %w", err)
	}

	// If not found, return not found result
	if urlMapping == nil {
		return &ResolveResult{Found: false}, nil
	}

	// Track the click asynchronously (don't block the redirect)
	go func() {
		// Use a background context since the original request context may be cancelled
		bgCtx := context.Background()
		
		// Increment click count
		if err := s.analyticsRepo.IncrementClickCount(bgCtx, urlMapping.ID); err != nil {
			fmt.Printf("Warning: failed to increment click count: %v\n", err)
		}

		// Record detailed click event if metadata is provided
		if metadata != nil {
			clickEvent := &model.ClickEvent{
				URLID:         urlMapping.ID,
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
			}

			if _, err := s.analyticsRepo.RecordClickEvent(bgCtx, clickEvent); err != nil {
				fmt.Printf("Warning: failed to record click event: %v\n", err)
			}
		}
	}()

	return &ResolveResult{
		LongURL: urlMapping.LongURL,
		Found:   true,
	}, nil
}
