package domain

import (
	"time"

	"github.com/google/uuid"
)

// AisleCongestion tracks the real-time congestion state of an aisle.
// Table: wms.wms_aisle_congestion
type AisleCongestion struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID `gorm:"type:uuid;not null"`
	WarehouseID      uuid.UUID `gorm:"type:uuid;not null"`
	Aisle            string    `gorm:"type:varchar(50);not null"`
	ActiveForklifts  int       `gorm:"type:int;not null;default:0"`
	CongestionScore  float64   `gorm:"type:float;not null;default:0"`
	UpdatedAt        time.Time `gorm:"type:timestamptz;default:now()"`
}

func (AisleCongestion) TableName() string { return "wms.wms_aisle_congestion" }

// BinStatistics tracks performance metrics for dynamic slotting.
// Table: wms.wms_bin_statistics
type BinStatistics struct {
	ID                 uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID           uuid.UUID `gorm:"type:uuid;not null"`
	WarehouseID        uuid.UUID `gorm:"type:uuid;not null"`
	BinID              uuid.UUID `gorm:"type:uuid;not null"`
	MovementVelocity   float64   `gorm:"type:float;not null;default:0"`
	ABCClassification  string    `gorm:"type:varchar(10);not null;default:'C'"`
	LastRecalculated   time.Time `gorm:"type:timestamptz;default:now()"`
}

func (BinStatistics) TableName() string { return "wms.wms_bin_statistics" }

// ProductSlottingAttribute contains product-level physical constraints.
// Table: wms.wms_product_slotting_attributes
type ProductSlottingAttribute struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID       uuid.UUID `gorm:"type:uuid;not null"`
	ProductID      uuid.UUID `gorm:"type:uuid;not null"`
	IsHazmat       bool      `gorm:"type:boolean;default:false"`
	HazmatClass    *string   `gorm:"type:varchar(50)"`
	MinTemperature *float64  `gorm:"type:float"`
	MaxTemperature *float64  `gorm:"type:float"`
	UpdatedAt      time.Time `gorm:"type:timestamptz;default:now()"`
}

func (ProductSlottingAttribute) TableName() string { return "wms.wms_product_slotting_attributes" }
