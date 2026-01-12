package validator

import (
	"errors"
	"net/url"
	"strings"
)

var (
	// ErrInvalidURL is returned when the provided URL is invalid
	ErrInvalidURL = errors.New("invalid URL format")
	// ErrEmptyURL is returned when the provided URL is empty
	ErrEmptyURL = errors.New("URL cannot be empty")
	// ErrURLTooLong is returned when the URL exceeds maximum length
	ErrURLTooLong = errors.New("URL exceeds maximum length")
	// ErrInvalidScheme is returned when the URL scheme is not http or https
	ErrInvalidScheme = errors.New("URL must use http or https scheme")
	// ErrMissingHost is returned when the URL has no host
	ErrMissingHost = errors.New("URL must have a valid host")
)

const (
	// MaxURLLength is the maximum allowed length for a URL
	MaxURLLength = 2048
	// MinURLLength is the minimum allowed length for a URL
	MinURLLength = 10
)

// ValidateURL validates a URL for shortening
func ValidateURL(rawURL string) error {
	// Check if URL is empty or only whitespace
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return ErrEmptyURL
	}

	// Check URL length
	if len(rawURL) > MaxURLLength {
		return ErrURLTooLong
	}

	if len(rawURL) < MinURLLength {
		return ErrInvalidURL
	}

	// Parse URL
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return ErrInvalidURL
	}

	// Validate scheme
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return ErrInvalidScheme
	}

	// Validate host
	if parsedURL.Host == "" {
		return ErrMissingHost
	}

	// Additional validation: check for localhost in production
	// (This is a basic check; in production, you might want more sophisticated validation)
	if strings.Contains(parsedURL.Host, "localhost") || strings.Contains(parsedURL.Host, "127.0.0.1") {
		// Allow localhost in development, but you might want to restrict in production
		// For now, we'll allow it
	}

	return nil
}

// ValidateShortCode validates a short code format
func ValidateShortCode(shortCode string) error {
	trimmed := strings.TrimSpace(shortCode)
	if trimmed == "" {
		return errors.New("short code cannot be empty")
	}

	// Short codes should be alphanumeric (Base62)
	for _, char := range trimmed {
		if !isBase62Char(char) {
			return errors.New("short code contains invalid characters")
		}
	}

	// Check reasonable length (Base62 encoded Snowflake IDs are typically 10-11 characters)
	if len(trimmed) < 1 || len(trimmed) > 20 {
		return errors.New("short code has invalid length")
	}

	return nil
}

// isBase62Char checks if a character is valid in Base62 encoding
func isBase62Char(char rune) bool {
	return (char >= 'A' && char <= 'Z') ||
		(char >= 'a' && char <= 'z') ||
		(char >= '0' && char <= '9')
}

// SanitizeURL removes potentially dangerous characters from URL
func SanitizeURL(rawURL string) string {
	// Trim whitespace
	sanitized := strings.TrimSpace(rawURL)

	// Remove any null bytes
	sanitized = strings.ReplaceAll(sanitized, "\x00", "")

	// Remove any control characters
	var result strings.Builder
	for _, char := range sanitized {
		if char >= 32 && char != 127 {
			result.WriteRune(char)
		}
	}

	return result.String()
}
