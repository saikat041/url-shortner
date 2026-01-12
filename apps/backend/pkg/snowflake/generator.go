package snowflake

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"
)

const (
	// Epoch is the custom epoch (January 1, 2022 00:00:00 UTC)
	Epoch = 1640995200000 // milliseconds

	// Bit allocation
	TimestampBits = 41 // 41 bits for timestamp (69.7 years)
	MachineIDBits = 10 // 10 bits for machine ID (1024 machines)
	SequenceBits  = 12 // 12 bits for sequence (4096 per millisecond)

	// Maximum values
	MaxMachineID = (1 << MachineIDBits) - 1 // 1023
	MaxSequence  = (1 << SequenceBits) - 1  // 4095

	// Bit shifts
	MachineIDShift = SequenceBits                    // 12
	TimestampShift = SequenceBits + MachineIDBits    // 22

	// Masks for extraction
	MachineIDMask = MaxMachineID // 0x3FF (10 bits)
	SequenceMask  = MaxSequence  // 0xFFF (12 bits)
)

// Generator represents a Snowflake ID generator
type Generator struct {
	mu            sync.Mutex
	machineID     int64
	sequence      int64
	lastTimestamp int64
}

// New creates a new Snowflake generator with the specified machine ID
func New(machineID int64) (*Generator, error) {
	if machineID < 0 || machineID > MaxMachineID {
		return nil, fmt.Errorf("machine ID must be between 0 and %d", MaxMachineID)
	}

	return &Generator{
		machineID: machineID,
		sequence:  0,
		lastTimestamp: -1,
	}, nil
}

// NewFromEnv creates a new Snowflake generator using machine ID from environment variable
func NewFromEnv() (*Generator, error) {
	machineIDStr := os.Getenv("MACHINE_ID")
	if machineIDStr == "" {
		// Fallback to a default machine ID based on process ID or other factors
		// For development, we'll use 0 as default
		return New(0)
	}

	machineID, err := strconv.ParseInt(machineIDStr, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid MACHINE_ID environment variable: %v", err)
	}

	return New(machineID)
}

// Generate creates a new unique Snowflake ID
func (g *Generator) Generate() (int64, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	timestamp := time.Now().UnixMilli()

	// Check for clock going backwards
	if timestamp < g.lastTimestamp {
		return 0, errors.New("clock moved backwards, refusing to generate ID")
	}

	// If we're in the same millisecond, increment sequence
	if timestamp == g.lastTimestamp {
		g.sequence = (g.sequence + 1) & MaxSequence
		
		// If sequence overflows, wait for next millisecond
		if g.sequence == 0 {
			timestamp = g.waitNextMillis(g.lastTimestamp)
		}
	} else {
		// New millisecond, reset sequence
		g.sequence = 0
	}

	g.lastTimestamp = timestamp

	// Construct the ID
	id := ((timestamp - Epoch) << TimestampShift) |
		(g.machineID << MachineIDShift) |
		g.sequence

	return id, nil
}

// waitNextMillis waits until the next millisecond
func (g *Generator) waitNextMillis(lastTimestamp int64) int64 {
	timestamp := time.Now().UnixMilli()
	for timestamp <= lastTimestamp {
		time.Sleep(time.Microsecond * 100) // Small sleep to avoid busy waiting
		timestamp = time.Now().UnixMilli()
	}
	return timestamp
}

// ExtractTimestamp extracts the timestamp from a Snowflake ID
func ExtractTimestamp(id int64) time.Time {
	timestamp := (id >> TimestampShift) + Epoch
	return time.UnixMilli(timestamp)
}

// ExtractMachineID extracts the machine ID from a Snowflake ID
func ExtractMachineID(id int64) int64 {
	return (id >> MachineIDShift) & MachineIDMask
}

// ExtractSequence extracts the sequence number from a Snowflake ID
func ExtractSequence(id int64) int64 {
	return id & SequenceMask
}

// Metadata represents the components of a Snowflake ID
type Metadata struct {
	Timestamp time.Time
	MachineID int64
	Sequence  int64
}

// GetMetadata extracts all metadata from a Snowflake ID
func GetMetadata(id int64) Metadata {
	return Metadata{
		Timestamp: ExtractTimestamp(id),
		MachineID: ExtractMachineID(id),
		Sequence:  ExtractSequence(id),
	}
}