package domain

import (
	"time"

	"github.com/google/uuid"
)

// ---- Credential (authentication.credentials) ---------------------------
// Separated from User to enforce separation of identity and authentication.

type Credential struct {
	UserID              uuid.UUID  `gorm:"type:uuid;primaryKey"`
	PasswordHash        string     `gorm:"type:text;not null"`
	PasswordChangedAt   *time.Time `gorm:"type:timestamptz"`
	FailedLoginAttempts int        `gorm:"default:0"`
	LockedUntil         *time.Time `gorm:"type:timestamptz"`
}

func (Credential) TableName() string { return "authentication.credentials" }

// IsLocked returns true if the credential is currently locked.
func (c *Credential) IsLocked() bool {
	if c.LockedUntil == nil {
		return false
	}
	return time.Now().UTC().Before(*c.LockedUntil)
}

// RecordFailedAttempt increments the failed login counter and locks after 5 attempts.
func (c *Credential) RecordFailedAttempt(maxAttempts int, lockDuration time.Duration) {
	c.FailedLoginAttempts++
	if c.FailedLoginAttempts >= maxAttempts {
		lockUntil := time.Now().UTC().Add(lockDuration)
		c.LockedUntil = &lockUntil
	}
}

// ResetFailedAttempts clears the failed attempt counter on successful login.
func (c *Credential) ResetFailedAttempts() {
	c.FailedLoginAttempts = 0
	c.LockedUntil = nil
	now := time.Now().UTC()
	c.PasswordChangedAt = &now
}

// ---- Login Attempt (authentication.login_attempts) ---------------------

type LoginStatus int16

const (
	LoginStatusSuccess LoginStatus = 1
	LoginStatusFailed  LoginStatus = 2
	LoginStatusBlocked LoginStatus = 3
)

type LoginAttempt struct {
	ID          uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID      *uuid.UUID  `gorm:"type:uuid"`
	IPAddress   string      `gorm:"type:varchar(100)"`
	LoginStatus LoginStatus `gorm:"type:smallint"`
	AttemptedAt time.Time   `gorm:"type:timestamptz;default:now()"`
}

func (LoginAttempt) TableName() string { return "authentication.login_attempts" }

// ---- Password History (authentication.password_histories) ---------------

type PasswordHistory struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID       uuid.UUID `gorm:"type:uuid;not null"`
	PasswordHash string    `gorm:"type:text;not null"`
	ChangedAt    time.Time `gorm:"type:timestamptz;default:now()"`
}

func (PasswordHistory) TableName() string { return "authentication.password_histories" }

// ---- MFA Settings (authentication.mfa_settings) ------------------------

type MFASettings struct {
	UserID      uuid.UUID `gorm:"type:uuid;primaryKey"`
	MFAEnabled  bool      `gorm:"default:false"`
	MFASecret   string    `gorm:"type:text"`
	BackupCodes []byte    `gorm:"type:jsonb"` // JSON array of backup codes
}

func (MFASettings) TableName() string { return "authentication.mfa_settings" }
