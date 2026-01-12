package snowflake

import (
	"testing"
)

func TestEncodeBase62(t *testing.T) {
	testCases := []struct {
		input    int64
		expected string
	}{
		{0, "A"},
		{1, "B"},
		{25, "Z"},
		{26, "a"},
		{51, "z"},
		{52, "0"},
		{61, "9"},
		{62, "BA"},
		{123456789, "IWAuh"}, // Corrected expected value
	}

	for _, tc := range testCases {
		result := EncodeBase62(tc.input)
		if result != tc.expected {
			t.Errorf("EncodeBase62(%d) = %s, expected %s", tc.input, result, tc.expected)
		}
	}
}

func TestDecodeBase62(t *testing.T) {
	testCases := []struct {
		input    string
		expected int64
		hasError bool
	}{
		{"A", 0, false},
		{"B", 1, false},
		{"Z", 25, false},
		{"a", 26, false},
		{"z", 51, false},
		{"0", 52, false},
		{"9", 61, false},
		{"BA", 62, false},
		{"IWAuh", 123456789, false}, // Corrected expected value
		{"", 0, true},        // Empty string
		{"@", 0, true},       // Invalid character
		{"A@B", 0, true},     // Invalid character in middle
	}

	for _, tc := range testCases {
		result, err := DecodeBase62(tc.input)
		if tc.hasError {
			if err == nil {
				t.Errorf("DecodeBase62(%s) expected error, got none", tc.input)
			}
		} else {
			if err != nil {
				t.Errorf("DecodeBase62(%s) unexpected error: %v", tc.input, err)
			}
			if result != tc.expected {
				t.Errorf("DecodeBase62(%s) = %d, expected %d", tc.input, result, tc.expected)
			}
		}
	}
}

func TestBase62RoundTrip(t *testing.T) {
	testValues := []int64{
		0, 1, 25, 26, 51, 52, 61, 62, 123, 456, 789,
		123456789, 987654321, 1<<20, 1<<30, 1<<40, 1<<50,
	}

	for _, value := range testValues {
		encoded := EncodeBase62(value)
		decoded, err := DecodeBase62(encoded)
		if err != nil {
			t.Errorf("Round trip failed for %d: decode error %v", value, err)
		}
		if decoded != value {
			t.Errorf("Round trip failed for %d: got %d", value, decoded)
		}
	}
}

func TestIsValidBase62(t *testing.T) {
	testCases := []struct {
		input    string
		expected bool
	}{
		{"ABC", true},
		{"abc", true},
		{"123", true},
		{"ABCabc123", true},
		{"", false},           // Empty string
		{"AB@C", false},       // Invalid character
		{"AB C", false},       // Space
		{"AB-C", false},       // Hyphen
		{"AB_C", false},       // Underscore
	}

	for _, tc := range testCases {
		result := IsValidBase62(tc.input)
		if result != tc.expected {
			t.Errorf("IsValidBase62(%s) = %t, expected %t", tc.input, result, tc.expected)
		}
	}
}

func TestGenerateShortCode(t *testing.T) {
	gen, err := New(1)
	if err != nil {
		t.Fatalf("Failed to create generator: %v", err)
	}

	// Generate multiple short codes and ensure they're unique and valid
	codes := make(map[string]bool)
	for i := 0; i < 100; i++ {
		code, err := gen.GenerateShortCode()
		if err != nil {
			t.Fatalf("Failed to generate short code: %v", err)
		}

		if codes[code] {
			t.Errorf("Duplicate short code generated: %s", code)
		}
		codes[code] = true

		if !IsValidBase62(code) {
			t.Errorf("Generated invalid short code: %s", code)
		}

		if len(code) == 0 {
			t.Errorf("Generated empty short code")
		}
	}
}

func TestDecodeShortCode(t *testing.T) {
	gen, err := New(42)
	if err != nil {
		t.Fatalf("Failed to create generator: %v", err)
	}

	// Generate a short code and decode it
	shortCode, err := gen.GenerateShortCode()
	if err != nil {
		t.Fatalf("Failed to generate short code: %v", err)
	}

	id, metadata, err := DecodeShortCode(shortCode)
	if err != nil {
		t.Fatalf("Failed to decode short code: %v", err)
	}

	// Verify the decoded ID produces the same short code
	reencoded := EncodeBase62(id)
	if reencoded != shortCode {
		t.Errorf("Round trip failed: %s -> %d -> %s", shortCode, id, reencoded)
	}

	// Verify metadata
	if metadata.MachineID != 42 {
		t.Errorf("Expected machine ID 42, got %d", metadata.MachineID)
	}

	// Test invalid short code
	_, _, err = DecodeShortCode("invalid@code")
	if err == nil {
		t.Error("Expected error for invalid short code")
	}
}

func TestValidateShortCodeFormat(t *testing.T) {
	testCases := []struct {
		input    string
		hasError bool
	}{
		{"ABC123", false},
		{"", true},                              // Empty
		{"ABC@123", true},                       // Invalid character
		{"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefg", true}, // Too long
		{"A", false},                            // Single character
		{"ABCabc123", false},                    // Mixed case and numbers
	}

	for _, tc := range testCases {
		err := ValidateShortCodeFormat(tc.input)
		if tc.hasError {
			if err == nil {
				t.Errorf("ValidateShortCodeFormat(%s) expected error, got none", tc.input)
			}
		} else {
			if err != nil {
				t.Errorf("ValidateShortCodeFormat(%s) unexpected error: %v", tc.input, err)
			}
		}
	}
}

func TestGetCharValue(t *testing.T) {
	testCases := []struct {
		input    byte
		expected int
	}{
		{'A', 0},
		{'Z', 25},
		{'a', 26},
		{'z', 51},
		{'0', 52},
		{'9', 61},
		{'@', -1}, // Invalid
		{' ', -1}, // Invalid
	}

	for _, tc := range testCases {
		result := getCharValue(tc.input)
		if result != tc.expected {
			t.Errorf("getCharValue(%c) = %d, expected %d", tc.input, result, tc.expected)
		}
	}
}

func BenchmarkEncodeBase62(b *testing.B) {
	testValue := int64(123456789)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		EncodeBase62(testValue)
	}
}

func BenchmarkDecodeBase62(b *testing.B) {
	testCode := "IWAuh" // Corrected test code
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		DecodeBase62(testCode)
	}
}

func BenchmarkGenerateShortCode(b *testing.B) {
	gen, err := New(1)
	if err != nil {
		b.Fatalf("Failed to create generator: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := gen.GenerateShortCode()
		if err != nil {
			b.Fatalf("Failed to generate short code: %v", err)
		}
	}
}