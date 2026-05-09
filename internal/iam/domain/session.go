package domain

import (
	"time"
)

// Session represents an active refresh token session or web session.
type Session struct {
	ID               string    `gorm:"type:uuid;primaryKey"`
	UserID           string    `gorm:"type:uuid;not null;index"`
	TenantID         string    `gorm:"type:uuid;not null;index"`
	RefreshTokenHash string    `gorm:"type:varchar(64);not null;uniqueIndex"`
	UserAgent        string    `gorm:"type:varchar(500)"`
	IPAddress        string    `gorm:"type:varchar(45)"`
	ExpiresAt        time.Time `gorm:"not null;index"`
	RevokedAt        *time.Time
	CreatedAt        time.Time
}

// TableName sets the GORM table name mengarah ke schema session.
func (Session) TableName() string { return "session.user_sessions" }

// IsExpired returns true if the session has passed its expiry time.
func (s *Session) IsExpired() bool {
	return time.Now().UTC().After(s.ExpiresAt)
}

// IsRevoked returns true if the session has been explicitly revoked.
func (s *Session) IsRevoked() bool {
	return s.RevokedAt != nil
}

// IsValid returns true if the session can be used for token refresh.
func (s *Session) IsValid() bool {
	return !s.IsExpired() && !s.IsRevoked()
}
