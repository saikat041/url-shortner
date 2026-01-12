package snowflake

import (
	"os"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	// Test valid machine ID
	gen, err := New(123)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if gen.machineID != 123 {
		t.Errorf("Expected machine ID 123, got %d", gen.machineID)
	}

	// Test invalid machine ID (too high)
	_, err = New(MaxMachineID + 1)
	if err == nil {
		t.Error("Expected error for machine ID too high")
	}

	// Test invalid machine ID (negative)
	_, err = New(-1)
	if err == nil {
		t.Error("Expected error for negative machine ID")
	}
}

func TestNewFromEnv(t *testing.T) {
	// Test with valid environment variable
	os.Setenv("MACHINE_ID", "42")
	defer os.Unsetenv("MACHINE_ID")

	gen, err := NewFromEnv()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if gen.machineID != 42 {
		t.Errorf("Expected machine ID 42, got %d", gen.machineID)
	}

	// Test with invalid environment variable
	os.Setenv("MACHINE_ID", "invalid")
	_, err = NewFromEnv()
	if err == nil {
		t.Error("Expected error for invalid MACHINE_ID")
	}

	// Test without environment variable (should default to 0)
	os.Unsetenv("MACHINE_ID")
	gen, err = NewFromEnv()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if gen.machineID != 0 {
		t.Errorf("Expected default machine ID 0, got %d", gen.machineID)
	}
}

func TestGenerate(t *testing.T) {
	gen, err := New(1)
	if err != nil {
		t.Fatalf("Failed to create generator: %v", err)
	}

	// Generate multiple IDs and ensure they're unique
	ids := make(map[int64]bool)
	for i := 0; i < 1000; i++ {
		id, err := gen.Generate()
		if err != nil {
			t.Fatalf("Failed to generate ID: %v", err)
		}

		if ids[id] {
			t.Errorf("Duplicate ID generated: %d", id)
		}
		ids[id] = true

		// Verify ID is positive
		if id <= 0 {
			t.Errorf("Generated ID should be positive, got %d", id)
		}
	}
}

func TestGenerateSequence(t *testing.T) {
	gen, err := New(1)
	if err != nil {
		t.Fatalf("Failed to create generator: %v", err)
	}

	// Generate IDs rapidly to test sequence increment
	var lastID int64
	for i := 0; i < 10; i++ {
		id, err := gen.Generate()
		if err != nil {
			t.Fatalf("Failed to generate ID: %v", err)
		}

		if i > 0 && id <= lastID {
			t.Errorf("IDs should be increasing, got %d after %d", id, lastID)
		}
		lastID = id
	}
}

func TestExtractTimestamp(t *testing.T) {
	gen, err := New(1)
	if err != nil {
		t.Fatalf("Failed to create generator: %v", err)
	}

	beforeGeneration := time.Now()
	id, err := gen.Generate()
	if err != nil {
		t.Fatalf("Failed to generate ID: %v", err)
	}
	afterGeneration := time.Now()

	extractedTime := ExtractTimestamp(id)

	// The extracted timestamp should be between before and after generation
	if extractedTime.Before(beforeGeneration.Add(-time.Second)) || extractedTime.After(afterGeneration.Add(time.Second)) {
		t.Errorf("Extracted timestamp %v is not within expected range [%v, %v]", 
			extractedTime, beforeGeneration, afterGeneration)
	}
}

func TestExtractMachineID(t *testing.T) {
	machineID := int64(42)
	gen, err := New(machineID)
	if err != nil {
		t.Fatalf("Failed to create generator: %v", err)
	}

	id, err := gen.Generate()
	if err != nil {
		t.Fatalf("Failed to generate ID: %v", err)
	}

	extractedMachineID := ExtractMachineID(id)
	if extractedMachineID != machineID {
		t.Errorf("Expected machine ID %d, got %d", machineID, extractedMachineID)
	}
}

func TestExtractSequence(t *testing.T) {
	gen, err := New(1)
	if err != nil {
		t.Fatalf("Failed to create generator: %v", err)
	}

	// Generate first ID (sequence should be 0)
	id1, err := gen.Generate()
	if err != nil {
		t.Fatalf("Failed to generate ID: %v", err)
	}

	sequence1 := ExtractSequence(id1)
	if sequence1 != 0 {
		t.Errorf("Expected first sequence to be 0, got %d", sequence1)
	}

	// Generate second ID quickly (sequence should increment)
	id2, err := gen.Generate()
	if err != nil {
		t.Fatalf("Failed to generate ID: %v", err)
	}

	sequence2 := ExtractSequence(id2)
	if sequence2 <= sequence1 {
		t.Errorf("Expected sequence to increment, got %d after %d", sequence2, sequence1)
	}
}

func TestGetMetadata(t *testing.T) {
	machineID := int64(123)
	gen, err := New(machineID)
	if err != nil {
		t.Fatalf("Failed to create generator: %v", err)
	}

	beforeGeneration := time.Now()
	id, err := gen.Generate()
	if err != nil {
		t.Fatalf("Failed to generate ID: %v", err)
	}
	afterGeneration := time.Now()

	metadata := GetMetadata(id)

	// Check machine ID
	if metadata.MachineID != machineID {
		t.Errorf("Expected machine ID %d, got %d", machineID, metadata.MachineID)
	}

	// Check timestamp is reasonable
	if metadata.Timestamp.Before(beforeGeneration.Add(-time.Second)) || 
	   metadata.Timestamp.After(afterGeneration.Add(time.Second)) {
		t.Errorf("Timestamp %v is not within expected range", metadata.Timestamp)
	}

	// Check sequence is valid
	if metadata.Sequence < 0 || metadata.Sequence > MaxSequence {
		t.Errorf("Sequence %d is out of valid range [0, %d]", metadata.Sequence, MaxSequence)
	}
}

func BenchmarkGenerate(b *testing.B) {
	gen, err := New(1)
	if err != nil {
		b.Fatalf("Failed to create generator: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := gen.Generate()
		if err != nil {
			b.Fatalf("Failed to generate ID: %v", err)
		}
	}
}