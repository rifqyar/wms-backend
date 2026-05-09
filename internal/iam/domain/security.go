package domain

import (
	"time"

	"github.com/google/uuid"
)

// IPWhitelist represents a whitelisted IP address for a tenant.
// Table: security.ip_whitelists
type IPWhitelist struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID  *uuid.UUID `gorm:"type:uuid;index"`
	IPAddress string     `gorm:"type:varchar(100);not null"`
	CreatedAt time.Time  `gorm:"type:timestamptz;default:now()"`
}

func (IPWhitelist) TableName() string { return "security.ip_whitelists" }

// BlockedIP represents a blocked IP address.
// Table: security.blocked_ips
type BlockedIP struct {
	IPAddress     string    `gorm:"type:varchar(100);primaryKey"`
	BlockedReason string    `gorm:"type:text"`
	BlockedAt     time.Time `gorm:"type:timestamptz;default:now()"`
}

func (BlockedIP) TableName() string { return "security.blocked_ips" }

// SuspiciousActivity records detected suspicious activities.
// Table: security.suspicious_activities
type SuspiciousActivity struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID        *uuid.UUID `gorm:"type:uuid"`
	UserID          *uuid.UUID `gorm:"type:uuid;index"`
	ActivityType    string     `gorm:"type:varchar(100)"`
	ActivityPayload []byte     `gorm:"type:jsonb"`
	DetectedAt      time.Time  `gorm:"type:timestamptz;default:now()"`
}

func (SuspiciousActivity) TableName() string { return "security.suspicious_activities" }

// APIClient represents an external API consumer.
// Table: api.api_clients
type APIClient struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID   *uuid.UUID `gorm:"type:uuid;index"`
	ClientName string     `gorm:"type:varchar(255)"`
	ClientType *int16     `gorm:"type:smallint"`
	IsActive   bool       `gorm:"default:true"`
}

func (APIClient) TableName() string { return "api.api_clients" }

// APIKey represents an API key for machine-to-machine auth.
// Table: api.api_keys
type APIKey struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ClientID   uuid.UUID  `gorm:"type:uuid;not null;index"`
	APIKeyHash string     `gorm:"type:text;not null"`
	ExpiresAt  *time.Time `gorm:"type:timestamptz"`
	RevokedAt  *time.Time `gorm:"type:timestamptz"`
	CreatedAt  time.Time  `gorm:"type:timestamptz;default:now()"`
}

func (APIKey) TableName() string { return "api.api_keys" }

// APIScope represents a scope attached to an API key.
// Table: api.api_scopes
type APIScope struct {
	APIKeyID  uuid.UUID `gorm:"type:uuid;primaryKey"`
	ScopeName string    `gorm:"type:varchar(100);primaryKey"`
}

func (APIScope) TableName() string { return "api.api_scopes" }
