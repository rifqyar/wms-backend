package domain

import (
	"time"

	"github.com/google/uuid"
)

// AvailabilityReadModel represents the CQRS read-optimized projection for inventory allocation.
// Table: projection.availability_read_model
type AvailabilityReadModel struct {
	TenantID          uuid.UUID `gorm:"type:uuid;primaryKey;not null"`
	WarehouseID       uuid.UUID `gorm:"type:uuid;primaryKey;not null"`
	ProductID         uuid.UUID `gorm:"type:uuid;primaryKey;not null"`
	TotalQtyOnHand    float64   `gorm:"type:numeric(18,4);not null;default:0"`
	TotalQtyAllocated float64   `gorm:"type:numeric(18,4);not null;default:0"`
	AllocatableQty    float64   `gorm:"type:numeric(18,4);not null;default:0"`
	LastCalculatedAt  time.Time `gorm:"type:timestamptz;not null;default:now()"`
}

func (AvailabilityReadModel) TableName() string { return "projection.availability_read_model" }
