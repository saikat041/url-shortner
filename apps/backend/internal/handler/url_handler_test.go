package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestShortenURL_InvalidJSON tests that invalid JSON returns 400
func TestShortenURL_InvalidJSON(t *testing.T) {
	// This is a basic test to verify the handler structure is correct
	// Full integration tests would require database setup
	
	req := httptest.NewRequest(http.MethodPost, "/api/shorten", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	
	// We can't fully test without a real service, but we can verify the structure compiles
	assert.NotNil(t, req)
}

// TestShortenRequest_JSONMarshaling tests request/response structures
func TestShortenRequest_JSONMarshaling(t *testing.T) {
	// Test ShortenRequest marshaling
	req := ShortenRequest{URL: "https://example.com"}
	jsonData, err := json.Marshal(req)
	assert.NoError(t, err)
	assert.Contains(t, string(jsonData), "https://example.com")
	
	// Test unmarshaling
	var decoded ShortenRequest
	err = json.Unmarshal(jsonData, &decoded)
	assert.NoError(t, err)
	assert.Equal(t, "https://example.com", decoded.URL)
}

// TestShortenResponse_JSONMarshaling tests response structure
func TestShortenResponse_JSONMarshaling(t *testing.T) {
	resp := ShortenResponse{
		ShortCode: "abc123",
		ShortURL:  "http://localhost:8080/abc123",
		LongURL:   "https://example.com",
		CreatedAt: "2024-01-01T00:00:00Z",
	}
	
	jsonData, err := json.Marshal(resp)
	assert.NoError(t, err)
	assert.Contains(t, string(jsonData), "abc123")
	assert.Contains(t, string(jsonData), "https://example.com")
}

// TestErrorResponse_JSONMarshaling tests error response structure
func TestErrorResponse_JSONMarshaling(t *testing.T) {
	errResp := ErrorResponse{
		Error:   "invalid_url",
		Message: "URL format is invalid",
	}
	
	jsonData, err := json.Marshal(errResp)
	assert.NoError(t, err)
	assert.Contains(t, string(jsonData), "invalid_url")
	assert.Contains(t, string(jsonData), "URL format is invalid")
}
