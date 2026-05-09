package domain

import (
	"time"

	"github.com/google/uuid"
)

// RefreshToken represents a refresh token for JWT rotation.
// Table: authentication.refresh_tokens
type RefreshToken struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID           uuid.UUID  `gorm:"type:uuid;not null;index"`
	RefreshTokenHash string     `gorm:"type:text;not null"`
	ExpiresAt        time.Time  `gorm:"type:timestamptz;not null"`
	RevokedAt        *time.Time `gorm:"type:timestamptz"`
	CreatedAt        time.Time  `gorm:"type:timestamptz;default:now()"`
}

func (RefreshToken) TableName() string { return "authentication.refresh_tokens" }

// IsExpired returns true if the token has passed its expiry time.
func (r *RefreshToken) IsExpired() bool {
	return time.Now().UTC().After(r.ExpiresAt)
}

// IsRevoked returns true if the token has been explicitly revoked.
func (r *RefreshToken) IsRevoked() bool {
	return r.RevokedAt != nil
}

// IsValid returns true if the token can be used for refresh.
func (r *RefreshToken) IsValid() bool {
	return !r.IsExpired() && !r.IsRevoked()
}

// Revoke marks this refresh token as revoked.
func (r *RefreshToken) Revoke() {
	now := time.Now().UTC()
	r.RevokedAt = &now
}
