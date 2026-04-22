package repositories

import (
	"crypto/rand"
	"fmt"
)

// NewUUID generates a random UUID (version 4) as a string.
// UUID v4 is randomly generated and conforms to RFC 4122.
func NewUUID() string {
	// Allocate 16 bytes (128 bits) for the UUID
	u := make([]byte, 16)

	// Fill the byte slice with cryptographically secure random values
	_, err := rand.Read(u)
	if err != nil {
		// In practice, this should almost never fail unless the system's
		// random number generator is unavailable
		panic("failed to generate UUID: " + err.Error())
	}

	// Set the version to 4 (random UUID)
	// Clear the top 4 bits and set them to 0100
	u[6] = (u[6] & 0x0f) | 0x40

	// Set the variant to RFC 4122
	// Clear the top 2 bits and set them to 10
	u[8] = (u[8] & 0x3f) | 0x80

	// Format the UUID into the standard 8-4-4-4-12 hexadecimal string format:
	// xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
	return fmt.Sprintf("%x-%x-%x-%x-%x",
		u[0:4],   // first 4 bytes (8 hex chars)
		u[4:6],   // next 2 bytes (4 hex chars)
		u[6:8],   // next 2 bytes (4 hex chars, includes version)
		u[8:10],  // next 2 bytes (4 hex chars, includes variant)
		u[10:16], // last 6 bytes (12 hex chars)
	)
}
