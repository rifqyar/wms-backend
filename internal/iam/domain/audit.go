package domain

import (
	"time"

	"github.com/google/uuid"
)

// AuditLog records entity-level changes for compliance and debugging.
// Table: audit.audit_logs
type AuditLog struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID   *uuid.UUID `gorm:"type:uuid"`
	UserID     *uuid.UUID `gorm:"type:uuid"`
	ActionType string     `gorm:"type:varchar(100)"`
	EntityType string     `gorm:"type:varchar(100)"`
	EntityID   *uuid.UUID `gorm:"type:uuid"`
	OldValues  []byte     `gorm:"type:jsonb"`
	NewValues  []byte     `gorm:"type:jsonb"`
	CreatedAt  time.Time  `gorm:"type:timestamptz;default:now()"`
}

func (AuditLog) TableName() string { return "audit.audit_logs" }

// AccessLog records HTTP-level access for security monitoring.
// Table: audit.access_logs
type AccessLog struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID       *uuid.UUID `gorm:"type:uuid"`
	UserID         *uuid.UUID `gorm:"type:uuid"`
	Endpoint       string     `gorm:"type:text"`
	HTTPMethod     string     `gorm:"type:varchar(10)"`
	ResponseStatus int        `gorm:"type:int"`
	IPAddress      string     `gorm:"type:varchar(100)"`
	AccessedAt     time.Time  `gorm:"type:timestamptz;default:now()"`
}

func (AccessLog) TableName() string { return "audit.access_logs" }
