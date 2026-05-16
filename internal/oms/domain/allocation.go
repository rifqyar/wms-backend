package domain

import (
	"time"

	"github.com/google/uuid"
)

// Allocation links a sales order to reserved inventory in a warehouse.
// Table: oms.oms_allocations
type Allocation struct {
	ID                 uuid.UUID           `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID           uuid.UUID           `gorm:"type:uuid;not null"`
	SalesOrderID       uuid.UUID           `gorm:"type:uuid;not null"`
	SalesOrderDetailID *uuid.UUID          `gorm:"type:uuid"`
	ProductID          uuid.UUID           `gorm:"type:uuid;not null"`
	WarehouseID        uuid.UUID           `gorm:"type:uuid;not null"`
	AllocatedQty       float64             `gorm:"type:numeric(18,4);not null"`
	BackorderQty       float64             `gorm:"type:numeric(18,4);not null;default:0"`
	AllocationStatus   AllocationStatus    `gorm:"type:smallint;not null;default:0"`
	AllocationStrategy *AllocationStrategy `gorm:"type:smallint"`
	AllocationPriority *int                `gorm:"type:int"`
	OutboundHeaderID   *uuid.UUID          `gorm:"type:uuid"`
	AllocatedAt        time.Time           `gorm:"type:timestamptz;default:now()"`
}

func (Allocation) TableName() string { return "oms.oms_allocations" }
