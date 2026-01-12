package snowflake

import (
	"fmt"
	"log"
)

func ExampleGenerator_GenerateShortCode() {
	// Create a generator with machine ID 1
	gen, err := New(1)
	if err != nil {
		log.Fatal(err)
	}

	// Generate a short code
	shortCode, err := gen.GenerateShortCode()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Generated short code: %s\n", shortCode)
	fmt.Printf("Short code length: %d\n", len(shortCode))
	fmt.Printf("Is valid Base62: %t\n", IsValidBase62(shortCode))

	// Decode the short code to get metadata
	id, metadata, err := DecodeShortCode(shortCode)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Decoded ID: %d\n", id)
	fmt.Printf("Machine ID: %d\n", metadata.MachineID)
	fmt.Printf("Timestamp: %s\n", metadata.Timestamp.Format("2006-01-02 15:04:05"))
	fmt.Printf("Sequence: %d\n", metadata.Sequence)
}

func ExampleEncodeBase62() {
	// Encode a number to Base62
	encoded := EncodeBase62(123456789)
	fmt.Printf("Encoded: %s\n", encoded)

	// Decode it back
	decoded, err := DecodeBase62(encoded)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Decoded: %d\n", decoded)

	// Output:
	// Encoded: IWAuh
	// Decoded: 123456789
}

func ExampleValidateShortCodeFormat() {
	testCodes := []string{
		"ABC123",
		"invalid@code",
		"",
		"ValidCode",
	}

	for _, code := range testCodes {
		err := ValidateShortCodeFormat(code)
		if err != nil {
			fmt.Printf("Code '%s': Invalid - %s\n", code, err)
		} else {
			fmt.Printf("Code '%s': Valid\n", code)
		}
	}

	// Output:
	// Code 'ABC123': Valid
	// Code 'invalid@code': Invalid - short code contains invalid characters
	// Code '': Invalid - short code cannot be empty
	// Code 'ValidCode': Valid
}