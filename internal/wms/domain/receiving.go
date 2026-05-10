package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Receiving represents a receiving document.
// Table: wms.wms_receiving
type Receiving struct {
	ID              uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID        uuid.UUID       `gorm:"type:uuid;not null"`
	WarehouseID     uuid.UUID       `gorm:"type:uuid;not null"`
	InboundHeaderID uuid.UUID       `gorm:"type:uuid;not null"`
	ReceivingNo     string          `gorm:"type:varchar(50);not null"`
	ReceivingStatus ReceivingStatus `gorm:"type:smallint;not null;default:0"`
	ReceivedBy      *uuid.UUID      `gorm:"type:uuid"`
	ReceivedAt      *time.Time      `gorm:"type:timestamptz"`
	CreatedAt       time.Time       `gorm:"type:timestamptz;default:now()"`

	InboundHeader *InboundHeader    `gorm:"foreignKey:InboundHeaderID"`
	Details       []ReceivingDetail `gorm:"foreignKey:ReceivingID"`
}

func (Receiving) TableName() string { return "wms.wms_receiving" }

// NewReceivingNo generates a sequential receiving number.
func NewReceivingNo(seq int64) string {
	return fmt.Sprintf("RCV-%s-%05d", time.Now().UTC().Format("20060102"), seq)
}

// ReceivingDetail represents a line item in a receiving document.
// Table: wms.wms_receiving_details
type ReceivingDetail struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID        uuid.UUID  `gorm:"type:uuid;not null"`
	ReceivingID     uuid.UUID  `gorm:"type:uuid;not null"`
	InboundDetailID uuid.UUID  `gorm:"type:uuid;not null"`
	ProductID       uuid.UUID  `gorm:"type:uuid;not null"`
	ReceivedQty     float64    `gorm:"type:numeric(18,4);not null"`
	DamagedQty      float64    `gorm:"type:numeric(18,4);default:0"`
	RejectedQty     float64    `gorm:"type:numeric(18,4);default:0"`
	BatchNo         string     `gorm:"type:varchar(50);default:''"`
	SerialNo        string     `gorm:"type:varchar(100);default:''"`
	ExpiryDate      *time.Time `gorm:"type:date"`
	SourceBinID     *uuid.UUID `gorm:"type:uuid"`
	ExtensionData   []byte     `gorm:"type:jsonb"`
}

func (ReceivingDetail) TableName() string { return "wms.wms_receiving_details" }

// TransitionTo validates and applies a status transition.
func (r *Receiving) TransitionTo(target ReceivingStatus) error {
	// Simple state machine: Pending -> Partial -> Completed
	if r.ReceivingStatus == ReceivingStatusCompleted {
		return fmt.Errorf("cannot transition from completed receiving task")
	}
	r.ReceivingStatus = target
	return nil
}

// Complete marks the receiving document as completed.
func (r *Receiving) Complete() error {
	return r.TransitionTo(ReceivingStatusCompleted)
}

// IsCompleted returns true if the receiving document is fully completed.
func (r *Receiving) IsCompleted() bool {
	return r.ReceivingStatus == ReceivingStatusCompleted
}
