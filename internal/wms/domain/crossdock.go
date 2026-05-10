package domain

import (
	"time"

	"github.com/google/uuid"
)

type CrossDockStatus int16

const (
	CrossDockStatusPending  CrossDockStatus = 0
	CrossDockStatusExecuted CrossDockStatus = 1
	CrossDockStatusFailed   CrossDockStatus = 2
)

func (s CrossDockStatus) String() string {
	switch s {
	case CrossDockStatusPending:
		return "PENDING"
	case CrossDockStatusExecuted:
		return "EXECUTED"
	case CrossDockStatusFailed:
		return "FAILED"
	default:
		return "UNKNOWN"
	}
}

// CrossDockExecution tracks the diversion of inventory from inbound receiving directly to outbound staging.
// Table: wms.wms_crossdock_executions
type CrossDockExecution struct {
	ID                 uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID           uuid.UUID       `gorm:"type:uuid;not null"`
	WarehouseID        uuid.UUID       `gorm:"type:uuid;not null"`
	InboundDetailID    uuid.UUID       `gorm:"type:uuid;not null"`
	SalesOrderDetailID uuid.UUID       `gorm:"type:uuid;not null"`
	ProductID          uuid.UUID       `gorm:"type:uuid;not null"`
	CrossDockQty       float64         `gorm:"type:numeric(18,4);not null"`
	CrossDockStatus    CrossDockStatus `gorm:"type:smallint;not null;default:0"`
	CreatedAt          time.Time       `gorm:"type:timestamptz;default:now()"`
	ExecutedAt         *time.Time      `gorm:"type:timestamptz"`
}

func (CrossDockExecution) TableName() string { return "wms.wms_crossdock_executions" }
