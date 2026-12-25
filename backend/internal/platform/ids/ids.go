// Package ids generates internal identifiers and public capabilities.
package ids

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"regexp"

	"github.com/google/uuid"
)

// bookingAlphabet omits characters that are easily confused when read aloud.
const bookingAlphabet = "23456789ABCDEFGHJKMNPQRSTVWXYZ"

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// New returns a time-ordered UUIDv7 for internal rows and events.
func New() string { return uuid.Must(uuid.NewV7()).String() }

// Valid reports whether value is a canonical UUIDv7.
func Valid(value string) bool { return uuidPattern.MatchString(value) }

// Token returns 256 bits of CSPRNG entropy as unpadded base64url.
func Token() string {
	buffer := make([]byte, 32)
	if _, err := rand.Read(buffer); err != nil {
		panic(fmt.Sprintf("read random bytes: %v", err))
	}
	return base64.RawURLEncoding.EncodeToString(buffer)
}

// BookingCode returns a short human-readable reference. It is a staff search
// aid only and never authorizes access to a ticket.
func BookingCode() string {
	const length = 6
	limit := byte(256 - 256%len(bookingAlphabet))
	code := make([]byte, 0, length)
	buffer := make([]byte, 16)
	for len(code) < length {
		if _, err := rand.Read(buffer); err != nil {
			panic(fmt.Sprintf("read random bytes: %v", err))
		}
		for _, value := range buffer {
			if value < limit && len(code) < length {
				code = append(code, bookingAlphabet[int(value)%len(bookingAlphabet)])
			}
		}
	}
	return string(code)
}
