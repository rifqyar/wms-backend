// Package domain contains the OMS (Order Management System) aggregate roots.
package domain

import (
	"time"

	"github.com/rifqyar/wms-backend/internal/shared"
)

// OrderStatus represents the lifecycle state of a sales/purchase order.
type OrderStatus string

const (
	OrderStatusDraft      OrderStatus = "draft"
	OrderStatusConfirmed  OrderStatus = "confirmed"
	OrderStatusAllocated  OrderStatus = "allocated"
	OrderStatusPicking    OrderStatus = "picking"
	OrderStatusPacked     OrderStatus = "packed"
	OrderStatusShipped    OrderStatus = "shipped"
	OrderStatusDelivered  OrderStatus = "delivered"
	OrderStatusCancelled  OrderStatus = "cancelled"
	OrderStatusReturned   OrderStatus = "returned"
)

// OrderType distinguishes between outbound (sales) and inbound (purchase) orders.
type OrderType string

const (
	OrderTypeSales    OrderType = "sales"
	OrderTypePurchase OrderType = "purchase"
	OrderTypeTransfer OrderType = "transfer"
	OrderTypeReturn   OrderType = "return"
)

// Order is the OMS aggregate root.
type Order struct {
	shared.BaseAggregate

	OrderNumber   string      `gorm:"type:varchar(50);uniqueIndex:uix_tenant_order_no"`
	OrderType     OrderType   `gorm:"type:varchar(20);not null;index"`
	Status        OrderStatus `gorm:"type:varchar(20);default:'draft';index"`
	CustomerID    string      `gorm:"type:uuid;index"`
	CustomerName  string      `gorm:"type:varchar(255)"`
	SupplierID    string      `gorm:"type:uuid;index"`
	SupplierName  string      `gorm:"type:varchar(255)"`
	ShipTo        string      `gorm:"type:jsonb"`  // Address JSON
	BillTo        string      `gorm:"type:jsonb"`  // Address JSON
	Currency      string      `gorm:"type:varchar(3);default:'USD'"`
	TotalAmount   float64     `gorm:"type:decimal(18,4);default:0"`
	TaxAmount     float64     `gorm:"type:decimal(18,4);default:0"`
	Notes         string      `gorm:"type:text"`
	RequiredDate  *time.Time
	ConfirmedAt   *time.Time
	ShippedAt     *time.Time
	DeliveredAt   *time.Time
	CancelledAt   *time.Time
	ExternalRef   string      `gorm:"type:varchar(100)"` // e.g. ERP order number

	// Dynamic extension fields (schema-driven form data)
	ExtensionData []byte `gorm:"type:jsonb"`

	Lines []OrderLine `gorm:"foreignKey:OrderID"`
}

// TableName sets the GORM table name.
func (Order) TableName() string { return "oms_orders" }

// CanAllocate returns true if the order is in a state where stock can be allocated.
func (o *Order) CanAllocate() bool {
	return o.Status == OrderStatusConfirmed
}

// CanCancel returns true if the order can be cancelled.
func (o *Order) CanCancel() bool {
	return o.Status == OrderStatusDraft || o.Status == OrderStatusConfirmed
}

// TotalLineAmount recalculates the order total from its lines.
func (o *Order) TotalLineAmount() float64 {
	var total float64
	for _, line := range o.Lines {
		total += line.LineTotal()
	}
	return total
}

// ---- Order Line Entity -------------------------------------------------

// OrderLine represents a single line item within an order.
type OrderLine struct {
	ID           string  `gorm:"type:uuid;primaryKey"`
	OrderID      string  `gorm:"type:uuid;not null;index"`
	TenantID     shared.TenantID `gorm:"type:uuid;not null"`
	LineNumber   int     `gorm:"not null"`
	SKU          string  `gorm:"type:varchar(100);not null"`
	ProductID    string  `gorm:"type:uuid;not null"`
	ProductName  string  `gorm:"type:varchar(255)"`
	Quantity     float64 `gorm:"type:decimal(18,6);not null"`
	QtyFulfilled float64 `gorm:"type:decimal(18,6);default:0"`
	UOM          string  `gorm:"type:varchar(20);not null"`
	UnitPrice    float64 `gorm:"type:decimal(18,4);not null"`
	TaxRate      float64 `gorm:"type:decimal(5,4);default:0"`
	LotNumber    string  `gorm:"type:varchar(100)"`
	Notes        string  `gorm:"type:text"`
	CreatedAt    time.Time
}

// TableName sets the GORM table name.
func (OrderLine) TableName() string { return "oms_order_lines" }

// LineTotal returns the total value of this line (qty × unit_price).
func (l *OrderLine) LineTotal() float64 {
	return l.Quantity * l.UnitPrice
}

// TaxAmount returns the tax amount for this line.
func (l *OrderLine) TaxAmount() float64 {
	return l.LineTotal() * l.TaxRate
}

// IsFullyFulfilled returns true when qty_fulfilled >= quantity.
func (l *OrderLine) IsFullyFulfilled() bool {
	return l.QtyFulfilled >= l.Quantity
}
