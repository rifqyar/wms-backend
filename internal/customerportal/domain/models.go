package domain

import (
	"time"

	"github.com/google/uuid"
)

type Dashboard struct {
	OpenOrders         int64          `json:"open_orders"`
	PendingShipments   int64          `json:"pending_shipments"`
	DeliveredOrders    int64          `json:"delivered_orders"`
	Backorders         int64          `json:"backorders"`
	OpenInvoices       int64          `json:"open_invoices"`
	OutstandingBalance float64        `json:"outstanding_balance"`
	RecentActivity     []ActivityItem `json:"recent_activity"`
	GeneratedAt        time.Time      `json:"generated_at"`
}

type ActivityItem struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	OccurredAt  time.Time `json:"occurred_at"`
}

type OrderSummary struct {
	ID                uuid.UUID  `json:"id"`
	OrderNo           string     `json:"order_no"`
	OrderStatus       int16      `json:"order_status"`
	OrderStatusName   string     `json:"order_status_name"`
	OrderDate         time.Time  `json:"order_date"`
	RequestedShipDate *time.Time `json:"requested_ship_date,omitempty"`
	WarehouseID       *uuid.UUID `json:"warehouse_id,omitempty"`
	TotalLines        int64      `json:"total_lines"`
	OrderedQty        float64    `json:"ordered_qty"`
	AllocatedQty      float64    `json:"allocated_qty"`
	ShippedQty        float64    `json:"shipped_qty"`
	DeliveredQty      float64    `json:"delivered_qty"`
	BackorderQty      float64    `json:"backorder_qty"`
	OrderValue        float64    `json:"order_value"`
}

type OrderDetail struct {
	OrderSummary
	CustomerID      uuid.UUID   `json:"customer_id"`
	CustomerCode    string      `json:"customer_code"`
	InvoiceStatus   int16       `json:"invoice_status"`
	PaymentStatus   int16       `json:"payment_status"`
	PriorityLevel   int16       `json:"priority_level"`
	SLADeadline     *time.Time  `json:"sla_deadline,omitempty"`
	DeliveryAddress []byte      `json:"delivery_address,omitempty"`
	BillingAddress  []byte      `json:"billing_address,omitempty"`
	Lines           []OrderLine `json:"lines"`
}

type OrderLine struct {
	ID              uuid.UUID `json:"id"`
	LineNo          int       `json:"line_no"`
	ProductID       uuid.UUID `json:"product_id"`
	OrderedQty      float64   `json:"ordered_qty"`
	AllocatedQty    float64   `json:"allocated_qty"`
	ShippedQty      float64   `json:"shipped_qty"`
	DeliveredQty    float64   `json:"delivered_qty"`
	CancelledQty    float64   `json:"cancelled_qty"`
	BackorderQty    float64   `json:"backorder_qty"`
	LineStatus      int16     `json:"line_status"`
	LineStatusName  string    `json:"line_status_name"`
	UnitPrice       float64   `json:"unit_price"`
	TaxAmount       float64   `json:"tax_amount"`
	DiscountAmount  float64   `json:"discount_amount"`
	LineValue       float64   `json:"line_value"`
	ProductSnapshot []byte    `json:"product_snapshot,omitempty"`
}

type Shipment struct {
	ID                uuid.UUID       `json:"id"`
	ShipmentNo        string          `json:"shipment_no"`
	SalesOrderID      *uuid.UUID      `json:"sales_order_id,omitempty"`
	OrderNo           string          `json:"order_no,omitempty"`
	CarrierID         *uuid.UUID      `json:"carrier_id,omitempty"`
	CarrierName       string          `json:"carrier"`
	TrackingNumber    string          `json:"tracking_number"`
	TrackingURL       string          `json:"tracking_url,omitempty"`
	CurrentStatus     int16           `json:"current_status"`
	CurrentStatusName string          `json:"current_status_name"`
	ETA               *time.Time      `json:"eta,omitempty"`
	DeliveryHistory   []ShipmentEvent `json:"delivery_history"`
	CreatedAt         time.Time       `json:"created_at"`
}

type ShipmentEvent struct {
	Status     string     `json:"status"`
	OccurredAt *time.Time `json:"occurred_at,omitempty"`
}

type InventorySummary struct {
	TotalSKU      int64                    `json:"total_sku"`
	QtyOnHand     float64                  `json:"qty_on_hand"`
	AvailableQty  float64                  `json:"available_qty"`
	AllocatedQty  float64                  `json:"allocated_qty"`
	QuarantineQty float64                  `json:"quarantine_qty"`
	ByWarehouse   []InventoryWarehouseLine `json:"by_warehouse"`
	ByStatus      []InventoryStatusLine    `json:"by_status"`
	GeneratedAt   time.Time                `json:"generated_at"`
}

type InventoryWarehouseLine struct {
	WarehouseID   uuid.UUID `json:"warehouse_id"`
	WarehouseCode string    `json:"warehouse_code"`
	WarehouseName string    `json:"warehouse_name"`
	QtyOnHand     float64   `json:"qty_on_hand"`
	AvailableQty  float64   `json:"available_qty"`
	AllocatedQty  float64   `json:"allocated_qty"`
	QuarantineQty float64   `json:"quarantine_qty"`
}

type InventoryStatusLine struct {
	InventoryStatus int16   `json:"inventory_status"`
	StatusCode      string  `json:"status_code"`
	StatusName      string  `json:"status_name"`
	QtyOnHand       float64 `json:"qty_on_hand"`
	AvailableQty    float64 `json:"available_qty"`
	AllocatedQty    float64 `json:"allocated_qty"`
}

type InventorySKU struct {
	WarehouseID      uuid.UUID  `json:"warehouse_id"`
	WarehouseCode    string     `json:"warehouse_code"`
	ProductID        uuid.UUID  `json:"product_id"`
	SKUCode          string     `json:"sku_code"`
	SKUName          string     `json:"sku_name"`
	InventoryStatus  int16      `json:"inventory_status"`
	StatusName       string     `json:"status_name"`
	QtyOnHand        float64    `json:"qty_on_hand"`
	AvailableQty     float64    `json:"available_qty"`
	AllocatedQty     float64    `json:"allocated_qty"`
	QuarantineQty    float64    `json:"quarantine_qty"`
	OldestExpiryDate *time.Time `json:"oldest_expiry_date,omitempty"`
}

type CustomerInvoice struct {
	ID                uuid.UUID  `json:"id"`
	InvoiceNo         string     `json:"invoice_no"`
	SalesOrderID      uuid.UUID  `json:"sales_order_id"`
	OrderNo           string     `json:"order_no"`
	ShipmentID        *uuid.UUID `json:"shipment_id,omitempty"`
	ShipmentNo        string     `json:"shipment_no,omitempty"`
	InvoiceStatus     string     `json:"invoice_status"`
	CurrencyCode      string     `json:"currency_code"`
	SubtotalAmount    float64    `json:"subtotal_amount"`
	DiscountAmount    float64    `json:"discount_amount"`
	TaxAmount         float64    `json:"tax_amount"`
	TotalAmount       float64    `json:"total_amount"`
	PaidAmount        float64    `json:"paid_amount"`
	OutstandingAmount float64    `json:"outstanding_amount"`
	IssuedAt          *time.Time `json:"issued_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
}

type CustomerDocument struct {
	ID               uuid.UUID  `json:"id"`
	DocumentType     string     `json:"document_type"`
	DocumentNo       string     `json:"document_no"`
	ReferenceType    string     `json:"reference_type"`
	ReferenceID      uuid.UUID  `json:"reference_id"`
	FileName         string     `json:"file_name,omitempty"`
	MimeType         string     `json:"mime_type,omitempty"`
	FileSize         int64      `json:"file_size,omitempty"`
	GenerationStatus string     `json:"generation_status"`
	GeneratedAt      time.Time  `json:"generated_at"`
	DownloadedAt     *time.Time `json:"downloaded_at,omitempty"`
}

type CustomerDocumentDownload struct {
	Document CustomerDocument
	FilePath string
	FileName string
	MimeType string
}
