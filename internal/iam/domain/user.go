// Package domain contains the IAM (Identity & Access Management) domain models.
// Maps to: wms_iam database.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// ---- User Status -------------------------------------------------------

type UserStatus int16

const (
	UserStatusActive   UserStatus = 1
	UserStatusInactive UserStatus = 2
	UserStatusLocked   UserStatus = 3
	UserStatusSuspended UserStatus = 4
)

// ---- User Aggregate (identity.users) -----------------------------------
// NOTE: password_hash is NOT in this table — it is in authentication.credentials.

type User struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID     uuid.UUID  `gorm:"type:uuid;not null;index:idx_users_tenant"`
	Username     string     `gorm:"type:varchar(100);not null"`
	Email        string     `gorm:"type:varchar(255);not null"`
	FullName     string     `gorm:"type:varchar(255);not null"`
	UserStatus   UserStatus `gorm:"type:smallint;default:1"`
	IsSuperAdmin bool       `gorm:"default:false"`
	CreatedAt    time.Time  `gorm:"type:timestamptz;default:now()"`
	UpdatedAt    time.Time  `gorm:"type:timestamptz;default:now()"`

	// Associations — loaded via Preload
	Profile    *UserProfile   `gorm:"foreignKey:UserID"`
	Contacts   []UserContact  `gorm:"foreignKey:UserID"`
	Roles      []Role         `gorm:"many2many:auth.user_roles;joinForeignKey:UserID;joinReferences:RoleID"`
	Credential *Credential    `gorm:"foreignKey:UserID"`
}

func (User) TableName() string { return "identity.users" }

// IsActive returns true if the user can authenticate.
func (u *User) IsActive() bool {
	return u.UserStatus == UserStatusActive
}

// IsLocked returns true if the user account is locked.
func (u *User) IsLocked() bool {
	return u.UserStatus == UserStatusLocked
}

// CollectPermissions aggregates all permissions from the user's roles.
func (u *User) CollectPermissions() []string {
	seen := make(map[string]bool)
	perms := make([]string, 0)
	for _, role := range u.Roles {
		for _, p := range role.Permissions {
			if !seen[p.PermissionCode] {
				seen[p.PermissionCode] = true
				perms = append(perms, p.PermissionCode)
			}
		}
	}
	return perms
}

// ---- User Profile (identity.user_profiles) -----------------------------

type UserProfile struct {
	UserID    uuid.UUID  `gorm:"type:uuid;primaryKey"`
	AvatarURL string     `gorm:"type:text"`
	BirthDate *time.Time `gorm:"type:date"`
	Gender    *int16     `gorm:"type:smallint"`
	Timezone  string     `gorm:"type:varchar(100)"`
	Locale    string     `gorm:"type:varchar(20)"`
	Metadata  []byte     `gorm:"type:jsonb"`
}

func (UserProfile) TableName() string { return "identity.user_profiles" }

// ---- User Contact (identity.user_contacts) ----------------------------

type ContactType int16

const (
	ContactTypePhone    ContactType = 1
	ContactTypeWhatsApp ContactType = 2
	ContactTypeTelegram ContactType = 3
)

type UserContact struct {
	ID           uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID       uuid.UUID   `gorm:"type:uuid;not null;index"`
	ContactType  ContactType `gorm:"type:smallint;not null"`
	ContactValue string      `gorm:"type:varchar(255);not null"`
	IsPrimary    bool        `gorm:"default:false"`
}

func (UserContact) TableName() string { return "identity.user_contacts" }
