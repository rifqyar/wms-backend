package domain

import (
	"time"

	"github.com/google/uuid"
)

// BinDenial represents an exception record where a worker denies a suggested putaway destination.
// Table: wms.wms_bin_denials
type BinDenial struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID        uuid.UUID `gorm:"type:uuid;not null"`
	WarehouseID     uuid.UUID `gorm:"type:uuid;not null"`
	TaskID          uuid.UUID `gorm:"type:uuid;not null"`
	PutawayDetailID uuid.UUID `gorm:"type:uuid;not null"`
	BinID           uuid.UUID `gorm:"type:uuid;not null"`
	ProductID       uuid.UUID `gorm:"type:uuid;not null"`
	UserID          uuid.UUID `gorm:"type:uuid;not null"`
	ReasonCode      string    `gorm:"type:varchar(50);not null"`
	Remarks         string    `gorm:"type:text"`
	CreatedAt       time.Time `gorm:"type:timestamptz;default:now()"`
}

func (BinDenial) TableName() string { return "wms.wms_bin_denials" }

// Standard Denial Reasons
const (
	DenialReasonDamaged   = "DAMAGED_RACK"
	DenialReasonBlocked   = "BLOCKED_ACCESS"
	DenialReasonFull      = "BIN_FULL"
	DenialReasonUnsafe    = "UNSAFE_LOCATION"
	DenialReasonMismatch  = "CAPACITY_MISMATCH"
	DenialReasonOther     = "OTHER"
)
