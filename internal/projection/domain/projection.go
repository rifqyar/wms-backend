// Package domain contains the CQRS read models (projections).
// These are eventually-consistent materialized views updated by projection workers.
// Maps to: wms_core → projection schema.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// StockSummary is a CQRS read model for aggregated inventory per product per warehouse.
// Table: projection.stock_summary
// PK: (tenant_id, warehouse_id, product_id) — composite, no id column
type StockSummary struct {
	TenantID     uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	WarehouseID  uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	ProductID    uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	QtyOnHand    float64   `gorm:"type:numeric(18,4)"`
	QtyAllocated float64   `gorm:"type:numeric(18,4)"`
	QtyAvailable float64   `gorm:"type:numeric(18,4)"`
	UpdatedAt    time.Time `gorm:"type:timestamptz;default:now()"`
}

func (StockSummary) TableName() string { return "projection.stock_summary" }

// OrderSummary is a CQRS read model for order fulfillment status.
// Table: projection.order_summary
// PK: (tenant_id, sales_order_id) — composite, no id column
type OrderSummary struct {
	TenantID     uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	SalesOrderID uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	TotalItems   int       `gorm:"type:int"`
	TotalQty     float64   `gorm:"type:numeric(18,4)"`
	ShippedQty   float64   `gorm:"type:numeric(18,4)"`
	OrderStatus  int16     `gorm:"type:smallint"`
	UpdatedAt    time.Time `gorm:"type:timestamptz;default:now()"`
}

func (OrderSummary) TableName() string { return "projection.order_summary" }

// InventoryAvailability is a CQRS read model for real-time availability including inbound.
// Table: projection.inventory_availability
// PK: (tenant_id, warehouse_id, product_id) — composite, no id column
type InventoryAvailability struct {
	TenantID     uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	WarehouseID  uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	ProductID    uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	QtyOnHand    float64   `gorm:"type:numeric(18,4);default:0"`
	QtyAllocated float64   `gorm:"type:numeric(18,4);default:0"`
	QtyAvailable float64   `gorm:"type:numeric(18,4);default:0"`
	QtyInbound   float64   `gorm:"type:numeric(18,4);default:0"`
	UpdatedAt    time.Time `gorm:"type:timestamptz;default:now()"`
}

func (InventoryAvailability) TableName() string { return "projection.inventory_availability" }
