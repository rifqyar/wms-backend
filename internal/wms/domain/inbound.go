// Package domain contains WMS (Warehouse Management System) aggregate roots.
package domain

import (
	"time"

	"github.com/rifqyar/wms-backend/internal/shared"
)

// InboundStatus represents the lifecycle of an inbound shipment.
type InboundStatus string

const (
	InboundStatusScheduled  InboundStatus = "scheduled"
	InboundStatusArrived    InboundStatus = "arrived"
	InboundStatusInspecting InboundStatus = "inspecting"
	InboundStatusPutaway    InboundStatus = "putaway"
	InboundStatusCompleted  InboundStatus = "completed"
	InboundStatusRejected   InboundStatus = "rejected"
)

// Inbound represents an inbound shipment (ASN - Advanced Shipment Notice).
type Inbound struct {
	shared.BaseAggregate

	ASNNumber      string        `gorm:"type:varchar(50);uniqueIndex:uix_tenant_asn"`
	Status         InboundStatus `gorm:"type:varchar(20);default:'scheduled';index"`
	SupplierID     string        `gorm:"type:uuid;index"`
	SupplierName   string        `gorm:"type:varchar(255)"`
	PurchaseOrderID string       `gorm:"type:uuid;index"`
	ExpectedDate   *time.Time
	ArrivedAt      *time.Time
	CompletedAt    *time.Time
	DockDoor       string        `gorm:"type:varchar(20)"`
	Notes          string        `gorm:"type:text"`
	ExtensionData  []byte        `gorm:"type:jsonb"`

	Lines []InboundLine `gorm:"foreignKey:InboundID"`
}

// TableName sets the GORM table name.
func (Inbound) TableName() string { return "wms_inbounds" }

// CanReceive returns true if the inbound is in a state to accept goods.
func (i *Inbound) CanReceive() bool {
	return i.Status == InboundStatusArrived || i.Status == InboundStatusInspecting
}

// ---- Inbound Line ------------------------------------------------------

// InboundLine is a single line item within an inbound shipment.
type InboundLine struct {
	ID              string  `gorm:"type:uuid;primaryKey"`
	InboundID       string  `gorm:"type:uuid;not null;index"`
	TenantID        shared.TenantID `gorm:"type:uuid;not null"`
	LineNumber      int
	SKU             string  `gorm:"type:varchar(100);not null"`
	ProductID       string  `gorm:"type:uuid;not null"`
	ProductName     string  `gorm:"type:varchar(255)"`
	ExpectedQty     float64 `gorm:"type:decimal(18,6);not null"`
	ReceivedQty     float64 `gorm:"type:decimal(18,6);default:0"`
	DamagedQty      float64 `gorm:"type:decimal(18,6);default:0"`
	UOM             string  `gorm:"type:varchar(20);not null"`
	LotNumber       string  `gorm:"type:varchar(100)"`
	SerialNumber    string  `gorm:"type:varchar(100)"`
	ExpiryDate      *time.Time
	PutawayLocation string  `gorm:"type:varchar(50)"`
	CreatedAt       time.Time
}

// TableName sets the GORM table name.
func (InboundLine) TableName() string { return "wms_inbound_lines" }

// Variance returns the difference between expected and received quantity.
func (l *InboundLine) Variance() float64 { return l.ExpectedQty - l.ReceivedQty }

// IsOverReceived returns true when received > expected.
func (l *InboundLine) IsOverReceived() bool { return l.ReceivedQty > l.ExpectedQty }
