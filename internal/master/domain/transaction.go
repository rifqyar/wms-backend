package domain

import (
	"time"

	"github.com/google/uuid"
)

// Transaction is the partitioned master transaction registry.
// Table: master.tx_transactions
// PK: (id, created_at) — PARTITIONED BY RANGE(created_at)
// RLS enabled with tenant_isolation_policy.
type Transaction struct {
	ID                uuid.UUID         `gorm:"type:uuid;not null;primaryKey;default:gen_random_uuid()"`
	TenantID          uuid.UUID         `gorm:"type:uuid;not null"`
	WarehouseID       uuid.UUID         `gorm:"type:uuid;not null"`
	TransactionCode   string            `gorm:"type:varchar(50);not null"`
	FormID            uuid.UUID         `gorm:"type:uuid;not null"`
	FormVersionID     uuid.UUID         `gorm:"type:uuid;not null"`
	TransactionType   TransactionType   `gorm:"type:smallint;not null"`
	TransactionStatus TransactionStatus `gorm:"type:smallint;not null;default:0"`
	TransactionDate   time.Time         `gorm:"type:timestamptz;not null"`
	DynamicData       []byte            `gorm:"type:jsonb;not null"`
	SearchableData    string            `gorm:"type:tsvector"`
	CreatedBy         *uuid.UUID        `gorm:"type:uuid"`
	UpdatedBy         *uuid.UUID        `gorm:"type:uuid"`
	DeletedAt         *time.Time        `gorm:"type:timestamptz"`
	CreatedAt         time.Time         `gorm:"type:timestamptz;not null;primaryKey;default:now()"`
	UpdatedAt         time.Time         `gorm:"type:timestamptz;not null;default:now()"`
}

func (Transaction) TableName() string { return "master.tx_transactions" }

// FieldTypeRecord is a lookup table for form field types.
// Table: master.ms_field_types
type FieldTypeRecord struct {
	ID            int16  `gorm:"type:smallint;primaryKey"`
	FieldTypeName string `gorm:"type:varchar(50);not null;uniqueIndex"`
}

func (FieldTypeRecord) TableName() string { return "master.ms_field_types" }

// StatusRecord is a lookup table for general statuses.
// Table: master.ms_status
type StatusRecord struct {
	ID   int16  `gorm:"type:smallint;primaryKey"`
	Name string `gorm:"type:varchar(50);not null;uniqueIndex"`
}

func (StatusRecord) TableName() string { return "master.ms_status" }

// StatusTransactionRecord is a lookup for transaction statuses.
// Table: master.ms_status_transaction
type StatusTransactionRecord struct {
	ID   int16  `gorm:"type:smallint;primaryKey"`
	Name string `gorm:"type:varchar(50);not null;uniqueIndex"`
}

func (StatusTransactionRecord) TableName() string { return "master.ms_status_transaction" }

// OrderTypeRecord is a lookup table for order types.
// Table: master.ms_order_type
type OrderTypeRecord struct {
	ID   int16  `gorm:"type:smallint;primaryKey"`
	Name string `gorm:"type:varchar(50);not null;uniqueIndex"`
}

func (OrderTypeRecord) TableName() string { return "master.ms_order_type" }

// ModuleRegistry stores registered modules in the platform.
// Table: master.modules_registry
type ModuleRegistry struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ModuleCode   string     `gorm:"type:varchar(50);not null;uniqueIndex"`
	ModuleName   string     `gorm:"type:varchar(100);not null"`
	ModuleType   ModuleType `gorm:"type:smallint;not null"`
	ModuleConfig []byte     `gorm:"type:jsonb"`
	IsActive     bool       `gorm:"default:true"`
	CreatedAt    time.Time  `gorm:"type:timestamptz;default:now()"`
}

func (ModuleRegistry) TableName() string { return "master.modules_registry" }
