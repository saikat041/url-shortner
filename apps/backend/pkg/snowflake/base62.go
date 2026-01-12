package snowflake

import (
	"errors"
	"strings"
)

const (
	// Base62 alphabet: A-Z, a-z, 0-9 (62 characters)
	base62Alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	base62Base     = int64(len(base62Alphabet))
)

// EncodeBase62 converts a Snowflake ID to a Base62 encoded string
func EncodeBase62(id int64) string {
	if id == 0 {
		return string(base62Alphabet[0])
	}

	if id < 0 {
		// Handle negative numbers by making them positive
		// This shouldn't happen with Snowflake IDs, but we handle it for completeness
		id = -id
	}

	var result strings.Builder
	for id > 0 {
		remainder := id % base62Base
		result.WriteByte(base62Alphabet[remainder])
		id = id / base62Base
	}

	// Reverse the string since we built it backwards
	encoded := result.String()
	return reverseString(encoded)
}

// DecodeBase62 converts a Base62 encoded string back to a Snowflake ID
func DecodeBase62(encoded string) (int64, error) {
	if encoded == "" {
		return 0, errors.New("empty string cannot be decoded")
	}

	var result int64
	var multiplier int64 = 1

	// Process from right to left
	for i := len(encoded) - 1; i >= 0; i-- {
		char := encoded[i]
		value := getCharValue(char)
		if value == -1 {
			return 0, errors.New("invalid character in Base62 string: " + string(char))
		}

		result += int64(value) * multiplier
		multiplier *= base62Base
	}

	return result, nil
}

// IsValidBase62 checks if a string contains only valid Base62 characters
func IsValidBase62(s string) bool {
	if s == "" {
		return false
	}

	for _, char := range s {
		if getCharValue(byte(char)) == -1 {
			return false
		}
	}
	return true
}

// GenerateShortCode generates a Base62 encoded short code from a Snowflake ID
func (g *Generator) GenerateShortCode() (string, error) {
	id, err := g.Generate()
	if err != nil {
		return "", err
	}
	return EncodeBase62(id), nil
}

// DecodeShortCode decodes a Base62 short code back to a Snowflake ID and extracts metadata
func DecodeShortCode(shortCode string) (int64, Metadata, error) {
	if !IsValidBase62(shortCode) {
		return 0, Metadata{}, errors.New("invalid short code format")
	}

	id, err := DecodeBase62(shortCode)
	if err != nil {
		return 0, Metadata{}, err
	}

	metadata := GetMetadata(id)
	return id, metadata, nil
}

// getCharValue returns the numeric value of a Base62 character
func getCharValue(char byte) int {
	switch {
	case char >= 'A' && char <= 'Z':
		return int(char - 'A')
	case char >= 'a' && char <= 'z':
		return int(char - 'a' + 26)
	case char >= '0' && char <= '9':
		return int(char - '0' + 52)
	default:
		return -1
	}
}

// reverseString reverses a string
func reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// ValidateShortCodeFormat validates that a short code meets format requirements
func ValidateShortCodeFormat(shortCode string) error {
	if shortCode == "" {
		return errors.New("short code cannot be empty")
	}

	if len(shortCode) > 15 { // Reasonable maximum length for Base62 encoded Snowflake ID
		return errors.New("short code too long")
	}

	if !IsValidBase62(shortCode) {
		return errors.New("short code contains invalid characters")
	}

	return nil
}