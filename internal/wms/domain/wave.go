package domain

import (
	"time"

	"github.com/google/uuid"
)

// Wave represents a wave planning/release for batch picking.
// Table: wms.wms_waves
type Wave struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID    uuid.UUID  `gorm:"type:uuid;not null"`
	WarehouseID uuid.UUID  `gorm:"type:uuid;not null"`
	WaveNo      string     `gorm:"type:varchar(50);not null"`
	WaveStatus  WaveStatus `gorm:"type:smallint;default:0"`
	WaveType    *WaveType  `gorm:"type:smallint"`
	ReleasedAt  *time.Time `gorm:"type:timestamptz"`
	CreatedAt   time.Time  `gorm:"type:timestamptz;default:now()"`

	Orders []WaveOrder `gorm:"foreignKey:WaveID"`
}

func (Wave) TableName() string { return "wms.wms_waves" }

// WaveOrder links an outbound order to a wave.
// Table: wms.wms_wave_orders
type WaveOrder struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID `gorm:"type:uuid;not null"`
	WaveID           uuid.UUID `gorm:"type:uuid;not null"`
	OutboundHeaderID uuid.UUID `gorm:"type:uuid;not null"`
}

func (WaveOrder) TableName() string { return "wms.wms_wave_orders" }
