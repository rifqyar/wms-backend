package domain

import (
	"time"

	"github.com/google/uuid"
)

// ---- QC Sample Status ----

type QCSampleStatus int16

const (
	QCSampleStatusPending    QCSampleStatus = 0
	QCSampleStatusInProgress QCSampleStatus = 1
	QCSampleStatusCompleted  QCSampleStatus = 2
)

// QCRule defines supplier/product-specific quality inspection rules.
// Table: wms.wms_qc_rules
type QCRule struct {
	ID                 uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID           uuid.UUID  `gorm:"type:uuid;not null"`
	WarehouseID        uuid.UUID  `gorm:"type:uuid;not null"`
	SupplierID         *uuid.UUID `gorm:"type:uuid"`
	ProductID          *uuid.UUID `gorm:"type:uuid"`
	RuleName           string     `gorm:"type:varchar(100);not null"`
	SamplingPercentage float64    `gorm:"type:float;not null;default:100"`
	MinSampleQty       int        `gorm:"type:int;not null;default:1"`
	IsActive           bool       `gorm:"default:true"`
	Priority           int        `gorm:"type:int;not null;default:0"`
	CreatedAt          time.Time  `gorm:"type:timestamptz;default:now()"`
	UpdatedAt          time.Time  `gorm:"type:timestamptz;default:now()"`
}

func (QCRule) TableName() string { return "wms.wms_qc_rules" }

// QCSample represents an individual QC sample generated from a rule.
// Table: wms.wms_qc_samples
type QCSample struct {
	ID           uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID     uuid.UUID      `gorm:"type:uuid;not null"`
	WarehouseID  uuid.UUID      `gorm:"type:uuid;not null"`
	ReceivingID  uuid.UUID      `gorm:"type:uuid;not null"`
	ProductID    uuid.UUID      `gorm:"type:uuid;not null"`
	TotalQty     float64        `gorm:"type:float;not null"`
	SampleQty    float64        `gorm:"type:float;not null"`
	InspectedQty float64        `gorm:"type:float;not null;default:0"`
	PassedQty    float64        `gorm:"type:float;not null;default:0"`
	FailedQty    float64        `gorm:"type:float;not null;default:0"`
	Status       QCSampleStatus `gorm:"type:smallint;not null;default:0"`
	InspectedBy  *uuid.UUID     `gorm:"type:uuid"`
	CreatedAt    time.Time      `gorm:"type:timestamptz;default:now()"`
	UpdatedAt    time.Time      `gorm:"type:timestamptz;default:now()"`
}

func (QCSample) TableName() string { return "wms.wms_qc_samples" }

// HUContent represents a single SKU line on a handling unit / pallet.
// Table: wms.wms_hu_contents
type HUContent struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID   uuid.UUID  `gorm:"type:uuid;not null" json:"tenant_id"`
	HUID       uuid.UUID  `gorm:"column:hu_id;type:uuid;not null" json:"hu_id"`
	ProductID  uuid.UUID  `gorm:"type:uuid;not null" json:"product_id"`
	Qty        float64    `gorm:"type:float;not null" json:"qty"`
	LotNo      *string    `gorm:"type:varchar(50)" json:"lot_no,omitempty"`
	ExpiryDate *time.Time `gorm:"type:date" json:"expiry_date,omitempty"`
	CreatedAt  time.Time  `gorm:"type:timestamptz;default:now()" json:"created_at"`
}

func (HUContent) TableName() string { return "wms.wms_hu_contents" }
