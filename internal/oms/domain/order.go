package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/shared"
)

// SalesOrder is the OMS aggregate root for outbound sales orders.
// Table: oms.oms_sales_orders
type SalesOrder struct {
	ID                    uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID              uuid.UUID      `gorm:"type:uuid;not null"`
	WarehouseID           *uuid.UUID     `gorm:"type:uuid"`
	OrderNo               string         `gorm:"type:varchar(50);not null"`
	CustomerID            uuid.UUID      `gorm:"type:uuid;not null"`
	CustomerCode          string         `gorm:"type:varchar(50)"`
	SoldToID              *uuid.UUID     `gorm:"type:uuid;column:sold_to_id"`
	SoldToCode            string         `gorm:"type:varchar(50);column:sold_to_code"`
	ShipToID              *uuid.UUID     `gorm:"type:uuid;column:ship_to_id"`
	ShipToCode            string         `gorm:"type:varchar(50);column:ship_to_code"`
	BillToID              *uuid.UUID     `gorm:"type:uuid;column:bill_to_id"`
	BillToCode            string         `gorm:"type:varchar(50);column:bill_to_code"`
	OrderStatus           OrderStatus    `gorm:"type:smallint;not null;default:0"`
	OrderDate             time.Time      `gorm:"type:timestamptz;not null"`
	RequestedShipDate     *time.Time     `gorm:"type:timestamptz"`
	PriorityLevel         PriorityLevel  `gorm:"type:smallint;default:1"`
	ExtensionData         shared.JSONB   `gorm:"type:jsonb"`
	DeliveryAddress       shared.JSONB   `gorm:"type:jsonb"`
	BillingAddress        shared.JSONB   `gorm:"type:jsonb"`
	InvoiceStatus         InvoiceStatus  `gorm:"type:smallint;default:0"`
	PaymentStatus         PaymentStatus  `gorm:"type:smallint;default:0"`
	SLADeadline           *time.Time     `gorm:"type:timestamptz"`
	OrderType             *OrderType     `gorm:"type:smallint"`
	SourceDocumentType    string         `gorm:"type:varchar(30)"`
	SourceDocumentID      *uuid.UUID     `gorm:"type:uuid"`
	SourceDocumentNo      string         `gorm:"type:varchar(50)"`
	LinkedPurchaseOrderID *uuid.UUID     `gorm:"type:uuid"`
	LinkedDocumentType    string         `gorm:"type:varchar(30)"`
	LinkedDocumentID      *uuid.UUID     `gorm:"type:uuid"`
	LinkedDocumentNo      string         `gorm:"type:varchar(50)"`
	Intercompany          bool           `gorm:"not null;default:false"`
	BuyingTenantID        *uuid.UUID     `gorm:"type:uuid"`
	SellingTenantID       *uuid.UUID     `gorm:"type:uuid"`
	ApprovalStatus        ApprovalStatus `gorm:"type:smallint;not null;default:0"`
	SubmittedAt           *time.Time     `gorm:"type:timestamptz"`
	ApprovedAt            *time.Time     `gorm:"type:timestamptz"`
	ApprovedBy            *uuid.UUID     `gorm:"type:uuid"`
	CancelledAt           *time.Time     `gorm:"type:timestamptz"`
	CancelledBy           *uuid.UUID     `gorm:"type:uuid"`
	CancelReason          string         `gorm:"type:text"`
	CreatedBy             *uuid.UUID     `gorm:"type:uuid"`
	CreatedAt             time.Time      `gorm:"type:timestamptz;default:now()"`

	// Associations
	Details []SalesOrderDetail `gorm:"foreignKey:SalesOrderID"`
}

func (SalesOrder) TableName() string { return "oms.oms_sales_orders" }

// CanAllocate returns true if the order is in a state where stock can be allocated.
func (o *SalesOrder) CanAllocate() bool {
	return o.OrderStatus == OrderStatusApproved
}

// CanCancel returns true if the order can be cancelled.
func (o *SalesOrder) CanCancel() bool {
	return o.OrderStatus == OrderStatusDraft ||
		o.OrderStatus == OrderStatusSubmitted ||
		o.OrderStatus == OrderStatusApproved ||
		o.OrderStatus == OrderStatusAllocated ||
		o.OrderStatus == OrderStatusPartiallyAllocated
}

// SalesOrderDetail represents a single line item within a sales order.
// Table: oms.oms_sales_order_details
type SalesOrderDetail struct {
	ID              uuid.UUID    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID        uuid.UUID    `gorm:"type:uuid;not null"`
	SalesOrderID    uuid.UUID    `gorm:"type:uuid;not null"`
	LineNo          int          `gorm:"type:int;not null"`
	ProductID       uuid.UUID    `gorm:"type:uuid;not null"`
	OrderedQty      float64      `gorm:"type:numeric(18,4);not null"`
	AllocatedQty    float64      `gorm:"type:numeric(18,4);default:0"`
	ShippedQty      float64      `gorm:"type:numeric(18,4);default:0"`
	DeliveredQty    float64      `gorm:"type:numeric(18,4);default:0"`
	CancelledQty    float64      `gorm:"type:numeric(18,4);default:0"`
	BackorderQty    float64      `gorm:"type:numeric(18,4);default:0"`
	LineStatus      LineStatus   `gorm:"type:smallint;default:0"`
	ProductSnapshot shared.JSONB `gorm:"type:jsonb"`
	UnitPrice       float64      `gorm:"type:numeric(18,4);default:0"`
	TaxAmount       float64      `gorm:"type:numeric(18,4);default:0"`
	DiscountAmount  float64      `gorm:"type:numeric(18,4);default:0"`
	ExtensionData   shared.JSONB `gorm:"type:jsonb"`
	CreatedAt       time.Time    `gorm:"type:timestamptz;default:now()"`
}

func (SalesOrderDetail) TableName() string { return "oms.oms_sales_order_details" }

// LineTotal returns the total value of this line.
func (d *SalesOrderDetail) LineTotal() float64 {
	return (d.OrderedQty * d.UnitPrice) + d.TaxAmount - d.DiscountAmount
}

// IsFullyShipped returns true when shipped_qty >= ordered_qty.
func (d *SalesOrderDetail) IsFullyShipped() bool {
	return d.ShippedQty >= d.OrderedQty-d.CancelledQty
}

func (d *SalesOrderDetail) RemainingQty() float64 {
	remaining := d.OrderedQty - d.DeliveredQty - d.CancelledQty
	if remaining < 0 {
		return 0
	}
	return remaining
}
