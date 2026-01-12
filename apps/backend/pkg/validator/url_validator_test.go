package validator

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateURL_ValidURLs(t *testing.T) {
	validURLs := []string{
		"http://example.com",
		"https://example.com",
		"https://www.example.com/path",
		"https://example.com/path?query=value",
		"https://subdomain.example.com:8080/path",
		"http://localhost:3000/test",
	}

	for _, url := range validURLs {
		t.Run(url, func(t *testing.T) {
			err := ValidateURL(url)
			assert.NoError(t, err, "Expected %s to be valid", url)
		})
	}
}

func TestValidateURL_EmptyURL(t *testing.T) {
	testCases := []string{
		"",
		"   ",
		"\t\n",
	}

	for _, url := range testCases {
		t.Run("empty", func(t *testing.T) {
			err := ValidateURL(url)
			assert.Equal(t, ErrEmptyURL, err)
		})
	}
}

func TestValidateURL_URLTooLong(t *testing.T) {
	longURL := "https://example.com/" + strings.Repeat("a", MaxURLLength)
	err := ValidateURL(longURL)
	assert.Equal(t, ErrURLTooLong, err)
}

func TestValidateURL_InvalidScheme(t *testing.T) {
	invalidSchemes := []string{
		"ftp://example.com",
		"file:///path/to/file",
		"javascript:alert('xss')",
		"data:text/html,<script>alert('xss')</script>",
	}

	for _, url := range invalidSchemes {
		t.Run(url, func(t *testing.T) {
			err := ValidateURL(url)
			assert.Equal(t, ErrInvalidScheme, err)
		})
	}
}

func TestValidateURL_MissingHost(t *testing.T) {
	invalidURLs := []string{
		"http://",
		"https://",
	}

	for _, url := range invalidURLs {
		t.Run(url, func(t *testing.T) {
			err := ValidateURL(url)
			// These URLs fail parsing, so they return ErrInvalidURL
			assert.Error(t, err)
		})
	}
}

func TestValidateURL_InvalidFormat(t *testing.T) {
	invalidURLs := []string{
		"not a url",
		"example.com",
		"www.example.com",
		"://example.com",
	}

	for _, url := range invalidURLs {
		t.Run(url, func(t *testing.T) {
			err := ValidateURL(url)
			assert.Error(t, err)
		})
	}
}

func TestValidateShortCode_Valid(t *testing.T) {
	validCodes := []string{
		"abc123",
		"ABC123",
		"aBc123XyZ",
		"a",
		"1234567890",
	}

	for _, code := range validCodes {
		t.Run(code, func(t *testing.T) {
			err := ValidateShortCode(code)
			assert.NoError(t, err)
		})
	}
}

func TestValidateShortCode_Empty(t *testing.T) {
	err := ValidateShortCode("")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "empty")
}

func TestValidateShortCode_InvalidCharacters(t *testing.T) {
	invalidCodes := []string{
		"abc-123",
		"abc_123",
		"abc.123",
		"abc 123",
		"abc@123",
	}

	for _, code := range invalidCodes {
		t.Run(code, func(t *testing.T) {
			err := ValidateShortCode(code)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "invalid characters")
		})
	}
}

func TestValidateShortCode_InvalidLength(t *testing.T) {
	tooLong := strings.Repeat("a", 21)
	err := ValidateShortCode(tooLong)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid length")
}

func TestSanitizeURL(t *testing.T) {
	testCases := []struct {
		input    string
		expected string
	}{
		{
			input:    "  https://example.com  ",
			expected: "https://example.com",
		},
		{
			input:    "https://example.com\x00",
			expected: "https://example.com",
		},
		{
			input:    "https://example.com\n\t",
			expected: "https://example.com",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			result := SanitizeURL(tc.input)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestIsBase62Char(t *testing.T) {
	validChars := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	for _, char := range validChars {
		assert.True(t, isBase62Char(char), "Expected %c to be valid Base62", char)
	}

	invalidChars := "-_@#$%^&*()+=[]{}|\\:;\"'<>,.?/~`"
	for _, char := range invalidChars {
		assert.False(t, isBase62Char(char), "Expected %c to be invalid Base62", char)
	}
}
