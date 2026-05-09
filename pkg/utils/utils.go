// Package utils provides general-purpose utilities used across the WMS platform.
package utils

import (
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/google/uuid"
)

// ---- UUID Helpers ------------------------------------------------------

// NewUUID generates a new random UUID string.
func NewUUID() string {
	return uuid.NewString()
}

// IsValidUUID returns true if the string is a valid UUID v4.
func IsValidUUID(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil
}

// ---- Pointer Helpers ---------------------------------------------------

// Ptr returns a pointer to any value.
func Ptr[T any](v T) *T {
	return &v
}

// Deref dereferences a pointer, returning the zero value if nil.
func Deref[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}

// ---- Time Helpers ------------------------------------------------------

// NowUTC returns the current time in UTC.
func NowUTC() time.Time {
	return time.Now().UTC()
}

// StartOfDay returns midnight UTC for the given date.
func StartOfDay(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// ---- Token Helpers -----------------------------------------------------

// GenerateSecureToken generates a cryptographically secure hex-encoded random token.
func GenerateSecureToken(byteLen int) (string, error) {
	b := make([]byte, byteLen)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// ---- String Helpers ----------------------------------------------------

// StringIn returns true if target is in the slice.
func StringIn(target string, slice []string) bool {
	for _, s := range slice {
		if s == target {
			return true
		}
	}
	return false
}

// Coalesce returns the first non-empty string.
func Coalesce(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
