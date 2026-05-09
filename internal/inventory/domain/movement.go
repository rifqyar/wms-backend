package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/shared"
)

// Movement is an append-only ledger record of every inventory mutation.
// NEVER update or delete movements — they are the immutable audit trail.
// The current stock balance is always the sum of all movements.
type Movement struct {
	ID            string                    `gorm:"type:uuid;primaryKey"`
	TenantID      shared.TenantID           `gorm:"type:uuid;not null;index"`
	WarehouseID   shared.WarehouseID        `gorm:"type:uuid;not null;index"`
	StockID       string                    `gorm:"type:uuid;not null;index"`
	SKU           string                    `gorm:"type:varchar(100);not null;index"`
	ProductID     string                    `gorm:"type:uuid;not null"`
	LocationID    string                    `gorm:"type:uuid;not null"`
	LotNumber     string                    `gorm:"type:varchar(100)"`
	SerialNumber  string                    `gorm:"type:varchar(100)"`
	MovementType  MovementType              `gorm:"type:varchar(30);not null;index"`
	Direction     MovementDirection         `gorm:"type:varchar(5);not null"`
	Quantity      float64                   `gorm:"type:decimal(18,6);not null"`
	UOM           string                    `gorm:"type:varchar(20);not null"`
	BalanceBefore float64                   `gorm:"type:decimal(18,6)"`
	BalanceAfter  float64                   `gorm:"type:decimal(18,6)"`
	ReferenceType string                    `gorm:"type:varchar(50)"` // e.g. "order", "inbound"
	ReferenceID   string                    `gorm:"type:uuid"`
	Reason        string                    `gorm:"type:varchar(255)"`
	CorrelationID string                    `gorm:"type:varchar(100)"`
	CreatedBy     shared.UserID             `gorm:"type:uuid"`
	CreatedAt     time.Time                 `gorm:"index"`
}

// TableName returns the immutable ledger table name.
func (Movement) TableName() string { return "inv_movements" }

// NewMovement constructs a new immutable movement ledger entry.
func NewMovement(
	tenantID shared.TenantID,
	warehouseID shared.WarehouseID,
	stock *Stock,
	movType MovementType,
	direction MovementDirection,
	qty, balanceBefore, balanceAfter float64,
	referenceType, referenceID, reason, correlationID string,
	createdBy shared.UserID,
) *Movement {
	return &Movement{
		ID:            uuid.NewString(),
		TenantID:      tenantID,
		WarehouseID:   warehouseID,
		StockID:       stock.ID.String(),
		SKU:           stock.SKU,
		ProductID:     stock.ProductID,
		LocationID:    stock.LocationID,
		LotNumber:     stock.LotNumber,
		SerialNumber:  stock.SerialNumber,
		MovementType:  movType,
		Direction:     direction,
		Quantity:      qty,
		UOM:           stock.UOM,
		BalanceBefore: balanceBefore,
		BalanceAfter:  balanceAfter,
		ReferenceType: referenceType,
		ReferenceID:   referenceID,
		Reason:        reason,
		CorrelationID: correlationID,
		CreatedBy:     createdBy,
		CreatedAt:     time.Now().UTC(),
	}
}
