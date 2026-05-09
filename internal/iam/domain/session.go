package domain

import (
	"time"

	"github.com/google/uuid"
)

// UserSession represents an active user session.
// Table: session.user_sessions
type UserSession struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID           uuid.UUID  `gorm:"type:uuid;not null;index"`
	SessionTokenHash string     `gorm:"type:text;not null"`
	IPAddress        string     `gorm:"type:varchar(100)"`
	UserAgent        string     `gorm:"type:text"`
	ExpiresAt        time.Time  `gorm:"type:timestamptz;not null"`
	RevokedAt        *time.Time `gorm:"type:timestamptz"`
	CreatedAt        time.Time  `gorm:"type:timestamptz;default:now()"`
}

func (UserSession) TableName() string { return "session.user_sessions" }

// IsExpired returns true if the session has passed its expiry time.
func (s *UserSession) IsExpired() bool {
	return time.Now().UTC().After(s.ExpiresAt)
}

// IsRevoked returns true if the session has been explicitly revoked.
func (s *UserSession) IsRevoked() bool {
	return s.RevokedAt != nil
}

// IsValid returns true if the session can be used.
func (s *UserSession) IsValid() bool {
	return !s.IsExpired() && !s.IsRevoked()
}

// DeviceSession tracks device-level sessions for RF scanners and mobile devices.
// Table: session.device_sessions
type DeviceSession struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID           uuid.UUID  `gorm:"type:uuid;not null;index"`
	DeviceIdentifier string     `gorm:"type:varchar(255)"`
	DeviceName       string     `gorm:"type:varchar(255)"`
	LastSeenAt       *time.Time `gorm:"type:timestamptz"`
}

func (DeviceSession) TableName() string { return "session.device_sessions" }
