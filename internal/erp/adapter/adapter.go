package adapter

import (
	"context"
	"encoding/json"
	"time"

	"github.com/rifqyar/wms-backend/internal/erp/domain"
)

type ERPAdapter interface {
	TestConnection(ctx context.Context) (*ConnectionResult, error)
	PullPurchaseOrders(ctx context.Context) ([]PurchaseOrder, error)
	PullDeliveryOrders(ctx context.Context) ([]DeliveryOrder, error)
	PushGoodsReceipt(ctx context.Context, receipt GoodsReceipt) (*PushResult, error)
	PushProofOfDelivery(ctx context.Context, pod ProofOfDelivery) (*PushResult, error)
	PullMasterData(ctx context.Context) (*MasterData, error)
	MapExternalDocument(ctx context.Context, objectType string, payload json.RawMessage) (*MappedDocument, error)
}

type IncrementalERPAdapter interface {
	PullPurchaseOrdersDelta(ctx context.Context, opts PullOptions) (*PullResult[PurchaseOrder], error)
	PullDeliveryOrdersDelta(ctx context.Context, opts PullOptions) (*PullResult[DeliveryOrder], error)
}

type PullOptions struct {
	Since             *time.Time `json:"since,omitempty"`
	OverlapMinutes    int        `json:"overlap_minutes,omitempty"`
	BatchSize         int        `json:"batch_size,omitempty"`
	MaxPages          int        `json:"max_pages,omitempty"`
	Cursor            string     `json:"cursor,omitempty"`
	ContinuationToken string     `json:"continuation_token,omitempty"`
	FullResync        bool       `json:"full_resync,omitempty"`
}

type PullResult[T any] struct {
	Documents         []T        `json:"documents"`
	NextCursor        string     `json:"next_cursor,omitempty"`
	ContinuationToken string     `json:"continuation_token,omitempty"`
	HighWaterMark     *time.Time `json:"high_water_mark,omitempty"`
	HasMore           bool       `json:"has_more"`
}

type ConnectionConfig struct {
	TenantID           string
	ERPType            domain.ERPType
	BaseURL            string
	CompanyDatabase    string
	Username           string
	PasswordSecret     string
	AuthenticationMode domain.AuthMode
	TimeoutSeconds     int
	MockMode           bool
	EndpointMapping    map[string]string
	FieldMapping       map[string]map[string]string
	PayloadTemplate    map[string]any
	ObjectMapping      map[string]string
	Headers            map[string]string
}

type ConnectionResult struct {
	Status      string         `json:"status"`
	Message     string         `json:"message"`
	ERPType     domain.ERPType `json:"erp_type"`
	Endpoint    string         `json:"endpoint,omitempty"`
	Permissions string         `json:"permissions"`
	LatencyMS   int64          `json:"latency_ms"`
	Sandbox     bool           `json:"sandbox"`
}

type DocumentLine struct {
	LineNo         int      `json:"line_no"`
	ExternalLineNo int      `json:"external_line_no,omitempty"`
	BaseLine       int      `json:"base_line,omitempty"`
	ItemCode       string   `json:"item_code"`
	WarehouseCode  string   `json:"warehouse_code"`
	Quantity       float64  `json:"qty"`
	UOM            string   `json:"uom,omitempty"`
	BatchNumbers   []string `json:"batch_numbers,omitempty"`
	SerialNumbers  []string `json:"serial_numbers,omitempty"`
}

type PurchaseOrder struct {
	DocEntry          string         `json:"doc_entry"`
	DocNo             string         `json:"doc_no"`
	SupplierCode      string         `json:"supplier_code"`
	WarehouseCode     string         `json:"warehouse_code,omitempty"`
	CorrelationID     string         `json:"correlation_id,omitempty"`
	IdempotencyKey    string         `json:"idempotency_key,omitempty"`
	ExternalUpdatedAt *time.Time     `json:"external_updated_at,omitempty"`
	ExternalStatus    string         `json:"external_status,omitempty"`
	ExpectedDate      time.Time      `json:"expected_date"`
	Lines             []DocumentLine `json:"lines"`
	Raw               map[string]any `json:"raw,omitempty"`
}

type DeliveryOrder struct {
	DocEntry          string         `json:"doc_entry"`
	DocNo             string         `json:"doc_no"`
	CustomerCode      string         `json:"customer_code"`
	WarehouseCode     string         `json:"warehouse_code,omitempty"`
	CorrelationID     string         `json:"correlation_id,omitempty"`
	IdempotencyKey    string         `json:"idempotency_key,omitempty"`
	ExternalUpdatedAt *time.Time     `json:"external_updated_at,omitempty"`
	ExternalStatus    string         `json:"external_status,omitempty"`
	DeliveryDate      time.Time      `json:"delivery_date"`
	Lines             []DocumentLine `json:"lines"`
	Raw               map[string]any `json:"raw,omitempty"`
}

type GoodsReceipt struct {
	ExternalDocEntry string         `json:"external_doc_entry,omitempty"`
	ExternalDocNo    string         `json:"external_doc_no"`
	ReceiptNo        string         `json:"receipt_no"`
	WarehouseID      string         `json:"warehouse_id,omitempty"`
	WarehouseCode    string         `json:"warehouse_code,omitempty"`
	CorrelationID    string         `json:"correlation_id,omitempty"`
	IdempotencyKey   string         `json:"idempotency_key,omitempty"`
	PostingDate      time.Time      `json:"posting_date"`
	Lines            []DocumentLine `json:"lines"`
	Reference        string         `json:"reference,omitempty"`
}

type ProofOfDelivery struct {
	ExternalDocEntry  string         `json:"external_doc_entry,omitempty"`
	ExternalDocNo     string         `json:"external_doc_no"`
	PODNo             string         `json:"pod_no"`
	ShipmentNo        string         `json:"shipment_no,omitempty"`
	WarehouseID       string         `json:"warehouse_id,omitempty"`
	WarehouseCode     string         `json:"warehouse_code,omitempty"`
	CorrelationID     string         `json:"correlation_id,omitempty"`
	IdempotencyKey    string         `json:"idempotency_key,omitempty"`
	DeliveredAt       time.Time      `json:"delivered_at"`
	RecipientName     string         `json:"recipient_name"`
	RecipientPhone    string         `json:"recipient_phone,omitempty"`
	Status            string         `json:"status"`
	DeliveryNotes     string         `json:"delivery_notes,omitempty"`
	AttachmentRef     string         `json:"attachment_ref,omitempty"`
	Exceptions        []string       `json:"exceptions,omitempty"`
	DeliveredLines    []DocumentLine `json:"delivered_lines,omitempty"`
	AvolexShipmentRef string         `json:"avolex_shipment_ref,omitempty"`
}

type PushResult struct {
	ExternalDocNo string         `json:"external_doc_no"`
	Accepted      bool           `json:"accepted"`
	Message       string         `json:"message"`
	ERPReference  string         `json:"erp_reference"`
	ERPType       domain.ERPType `json:"erp_type"`
}

type MasterData struct {
	Items      []map[string]any `json:"items"`
	Customers  []map[string]any `json:"customers"`
	Suppliers  []map[string]any `json:"suppliers"`
	Warehouses []map[string]any `json:"warehouses"`
}

type MappedDocument struct {
	ObjectType string          `json:"object_type"`
	Payload    json.RawMessage `json:"payload"`
}

func New(cfg ConnectionConfig) ERPAdapter {
	switch cfg.ERPType {
	case domain.ERPTypeMock:
		return NewMockERP(cfg)
	case domain.ERPTypeGenericREST:
		return NewGenericREST(cfg)
	default:
		return NewSAPB1(cfg)
	}
}
