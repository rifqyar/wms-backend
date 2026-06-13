package domain

import (
	"time"

	"github.com/google/uuid"
)

type Dashboard struct {
	OpenPurchaseOrders int64          `json:"open_purchase_orders"`
	PendingASN         int64          `json:"pending_asn"`
	InboundSchedule    int64          `json:"inbound_schedule"`
	SupplierReturns    int64          `json:"supplier_returns"`
	PerformanceScore   float64        `json:"performance_score"`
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

type PurchaseOrder struct {
	ID                  uuid.UUID  `json:"id"`
	PONo                string     `json:"po_no"`
	POStatus            int16      `json:"po_status"`
	POStatusName        string     `json:"po_status_name"`
	WarehouseID         *uuid.UUID `json:"warehouse_id,omitempty"`
	OrderDate           time.Time  `json:"order_date"`
	ExpectedArrivalDate *time.Time `json:"expected_arrival_date,omitempty"`
	TotalLines          int64      `json:"total_lines"`
	OrderedQty          float64    `json:"ordered_qty"`
	ReceivedQty         float64    `json:"received_qty"`
	OpenQty             float64    `json:"open_qty"`
	OrderValue          float64    `json:"order_value"`
	Lines               []POLine   `json:"lines,omitempty"`
}

type POLine struct {
	ID          uuid.UUID `json:"id"`
	LineNo      int       `json:"line_no"`
	ProductID   uuid.UUID `json:"product_id"`
	SKUCode     string    `json:"sku_code"`
	SKUName     string    `json:"sku_name"`
	OrderedQty  float64   `json:"ordered_qty"`
	ReceivedQty float64   `json:"received_qty"`
	OpenQty     float64   `json:"open_qty"`
	UnitPrice   float64   `json:"unit_price"`
	LineStatus  int16     `json:"line_status"`
}

type ASN struct {
	ID              uuid.UUID  `json:"id"`
	ASNNo           string     `json:"asn_no"`
	PurchaseOrderID *uuid.UUID `json:"purchase_order_id,omitempty"`
	PONo            string     `json:"po_no,omitempty"`
	WarehouseID     uuid.UUID  `json:"warehouse_id"`
	ExpectedArrival *time.Time `json:"expected_arrival,omitempty"`
	Carrier         string     `json:"carrier,omitempty"`
	Vehicle         string     `json:"vehicle,omitempty"`
	Driver          string     `json:"driver,omitempty"`
	ASNStatus       int16      `json:"asn_status"`
	ASNStatusName   string     `json:"asn_status_name"`
	CreatedAt       time.Time  `json:"created_at"`
	Items           []ASNItem  `json:"items,omitempty"`
	Documents       []Document `json:"documents,omitempty"`
}

type ASNItem struct {
	ProductID   uuid.UUID `json:"product_id"`
	SKUCode     string    `json:"sku_code"`
	SKUName     string    `json:"sku_name"`
	ExpectedQty float64   `json:"expected_qty"`
	BatchNo     string    `json:"batch_no,omitempty"`
	LotNo       string    `json:"lot_no,omitempty"`
	SerialNo    string    `json:"serial_no,omitempty"`
}

type CreateASNInput struct {
	PurchaseOrderID uuid.UUID            `json:"purchase_order_id"`
	ExpectedArrival *time.Time           `json:"expected_arrival"`
	Carrier         string               `json:"carrier"`
	Vehicle         string               `json:"vehicle"`
	Driver          string               `json:"driver"`
	Items           []CreateASNItemInput `json:"items"`
	DocumentIDs     []uuid.UUID          `json:"document_ids"`
}

type CreateASNItemInput struct {
	ProductID   uuid.UUID `json:"product_id"`
	ExpectedQty float64   `json:"expected_qty"`
	BatchNo     string    `json:"batch_no"`
	LotNo       string    `json:"lot_no"`
	SerialNo    string    `json:"serial_no"`
}

type Receiving struct {
	ID                  uuid.UUID  `json:"id"`
	ReceivingNo         string     `json:"receiving_no"`
	PurchaseOrderID     *uuid.UUID `json:"purchase_order_id,omitempty"`
	PONo                string     `json:"po_no,omitempty"`
	InboundID           uuid.UUID  `json:"inbound_id"`
	InboundNo           string     `json:"inbound_no"`
	WarehouseID         uuid.UUID  `json:"warehouse_id"`
	ReceivingStatus     int16      `json:"receiving_status"`
	ReceivingStatusName string     `json:"receiving_status_name"`
	ExpectedQty         float64    `json:"expected_qty"`
	AcceptedQty         float64    `json:"accepted_qty"`
	RejectedQty         float64    `json:"rejected_qty"`
	PendingQty          float64    `json:"pending_qty"`
	InspectionStatus    string     `json:"inspection_status"`
	ReceivedAt          *time.Time `json:"received_at,omitempty"`
	CreatedAt           time.Time  `json:"created_at"`
}

type SupplierReturn struct {
	ID               uuid.UUID  `json:"id"`
	ReturnNo         string     `json:"return_no"`
	ReturnStatus     int16      `json:"return_status"`
	ReturnStatusName string     `json:"return_status_name"`
	PurchaseOrderID  *uuid.UUID `json:"purchase_order_id,omitempty"`
	PONo             string     `json:"po_no,omitempty"`
	ShipmentNo       string     `json:"shipment_no,omitempty"`
	InspectionResult string     `json:"inspection_result,omitempty"`
	Disposition      string     `json:"disposition,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
}

type Performance struct {
	OnTimeDeliveryPct float64 `json:"on_time_delivery_pct"`
	ASNAccuracyPct    float64 `json:"asn_accuracy_pct"`
	FillRatePct       float64 `json:"fill_rate_pct"`
	DefectRatePct     float64 `json:"defect_rate_pct"`
	AvgLeadTimeDays   float64 `json:"avg_lead_time_days"`
	AcceptanceRatePct float64 `json:"acceptance_rate_pct"`
}

type Document struct {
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

type DocumentDownload struct {
	Document Document
	FilePath string
	FileName string
	MimeType string
}

type PortalAlert struct {
	ID              uuid.UUID `json:"id"`
	AlertType       string    `json:"alert_type"`
	Severity        string    `json:"severity"`
	EntityType      string    `json:"entity_type"`
	EntityID        string    `json:"entity_id"`
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	LastTriggeredAt time.Time `json:"last_triggered_at"`
	OccurrenceCount int       `json:"occurrence_count"`
}

type PortalNotification struct {
	ID        uuid.UUID `json:"id"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	IsRead    bool      `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}
