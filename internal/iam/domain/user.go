package domain

import (
	"time"

	"github.com/rifqyar/wms-backend/internal/shared"
)

// UserStatus represents the lifecycle state of a user account.
type UserStatus string

const (
	UserStatusActive    UserStatus = "active"
	UserStatusInactive  UserStatus = "inactive"
	UserStatusLocked    UserStatus = "locked"
	UserStatusSuspended UserStatus = "suspended"
)

// User is the IAM aggregate root for an authenticated identity.
type User struct {
	shared.BaseAggregate

	Email          string     `gorm:"type:varchar(255);uniqueIndex:uix_tenant_email"`
	Username       string     `gorm:"type:varchar(100);uniqueIndex:uix_tenant_username"`
	PasswordHash   string     `gorm:"type:varchar(255);not null"`
	FirstName      string     `gorm:"type:varchar(100)"`
	LastName       string     `gorm:"type:varchar(100)"`
	Status         UserStatus `gorm:"type:varchar(20);default:'active'"`
	FailedAttempts int        `gorm:"default:0"`
	LockedUntil    *time.Time
	LastLoginAt    *time.Time
	MustChangePass bool `gorm:"default:false"`

	// Associations
	Roles []Role `gorm:"many2many:user_roles;"`
}

// TableName sets the GORM table name mengarah ke schema identity.
func (User) TableName() string { return "identity.users" }

func (u *User) FullName() string {
	if u.FirstName == "" {
		return u.Email
	}
	return u.FirstName + " " + u.LastName
}

// IsLocked returns true if the user account is currently locked.
func (u *User) IsLocked() bool {
	if u.Status == UserStatusLocked && u.LockedUntil != nil {
		return time.Now().UTC().Before(*u.LockedUntil)
	}
	return u.Status == UserStatusLocked
}

// IsActive returns true if the user can authenticate.
func (u *User) IsActive() bool {
	return u.Status == UserStatusActive && !u.IsLocked()
}

// RecordFailedAttempt increments the failed login counter.
func (u *User) RecordFailedAttempt() {
	u.FailedAttempts++
	if u.FailedAttempts >= 5 {
		u.Status = UserStatusLocked
		lockUntil := time.Now().UTC().Add(30 * time.Minute)
		u.LockedUntil = &lockUntil
	}
}

// ResetFailedAttempts clears the failed attempt counter on successful login.
func (u *User) ResetFailedAttempts() {
	u.FailedAttempts = 0
	u.LockedUntil = nil
	now := time.Now().UTC()
	u.LastLoginAt = &now
}

// CollectPermissions aggregates all permissions from the user's roles.
func (u *User) CollectPermissions() []string {
	seen := make(map[string]bool)
	perms := make([]string, 0)
	for _, role := range u.Roles {
		for _, p := range role.Permissions {
			if !seen[p.Code] {
				seen[p.Code] = true
				perms = append(perms, p.Code)
			}
		}
	}
	return perms
}
