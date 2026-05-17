package domain

import (
	"time"

	"github.com/google/uuid"
)

type Wave struct {
	ID               uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID      `gorm:"type:uuid;not null"`
	WarehouseID      uuid.UUID      `gorm:"type:uuid;not null"`
	WaveNo           string         `gorm:"type:varchar(50);not null"`
	WaveStatus       WaveStatus     `gorm:"type:smallint;default:0"`
	WaveType         *WaveType      `gorm:"type:smallint"`
	Priority         int16         `gorm:"type:smallint;default:3"`
	GroupingCriteria []byte        `gorm:"type:jsonb"`
	PlannedShipDate  *time.Time    `gorm:"type:timestamptz"`
	CarrierRoute     *string       `gorm:"type:varchar(100)"`
	TemperatureClass *string       `gorm:"type:varchar(20)"`
	TotalOrders      int           `gorm:"default:0"`
	TotalLines       int           `gorm:"default:0"`
	TotalQty         float64       `gorm:"type:numeric(18,4);default:0"`
	ReleasedAt       *time.Time    `gorm:"type:timestamptz"`
	CreatedBy        *uuid.UUID    `gorm:"type:uuid"`
	CompletedAt      *time.Time    `gorm:"type:timestamptz"`
	CreatedAt        time.Time     `gorm:"type:timestamptz;default:now()"`

	Orders []WaveOrder `gorm:"foreignKey:WaveID"`
}

func (Wave) TableName() string { return "wms.wms_waves" }

type WaveOrder struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID `gorm:"type:uuid;not null"`
	WaveID           uuid.UUID `gorm:"type:uuid;not null"`
	OutboundHeaderID uuid.UUID `gorm:"type:uuid;not null"`
}

func (WaveOrder) TableName() string { return "wms.wms_wave_orders" }
