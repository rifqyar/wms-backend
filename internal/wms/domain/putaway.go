package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Putaway represents a putaway task document.
// Table: wms.wms_putaway
type Putaway struct {
	ID            uuid.UUID     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID      uuid.UUID     `gorm:"type:uuid;not null"`
	WarehouseID   uuid.UUID     `gorm:"type:uuid;not null"`
	PutawayNo     string        `gorm:"type:varchar(50);not null"`
	PutawayStatus PutawayStatus `gorm:"type:smallint;not null;default:0"`
	SourceBinID   *uuid.UUID    `gorm:"type:uuid"`
	TargetBinID   *uuid.UUID    `gorm:"type:uuid"`
	CreatedBy     *uuid.UUID    `gorm:"type:uuid"`
	CreatedAt     time.Time     `gorm:"type:timestamptz;default:now()"`

	Details []PutawayDetail `gorm:"foreignKey:PutawayID"`
}

func (Putaway) TableName() string { return "wms.wms_putaway" }

// NewPutawayNo generates a sequential putaway number.
func NewPutawayNo(seq int64) string {
	return fmt.Sprintf("PTW-%s-%05d", time.Now().UTC().Format("20060102"), seq)
}

// PutawayDetail represents a line item in a putaway document.
// Table: wms.wms_putaway_details
type PutawayDetail struct {
	ID            uuid.UUID     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID      uuid.UUID     `gorm:"type:uuid;not null"`
	PutawayID     uuid.UUID     `gorm:"type:uuid;not null"`
	ProductID     uuid.UUID     `gorm:"type:uuid;not null"`
	SourceBinID   uuid.UUID     `gorm:"type:uuid;not null"`
	TargetBinID   uuid.UUID     `gorm:"type:uuid;not null"`
	Qty           float64       `gorm:"type:numeric(18,4);not null"`
	BatchNo       string        `gorm:"type:varchar(50);default:''"`
	SerialNo      string        `gorm:"type:varchar(100);default:''"`
	PutawayStatus PutawayStatus `gorm:"type:smallint;default:0"`
}

func (PutawayDetail) TableName() string { return "wms.wms_putaway_details" }

// TransitionTo validates and applies a status transition.
func (p *Putaway) TransitionTo(target PutawayStatus) error {
	// Simple state machine: Pending -> InProgress -> Completed
	if p.PutawayStatus == PutawayStatusCompleted {
		return fmt.Errorf("cannot transition from completed putaway task")
	}
	p.PutawayStatus = target
	return nil
}

// Complete marks the putaway document as completed.
func (p *Putaway) Complete() error {
	return p.TransitionTo(PutawayStatusCompleted)
}

// IsCompleted returns true if the putaway document is fully completed.
func (p *Putaway) IsCompleted() bool {
	return p.PutawayStatus == PutawayStatusCompleted
}
