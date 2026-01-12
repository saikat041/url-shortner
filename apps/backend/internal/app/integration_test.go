package app

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestApplicationIntegration tests the complete application integration
func TestApplicationIntegration(t *testing.T) {
	// Skip integration tests if no database is available
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Create application instance
	app, err := New()
	require.NoError(t, err, "Failed to create application")
	defer app.Close()

	// Test health check
	t.Run("HealthCheck", func(t *testing.T) {
		err := app.Health()
		assert.NoError(t, err, "Application should be healthy")
	})

	// Test configuration loading
	t.Run("Configuration", func(t *testing.T) {
		config := app.Config()
		assert.NotNil(t, config, "Configuration should not be nil")
		assert.NotEmpty(t, config.Server.BaseURL, "Base URL should be configured")
		assert.Greater(t, config.Database.MaxConnections, 0, "Max connections should be positive")
	})

	// Test HTTP endpoints integration
	t.Run("HTTPEndpoints", func(t *testing.T) {
		// Create test server
		server := httptest.NewServer(app.server.Handler)
		defer server.Close()

		// Test health endpoint
		resp, err := http.Get(server.URL + "/health")
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		resp.Body.Close()

		// Test detailed health endpoint
		resp, err = http.Get(server.URL + "/health/detailed")
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		resp.Body.Close()

		// Test URL shortening endpoint
		shortenReq := map[string]string{
			"url": "https://example.com/very/long/url/that/needs/shortening",
		}
		reqBody, _ := json.Marshal(shortenReq)
		
		resp, err = http.Post(server.URL+"/api/shorten", "application/json", bytes.NewBuffer(reqBody))
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
		
		var shortenResp map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&shortenResp)
		require.NoError(t, err)
		resp.Body.Close()

		// Verify response structure
		assert.Contains(t, shortenResp, "short_code")
		assert.Contains(t, shortenResp, "short_url")
		assert.Contains(t, shortenResp, "long_url")
		assert.Contains(t, shortenResp, "created_at")

		shortCode := shortenResp["short_code"].(string)
		assert.NotEmpty(t, shortCode, "Short code should not be empty")

		// Test URL resolution (use client that doesn't follow redirects)
		client := &http.Client{
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
		resp, err = client.Get(server.URL + "/" + shortCode)
		require.NoError(t, err)
		// Should redirect (301 or 302)
		assert.True(t, resp.StatusCode == http.StatusMovedPermanently || resp.StatusCode == http.StatusFound)
		resp.Body.Close()

		// Test analytics endpoint
		resp, err = http.Get(server.URL + "/api/analytics/" + shortCode)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		resp.Body.Close()
	})
}

// TestDependencyInjection tests that all dependencies are properly injected
func TestDependencyInjection(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	app, err := New()
	require.NoError(t, err, "Failed to create application")
	defer app.Close()

	// Test that all services are properly initialized through the container
	container := app.container
	assert.NotNil(t, container.GetURLService(), "URL service should be initialized")
	assert.NotNil(t, container.GetAnalyticsService(), "Analytics service should be initialized")
	assert.NotNil(t, container.GetGenerator(), "Snowflake generator should be initialized")
	assert.NotNil(t, container.GetDBPool(), "Database pool should be initialized")
	assert.NotNil(t, app.server, "HTTP server should be initialized")
	assert.NotNil(t, app.Config(), "Configuration should be initialized")
}

// TestGracefulShutdown tests the graceful shutdown functionality
func TestGracefulShutdown(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	app, err := New()
	require.NoError(t, err, "Failed to create application")

	// Test graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = app.gracefulShutdown(ctx)
	assert.NoError(t, err, "Graceful shutdown should complete without error")

	// Verify resources are cleaned up
	err = app.container.GetDBPool().Ping(context.Background())
	assert.Error(t, err, "Database pool should be closed after shutdown")
}

// TestErrorHandling tests error handling across the integrated system
func TestErrorHandling(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	app, err := New()
	require.NoError(t, err, "Failed to create application")
	defer app.Close()

	server := httptest.NewServer(app.server.Handler)
	defer server.Close()

	// Test invalid URL shortening
	invalidReq := map[string]string{
		"url": "not-a-valid-url",
	}
	reqBody, _ := json.Marshal(invalidReq)
	
	resp, err := http.Post(server.URL+"/api/shorten", "application/json", bytes.NewBuffer(reqBody))
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	resp.Body.Close()

	// Test non-existent short code
	resp, err = http.Get(server.URL + "/nonexistent")
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	resp.Body.Close()

	// Test analytics for non-existent short code
	resp, err = http.Get(server.URL + "/api/analytics/nonexistent")
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	resp.Body.Close()
}

// BenchmarkApplicationStartup benchmarks application startup time
func BenchmarkApplicationStartup(b *testing.B) {
	if testing.Short() {
		b.Skip("Skipping benchmark in short mode")
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		app, err := New()
		if err != nil {
			b.Fatalf("Failed to create application: %v", err)
		}
		app.Close()
	}
}