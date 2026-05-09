package domain

import (
	"time"

	"github.com/google/uuid"
)

// PurchaseOrder represents an inbound purchase order from a supplier.
// Table: oms.oms_purchase_orders
type PurchaseOrder struct {
	ID                  uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID            uuid.UUID  `gorm:"type:uuid;not null"`
	PONo                string     `gorm:"type:varchar(50);not null"`
	SupplierID          uuid.UUID  `gorm:"type:uuid;not null"`
	POStatus            POStatus   `gorm:"type:smallint;not null;default:0"`
	OrderDate           time.Time  `gorm:"type:timestamptz;not null"`
	ExpectedArrivalDate *time.Time `gorm:"type:timestamptz"`
	DeliveryAddress     []byte     `gorm:"type:jsonb"`
	BillingAddress      []byte     `gorm:"type:jsonb"`
	ExtensionData       []byte     `gorm:"type:jsonb"`
	CreatedBy           *uuid.UUID `gorm:"type:uuid"`
	CreatedAt           time.Time  `gorm:"type:timestamptz;default:now()"`

	Details []PurchaseOrderDetail `gorm:"foreignKey:PurchaseOrderID"`
}

func (PurchaseOrder) TableName() string { return "oms.oms_purchase_orders" }

// PurchaseOrderDetail represents a single line in a purchase order.
// Table: oms.oms_purchase_order_details
type PurchaseOrderDetail struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID        uuid.UUID  `gorm:"type:uuid;not null"`
	PurchaseOrderID uuid.UUID  `gorm:"type:uuid;not null"`
	LineNo          int        `gorm:"type:int;not null"`
	ProductID       uuid.UUID  `gorm:"type:uuid;not null"`
	OrderedQty      float64    `gorm:"type:numeric(18,4);not null"`
	ReceivedQty     float64    `gorm:"type:numeric(18,4);default:0"`
	LineStatus      LineStatus `gorm:"type:smallint;default:0"`
	ExtensionData   []byte     `gorm:"type:jsonb"`
}

func (PurchaseOrderDetail) TableName() string { return "oms.oms_purchase_order_details" }

// IsFullyReceived returns true when received_qty >= ordered_qty.
func (d *PurchaseOrderDetail) IsFullyReceived() bool {
	return d.ReceivedQty >= d.OrderedQty
}
