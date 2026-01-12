package handler

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"url-shortener/internal/model"
	"url-shortener/internal/service"
	"url-shortener/pkg/validator"
)

// URLHandler handles HTTP requests for URL operations
type URLHandler struct {
	urlService       *service.URLService
	analyticsService *service.AnalyticsService
}

// NewURLHandler creates a new URL handler
func NewURLHandler(urlService *service.URLService, analyticsService *service.AnalyticsService) *URLHandler {
	return &URLHandler{
		urlService:       urlService,
		analyticsService: analyticsService,
	}
}

// ShortenRequest represents the request body for URL shortening
type ShortenRequest struct {
	URL string `json:"url" binding:"required"`
}

// ShortenResponse represents the response for URL shortening
type ShortenResponse struct {
	ShortCode string `json:"short_code"`
	ShortURL  string `json:"short_url"`
	LongURL   string `json:"long_url"`
	CreatedAt string `json:"created_at"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// ShortenURL handles POST /shorten requests
func (h *URLHandler) ShortenURL(c *gin.Context) {
	var req ShortenRequest

	// Bind and validate JSON request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: "Request body must contain a valid 'url' field",
		})
		return
	}

	// Sanitize URL input
	sanitizedURL := validator.SanitizeURL(req.URL)

	// Validate URL format and constraints
	if err := validator.ValidateURL(sanitizedURL); err != nil {
		switch err {
		case validator.ErrEmptyURL:
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "empty_url",
				Message: "URL cannot be empty",
			})
		case validator.ErrURLTooLong:
			c.JSON(http.StatusRequestEntityTooLarge, ErrorResponse{
				Error:   "url_too_long",
				Message: "URL exceeds maximum allowed length of 2048 characters",
			})
		case validator.ErrInvalidScheme:
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "invalid_scheme",
				Message: "URL must use http or https scheme",
			})
		case validator.ErrMissingHost:
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "missing_host",
				Message: "URL must have a valid host",
			})
		default:
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "invalid_url",
				Message: "URL format is invalid",
			})
		}
		return
	}

	// Call service to shorten URL
	ctx := context.Background()
	result, err := h.urlService.ShortenURL(ctx, sanitizedURL)
	if err != nil {
		// Handle specific error types
		switch err {
		case service.ErrEmptyURL:
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "empty_url",
				Message: "URL cannot be empty",
			})
		case service.ErrInvalidURL:
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "invalid_url",
				Message: "URL format is invalid. Must be a valid HTTP or HTTPS URL",
			})
		case service.ErrURLTooLong:
			c.JSON(http.StatusRequestEntityTooLarge, ErrorResponse{
				Error:   "url_too_long",
				Message: "URL exceeds maximum allowed length",
			})
		default:
			c.JSON(http.StatusInternalServerError, ErrorResponse{
				Error:   "internal_error",
				Message: "Failed to shorten URL",
			})
		}
		return
	}

	// Return success response
	c.JSON(http.StatusCreated, ShortenResponse{
		ShortCode: result.ShortCode,
		ShortURL:  result.ShortURL,
		LongURL:   result.LongURL,
		CreatedAt: result.CreatedAt,
	})
}

// ResolveURL handles GET /{shortCode} requests
func (h *URLHandler) ResolveURL(c *gin.Context) {
	shortCode := c.Param("shortCode")

	// Validate short code format
	if err := validator.ValidateShortCode(shortCode); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":     "not_found",
			"message":   "Invalid short code format",
			"shortCode": shortCode,
		})
		return
	}

	// Extract click metadata from request
	metadata := h.extractClickMetadata(c)

	// Call service to resolve URL
	ctx := context.Background()
	result, err := h.urlService.ResolveURL(ctx, shortCode, metadata)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "internal_error",
			Message: "Failed to resolve short code",
		})
		return
	}

	// If URL not found, return 404
	if !result.Found {
		c.JSON(http.StatusNotFound, gin.H{
			"error":     "not_found",
			"message":   "The shortened URL you're looking for doesn't exist or has expired",
			"shortCode": shortCode,
		})
		return
	}

	// Redirect to the long URL
	c.Redirect(http.StatusMovedPermanently, result.LongURL)
}

// GetAnalytics handles GET /analytics/{shortCode} requests
func (h *URLHandler) GetAnalytics(c *gin.Context) {
	shortCode := c.Param("shortCode")

	// Validate short code format
	if err := validator.ValidateShortCode(shortCode); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_short_code",
			Message: "Invalid short code format",
		})
		return
	}

	// Call service to get analytics
	ctx := context.Background()
	analytics, err := h.analyticsService.GetURLAnalytics(ctx, shortCode)
	if err != nil {
		// Handle specific error types
		if err == service.ErrShortCodeNotFound {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "not_found",
				Message: "Short code not found",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "internal_error",
			Message: "Failed to retrieve analytics",
		})
		return
	}

	// Return analytics data
	c.JSON(http.StatusOK, analytics)
}

// extractClickMetadata extracts click metadata from the HTTP request
func (h *URLHandler) extractClickMetadata(c *gin.Context) *model.ClickMetadata {
	userAgent := c.GetHeader("User-Agent")
	ipAddress := c.ClientIP()
	referrer := c.GetHeader("Referer")

	metadata := &model.ClickMetadata{
		Timestamp: time.Now(),
	}

	if userAgent != "" {
		metadata.UserAgent = &userAgent
	}

	if ipAddress != "" {
		metadata.IPAddress = &ipAddress
	}

	if referrer != "" {
		metadata.Referrer = &referrer
	}

	// Generate or extract session ID from cookie
	sessionID, err := c.Cookie("session_id")
	if err != nil || sessionID == "" {
		// Generate a new session ID if not present
		sessionID = generateSessionID()
		c.SetCookie("session_id", sessionID, 86400*30, "/", "", false, true)
	}
	metadata.UserSessionID = &sessionID

	return metadata
}

// generateSessionID generates a UUID v4 session ID
func generateSessionID() string {
	// Generate UUID v4
	uuid := make([]byte, 16)
	_, err := rand.Read(uuid)
	if err != nil {
		// Fallback to timestamp-based ID if random generation fails
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}

	// Set version (4) and variant bits
	uuid[6] = (uuid[6] & 0x0f) | 0x40 // Version 4
	uuid[8] = (uuid[8] & 0x3f) | 0x80 // Variant 10

	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		uuid[0:4], uuid[4:6], uuid[6:8], uuid[8:10], uuid[10:16])
}

// randomString generates a random string of specified length
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(b)
}
