package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/shared"
)

// PurchaseOrder represents an inbound purchase order from a supplier.
// Table: oms.oms_purchase_orders
type PurchaseOrder struct {
	ID                  uuid.UUID    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID            uuid.UUID    `gorm:"type:uuid;not null"`
	WarehouseID         *uuid.UUID   `gorm:"type:uuid"`
	PONo                string       `gorm:"type:varchar(50);not null"`
	SupplierID          uuid.UUID    `gorm:"type:uuid;not null"`
	SupplierCode        string       `gorm:"type:varchar(50)"`
	POStatus            POStatus     `gorm:"type:smallint;not null;default:0"`
	OrderDate           time.Time    `gorm:"type:timestamptz;not null"`
	ExpectedArrivalDate *time.Time   `gorm:"type:timestamptz"`
	DeliveryAddress     shared.JSONB `gorm:"type:jsonb"`
	BillingAddress      shared.JSONB `gorm:"type:jsonb"`
	SourceDocumentType  string       `gorm:"type:varchar(30)"`
	SourceDocumentID    *uuid.UUID   `gorm:"type:uuid"`
	SourceDocumentNo    string       `gorm:"type:varchar(50)"`
	LinkedSalesOrderID  *uuid.UUID   `gorm:"type:uuid"`
	LinkedDocumentType  string       `gorm:"type:varchar(30)"`
	LinkedDocumentID    *uuid.UUID   `gorm:"type:uuid"`
	LinkedDocumentNo    string       `gorm:"type:varchar(50)"`
	Intercompany        bool         `gorm:"not null;default:false"`
	BuyingTenantID      *uuid.UUID   `gorm:"type:uuid"`
	SellingTenantID     *uuid.UUID   `gorm:"type:uuid"`
	ApprovalStatus      ApprovalStatus `gorm:"type:smallint;not null;default:0"`
	SubmittedAt         *time.Time   `gorm:"type:timestamptz"`
	ApprovedAt          *time.Time   `gorm:"type:timestamptz"`
	ApprovedBy          *uuid.UUID   `gorm:"type:uuid"`
	CancelledAt         *time.Time   `gorm:"type:timestamptz"`
	CancelledBy         *uuid.UUID   `gorm:"type:uuid"`
	CancelReason        string       `gorm:"type:text"`
	ExtensionData       shared.JSONB `gorm:"type:jsonb"`
	CreatedBy           *uuid.UUID   `gorm:"type:uuid"`
	CreatedAt           time.Time    `gorm:"type:timestamptz;default:now()"`

	Details []PurchaseOrderDetail `gorm:"foreignKey:PurchaseOrderID"`
}

func (PurchaseOrder) TableName() string { return "oms.oms_purchase_orders" }

// PurchaseOrderDetail represents a single line in a purchase order.
// Table: oms.oms_purchase_order_details
type PurchaseOrderDetail struct {
	ID              uuid.UUID    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID        uuid.UUID    `gorm:"type:uuid;not null"`
	PurchaseOrderID uuid.UUID    `gorm:"type:uuid;not null"`
	LineNo          int          `gorm:"type:int;not null"`
	ProductID       uuid.UUID    `gorm:"type:uuid;not null"`
	OrderedQty      float64      `gorm:"type:numeric(18,4);not null"`
	ReceivedQty     float64      `gorm:"type:numeric(18,4);default:0"`
	UnitPrice       float64      `gorm:"type:numeric(18,4);default:0"`
	LineStatus      LineStatus   `gorm:"type:smallint;default:0"`
	ExtensionData   shared.JSONB `gorm:"type:jsonb"`
}

func (PurchaseOrderDetail) TableName() string { return "oms.oms_purchase_order_details" }

// IsFullyReceived returns true when received_qty >= ordered_qty.
func (d *PurchaseOrderDetail) IsFullyReceived() bool {
	return d.ReceivedQty >= d.OrderedQty
}
