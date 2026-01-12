package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"url-shortener/internal/service"
)

// Dependencies holds all handler dependencies
type Dependencies struct {
	URLService       *service.URLService
	AnalyticsService *service.AnalyticsService
}

// SetupRouter configures all routes for the application with proper dependency injection
func SetupRouter(urlService *service.URLService, analyticsService *service.AnalyticsService) *gin.Engine {
	// Create dependencies container
	deps := &Dependencies{
		URLService:       urlService,
		AnalyticsService: analyticsService,
	}

	// Create Gin router with default middleware (logger and recovery)
	router := gin.Default()

	// Add global middleware
	router.Use(CORSMiddleware())
	router.Use(SecurityHeadersMiddleware())
	router.Use(ErrorHandlingMiddleware())

	// Create rate limiter: 100 requests per minute per IP
	rateLimiter := NewRateLimiter(100, time.Minute)

	// Create handler with dependency injection
	urlHandler := NewURLHandler(deps.URLService, deps.AnalyticsService)

	// API routes with rate limiting and validation
	api := router.Group("/api")
	api.Use(RateLimitMiddleware(rateLimiter))
	api.Use(RequestValidationMiddleware())
	{
		// POST /api/shorten - URL shortening endpoint
		api.POST("/shorten", urlHandler.ShortenURL)

		// GET /api/analytics/:shortCode - Analytics retrieval endpoint
		api.GET("/analytics/:shortCode", urlHandler.GetAnalytics)
	}

	// Root level routes
	// GET /:shortCode - URL resolution with redirect (no rate limiting for redirects)
	router.GET("/:shortCode", urlHandler.ResolveURL)

	// Health check endpoints
	setupHealthRoutes(router, deps)

	// Add graceful shutdown endpoint for development/testing
	if gin.Mode() != gin.ReleaseMode {
		router.POST("/admin/shutdown", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "Shutdown endpoint available only in development mode",
			})
		})
	}

	return router
}

// setupHealthRoutes configures health check endpoints
func setupHealthRoutes(router *gin.Engine, deps *Dependencies) {
	health := router.Group("/health")
	{
		// Basic health check
		health.GET("", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status":    "healthy",
				"timestamp": time.Now().UTC().Format(time.RFC3339),
				"service":   "url-shortener",
			})
		})

		// Detailed health check with dependency status
		health.GET("/detailed", func(c *gin.Context) {
			status := gin.H{
				"status":    "healthy",
				"timestamp": time.Now().UTC().Format(time.RFC3339),
				"service":   "url-shortener",
				"checks": gin.H{
					"database": "healthy",
					"services": "healthy",
				},
			}

			// In a real implementation, you would check actual service health here
			// For now, we assume healthy if the handler was created successfully
			c.JSON(http.StatusOK, status)
		})

		// Readiness probe for Kubernetes
		health.GET("/ready", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"ready": true,
			})
		})

		// Liveness probe for Kubernetes
		health.GET("/live", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"alive": true,
			})
		})
	}
}
