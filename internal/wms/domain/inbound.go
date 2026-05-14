// Package domain contains WMS (Warehouse Management System) aggregate roots.
package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// InboundHeader represents an inbound shipment header.
// Table: wms.wms_inbound_headers
type InboundHeader struct {
	ID              uuid.UUID     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID        uuid.UUID     `gorm:"type:uuid;not null"`
	WarehouseID     uuid.UUID     `gorm:"type:uuid;not null"`
	InboundNo       string        `gorm:"type:varchar(50);not null"`
	InboundType     InboundType   `gorm:"type:smallint;not null"`
	InboundStatus   InboundStatus `gorm:"type:smallint;not null;default:0"`
	SupplierID      *uuid.UUID    `gorm:"type:uuid"`
	PurchaseOrderID *uuid.UUID    `gorm:"type:uuid"`
	ReturnOrderID   *uuid.UUID    `gorm:"type:uuid"`
	ArrivalDate     *time.Time    `gorm:"type:timestamptz"`
	ExtensionData   []byte        `gorm:"type:jsonb"`
	CreatedBy       *uuid.UUID    `gorm:"type:uuid"`
	CreatedAt       time.Time     `gorm:"type:timestamptz;default:now()"`

	Details []InboundDetail `gorm:"foreignKey:InboundHeaderID"`
}

func (InboundHeader) TableName() string { return "wms.wms_inbound_headers" }

// CanReceive returns true if the inbound is in a state to accept goods.
func (h *InboundHeader) CanReceive() bool {
	return h.InboundStatus == InboundStatusArrived || h.InboundStatus == InboundStatusReceiving
}

// CanEdit returns true if the inbound header and details can still be modified.
func (h *InboundHeader) CanEdit() bool {
	return h.InboundStatus == InboundStatusDraft || h.InboundStatus == InboundStatusOpen
}

// TransitionTo validates and applies a status transition.
// Returns an error if the transition is not allowed by the state machine.
func (h *InboundHeader) TransitionTo(target InboundStatus) error {
	if !h.InboundStatus.CanTransitionTo(target) {
		return fmt.Errorf("invalid status transition: %s → %s",
			h.InboundStatus.String(), target.String())
	}
	h.InboundStatus = target
	return nil
}

// Release transitions the inbound from DRAFT to OPEN.
func (h *InboundHeader) Release() error {
	return h.TransitionTo(InboundStatusOpen)
}

// Cancel transitions the inbound to CANCELLED if allowed.
func (h *InboundHeader) Cancel() error {
	return h.TransitionTo(InboundStatusCancelled)
}

// NewInboundNo generates a sequenced inbound number in the format IBD-YYYYMMDD-XXXXX.
func NewInboundNo(seq int64) string {
	return fmt.Sprintf("IBD-%s-%05d", time.Now().UTC().Format("20060102"), seq)
}

// ValidateInboundType checks that the inbound type is a known value.
func ValidateInboundType(t InboundType) bool {
	switch t {
	case InboundTypePurchaseOrder, InboundTypeReturn, InboundTypeTransfer:
		return true
	default:
		return false
	}
}

// InboundDetail represents a line item within an inbound shipment.
// Table: wms.wms_inbound_details
type InboundDetail struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID        uuid.UUID  `gorm:"type:uuid;not null"`
	InboundHeaderID uuid.UUID  `gorm:"type:uuid;not null"`
	LineNo          int        `gorm:"type:int;not null"`
	ProductID       uuid.UUID  `gorm:"type:uuid;not null"`
	ExpectedQty     float64    `gorm:"type:numeric(18,4);not null"`
	ReceivedQty     float64    `gorm:"type:numeric(18,4);default:0"`
	CrossDockQty    float64    `gorm:"column:crossdock_qty;type:numeric(18,4);default:0"`
	BatchNo         string     `gorm:"type:varchar(50)"`
	SerialNo        string     `gorm:"type:varchar(100)"`
	ExpiryDate      *time.Time `gorm:"type:date"`
	ExtensionData   []byte     `gorm:"type:jsonb"`
}

func (InboundDetail) TableName() string { return "wms.wms_inbound_details" }

// Variance returns the difference between expected and received quantity.
func (d *InboundDetail) Variance() float64 { return d.ExpectedQty - d.ReceivedQty }

// IsFullyReceived returns true if received qty >= expected qty.
func (d *InboundDetail) IsFullyReceived() bool { return d.ReceivedQty >= d.ExpectedQty }
