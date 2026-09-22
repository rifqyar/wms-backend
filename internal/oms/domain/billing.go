package domain

import (
	"time"

	"github.com/google/uuid"
)

type ARInvoiceStatus string

const (
	ARInvoiceStatusDraft         ARInvoiceStatus = "DRAFT"
	ARInvoiceStatusGenerated     ARInvoiceStatus = "GENERATED"
	ARInvoiceStatusApproved      ARInvoiceStatus = "APPROVED"
	ARInvoiceStatusSent          ARInvoiceStatus = "SENT"
	ARInvoiceStatusPartiallyPaid ARInvoiceStatus = "PARTIALLY_PAID"
	ARInvoiceStatusPaid          ARInvoiceStatus = "PAID"
	ARInvoiceStatusCancelled     ARInvoiceStatus = "CANCELLED"
)

type VendorBillStatus string

const (
	VendorBillStatusDraft     VendorBillStatus = "DRAFT"
	VendorBillStatusReceived  VendorBillStatus = "RECEIVED"
	VendorBillStatusMatching  VendorBillStatus = "MATCHING"
	VendorBillStatusMatched   VendorBillStatus = "MATCHED"
	VendorBillStatusMismatch  VendorBillStatus = "MISMATCH"
	VendorBillStatusApproved  VendorBillStatus = "APPROVED"
	VendorBillStatusRejected  VendorBillStatus = "REJECTED"
	VendorBillStatusPaid      VendorBillStatus = "PAID"
	VendorBillStatusCancelled VendorBillStatus = "CANCELLED"
)

type MatchingStatus string

const (
	MatchingStatusPending               MatchingStatus = "PENDING"
	MatchingStatusMatched               MatchingStatus = "MATCHED"
	MatchingStatusMismatch              MatchingStatus = "MISMATCH"
	MatchingStatusApprovedWithException MatchingStatus = "APPROVED_WITH_EXCEPTION"
	MatchingStatusRejected              MatchingStatus = "REJECTED"
)

type MatchingResultCode string

const (
	MatchingResultMatched       MatchingResultCode = "MATCHED"
	MatchingResultQtyMismatch   MatchingResultCode = "QTY_MISMATCH"
	MatchingResultPriceMismatch MatchingResultCode = "PRICE_MISMATCH"
	MatchingResultOverBilled    MatchingResultCode = "OVER_BILLED"
	MatchingResultUnderReceived MatchingResultCode = "UNDER_RECEIVED"
	MatchingResultTaxMismatch   MatchingResultCode = "TAX_MISMATCH"
)

type InvoiceNumberSequence struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID     uuid.UUID `gorm:"type:uuid;not null"`
	DocumentType string    `gorm:"type:varchar(20);not null"`
	Prefix       string    `gorm:"type:varchar(20);not null"`
	FiscalYear   int       `gorm:"not null"`
	NextNumber   int64     `gorm:"not null;default:1"`
	CreatedAt    time.Time `gorm:"type:timestamptz;default:now()"`
	UpdatedAt    time.Time `gorm:"type:timestamptz;default:now()"`
}

func (InvoiceNumberSequence) TableName() string { return "oms.invoice_number_sequences" }

type ARInvoice struct {
	ID                   uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID             uuid.UUID       `gorm:"type:uuid;not null" json:"tenant_id"`
	InvoiceNo            string          `gorm:"type:varchar(50);not null" json:"invoice_no"`
	SalesOrderID         uuid.UUID       `gorm:"type:uuid;not null" json:"sales_order_id"`
	OrderNo              string          `gorm:"type:varchar(50);not null" json:"order_no"`
	ShipmentID           *uuid.UUID      `gorm:"type:uuid" json:"shipment_id,omitempty"`
	ShipmentNo           string          `gorm:"type:varchar(50)" json:"shipment_no,omitempty"`
	BillToID             *uuid.UUID      `gorm:"type:uuid" json:"bill_to_id,omitempty"`
	BillToCode           string          `gorm:"type:varchar(50)" json:"bill_to_code,omitempty"`
	CustomerID           uuid.UUID       `gorm:"type:uuid;not null" json:"customer_id"`
	CustomerCode         string          `gorm:"type:varchar(50)" json:"customer_code,omitempty"`
	CustomerName         string          `gorm:"type:varchar(200)" json:"customer_name,omitempty"`
	SoldToCode           string          `gorm:"type:varchar(50)" json:"sold_to_code,omitempty"`
	ShipToCode           string          `gorm:"type:varchar(50)" json:"ship_to_code,omitempty"`
	BillingAddress       []byte          `gorm:"type:jsonb;not null;default:'{}'" json:"billing_address,omitempty"`
	ShippingAddress      []byte          `gorm:"type:jsonb;not null;default:'{}'" json:"shipping_address,omitempty"`
	InvoiceStatus        ARInvoiceStatus `gorm:"type:varchar(30);not null;default:'GENERATED'" json:"invoice_status"`
	CurrencyCode         string          `gorm:"type:varchar(3);not null;default:'IDR'" json:"currency_code"`
	SubtotalAmount       float64         `gorm:"type:numeric(18,4);not null;default:0" json:"subtotal_amount"`
	DiscountAmount       float64         `gorm:"type:numeric(18,4);not null;default:0" json:"discount_amount"`
	TaxAmount            float64         `gorm:"type:numeric(18,4);not null;default:0" json:"tax_amount"`
	TotalAmount          float64         `gorm:"type:numeric(18,4);not null;default:0" json:"total_amount"`
	PaidAmount           float64         `gorm:"type:numeric(18,4);not null;default:0" json:"paid_amount"`
	CalculationBreakdown []byte          `gorm:"type:jsonb;not null;default:'{}'" json:"calculation_breakdown"`
	IdempotencyKey       string          `gorm:"type:varchar(150);not null" json:"idempotency_key"`
	IssuedAt             *time.Time      `gorm:"type:timestamptz" json:"issued_at,omitempty"`
	DueAt                *time.Time      `gorm:"type:timestamptz" json:"due_at,omitempty"`
	PaymentTerms         string          `gorm:"type:varchar(100)" json:"payment_terms,omitempty"`
	Notes                string          `gorm:"type:text" json:"notes,omitempty"`
	ApprovedAt           *time.Time      `gorm:"type:timestamptz" json:"approved_at,omitempty"`
	ApprovedBy           *uuid.UUID      `gorm:"type:uuid" json:"approved_by,omitempty"`
	CancelledAt          *time.Time      `gorm:"type:timestamptz" json:"cancelled_at,omitempty"`
	CancelledBy          *uuid.UUID      `gorm:"type:uuid" json:"cancelled_by,omitempty"`
	CancelReason         string          `gorm:"type:text" json:"cancel_reason,omitempty"`
	PDFDocumentID        *uuid.UUID      `gorm:"type:uuid" json:"pdf_document_id,omitempty"`
	PDFStatus            string          `gorm:"type:varchar(30);not null;default:'PENDING'" json:"pdf_status"`
	PDFGeneratedAt       *time.Time      `gorm:"type:timestamptz" json:"pdf_generated_at,omitempty"`
	PDFError             string          `gorm:"type:text" json:"pdf_error,omitempty"`
	PaidAt               *time.Time      `gorm:"type:timestamptz" json:"paid_at,omitempty"`
	CreatedBy            *uuid.UUID      `gorm:"type:uuid" json:"created_by,omitempty"`
	CreatedAt            time.Time       `gorm:"type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt            time.Time       `gorm:"type:timestamptz;default:now()" json:"updated_at"`
	Lines                []ARInvoiceLine `gorm:"foreignKey:ARInvoiceID" json:"lines,omitempty"`
}

func (ARInvoice) TableName() string { return "oms.ar_invoices" }

type ARInvoiceLine struct {
	ID                   uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID             uuid.UUID  `gorm:"type:uuid;not null" json:"tenant_id"`
	ARInvoiceID          uuid.UUID  `gorm:"type:uuid;not null" json:"ar_invoice_id"`
	SalesOrderDetailID   uuid.UUID  `gorm:"type:uuid;not null" json:"sales_order_detail_id"`
	ShipmentDetailID     *uuid.UUID `gorm:"type:uuid" json:"shipment_detail_id,omitempty"`
	LineNo               int        `gorm:"not null" json:"line_no"`
	ProductID            uuid.UUID  `gorm:"type:uuid;not null" json:"product_id"`
	ProductCode          string     `gorm:"type:varchar(80)" json:"product_code,omitempty"`
	Description          string     `gorm:"type:text" json:"description,omitempty"`
	UOM                  string     `gorm:"type:varchar(30)" json:"uom,omitempty"`
	ShippedQty           float64    `gorm:"type:numeric(18,4);not null" json:"shipped_qty"`
	InvoicedQty          float64    `gorm:"type:numeric(18,4);not null" json:"invoiced_qty"`
	UnitPrice            float64    `gorm:"type:numeric(18,4);not null;default:0" json:"unit_price"`
	DiscountAmount       float64    `gorm:"type:numeric(18,4);not null;default:0" json:"discount_amount"`
	TaxAmount            float64    `gorm:"type:numeric(18,4);not null;default:0" json:"tax_amount"`
	LineTotal            float64    `gorm:"type:numeric(18,4);not null;default:0" json:"line_total"`
	CalculationBreakdown []byte     `gorm:"type:jsonb;not null;default:'{}'" json:"calculation_breakdown"`
	CreatedAt            time.Time  `gorm:"type:timestamptz;default:now()" json:"created_at"`
}

func (ARInvoiceLine) TableName() string { return "oms.ar_invoice_lines" }

type VendorBill struct {
	ID                   uuid.UUID               `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID             uuid.UUID               `gorm:"type:uuid;not null" json:"tenant_id"`
	BillNo               string                  `gorm:"type:varchar(50);not null" json:"bill_no"`
	SupplierInvoiceNo    string                  `gorm:"type:varchar(80);not null" json:"supplier_invoice_no"`
	PurchaseOrderID      uuid.UUID               `gorm:"type:uuid;not null" json:"purchase_order_id"`
	PONo                 string                  `gorm:"type:varchar(50);not null" json:"po_no"`
	InboundHeaderID      *uuid.UUID              `gorm:"type:uuid" json:"inbound_header_id,omitempty"`
	InboundNo            string                  `gorm:"type:varchar(50)" json:"inbound_no,omitempty"`
	SupplierID           uuid.UUID               `gorm:"type:uuid;not null" json:"supplier_id"`
	SupplierCode         string                  `gorm:"type:varchar(50)" json:"supplier_code,omitempty"`
	BillStatus           VendorBillStatus        `gorm:"type:varchar(30);not null;default:'RECEIVED'" json:"bill_status"`
	MatchingStatus       MatchingStatus          `gorm:"type:varchar(30);not null;default:'PENDING'" json:"matching_status"`
	CurrencyCode         string                  `gorm:"type:varchar(3);not null;default:'IDR'" json:"currency_code"`
	SubtotalAmount       float64                 `gorm:"type:numeric(18,4);not null;default:0" json:"subtotal_amount"`
	DiscountAmount       float64                 `gorm:"type:numeric(18,4);not null;default:0" json:"discount_amount"`
	TaxAmount            float64                 `gorm:"type:numeric(18,4);not null;default:0" json:"tax_amount"`
	TotalAmount          float64                 `gorm:"type:numeric(18,4);not null;default:0" json:"total_amount"`
	PaidAmount           float64                 `gorm:"type:numeric(18,4);not null;default:0" json:"paid_amount"`
	QtyTolerance         float64                 `gorm:"type:numeric(18,4);not null;default:0" json:"qty_tolerance"`
	PriceTolerancePct    float64                 `gorm:"type:numeric(9,4);not null;default:0" json:"price_tolerance_pct"`
	CalculationBreakdown []byte                  `gorm:"type:jsonb;not null;default:'{}'" json:"calculation_breakdown"`
	ReceivedAt           *time.Time              `gorm:"type:timestamptz" json:"received_at,omitempty"`
	ApprovedAt           *time.Time              `gorm:"type:timestamptz" json:"approved_at,omitempty"`
	ApprovedBy           *uuid.UUID              `gorm:"type:uuid" json:"approved_by,omitempty"`
	RejectedAt           *time.Time              `gorm:"type:timestamptz" json:"rejected_at,omitempty"`
	RejectedBy           *uuid.UUID              `gorm:"type:uuid" json:"rejected_by,omitempty"`
	RejectReason         string                  `gorm:"type:text" json:"reject_reason,omitempty"`
	PaidAt               *time.Time              `gorm:"type:timestamptz" json:"paid_at,omitempty"`
	CreatedBy            *uuid.UUID              `gorm:"type:uuid" json:"created_by,omitempty"`
	CreatedAt            time.Time               `gorm:"type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt            time.Time               `gorm:"type:timestamptz;default:now()" json:"updated_at"`
	Lines                []VendorBillLine        `gorm:"foreignKey:APVendorBillID" json:"lines,omitempty"`
	MatchingResults      []InvoiceMatchingResult `gorm:"foreignKey:APVendorBillID" json:"matching_results,omitempty"`
}

func (VendorBill) TableName() string { return "oms.ap_vendor_bills" }

type VendorBillLine struct {
	ID                    uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID              uuid.UUID  `gorm:"type:uuid;not null" json:"tenant_id"`
	APVendorBillID        uuid.UUID  `gorm:"type:uuid;not null;column:ap_vendor_bill_id" json:"ap_vendor_bill_id"`
	PurchaseOrderDetailID *uuid.UUID `gorm:"type:uuid" json:"purchase_order_detail_id,omitempty"`
	LineNo                int        `gorm:"not null" json:"line_no"`
	ProductID             uuid.UUID  `gorm:"type:uuid;not null" json:"product_id"`
	ProductCode           string     `gorm:"type:varchar(80)" json:"product_code,omitempty"`
	Description           string     `gorm:"type:text" json:"description,omitempty"`
	POQty                 float64    `gorm:"type:numeric(18,4);not null;default:0;column:po_qty" json:"po_qty"`
	ReceivedQty           float64    `gorm:"type:numeric(18,4);not null;default:0" json:"received_qty"`
	InvoiceQty            float64    `gorm:"type:numeric(18,4);not null" json:"invoice_qty"`
	POUnitPrice           float64    `gorm:"type:numeric(18,4);not null;default:0;column:po_unit_price" json:"po_unit_price"`
	InvoiceUnitPrice      float64    `gorm:"type:numeric(18,4);not null;default:0" json:"invoice_unit_price"`
	DiscountAmount        float64    `gorm:"type:numeric(18,4);not null;default:0" json:"discount_amount"`
	TaxAmount             float64    `gorm:"type:numeric(18,4);not null;default:0" json:"tax_amount"`
	LineTotal             float64    `gorm:"type:numeric(18,4);not null;default:0" json:"line_total"`
	CalculationBreakdown  []byte     `gorm:"type:jsonb;not null;default:'{}'" json:"calculation_breakdown"`
	CreatedAt             time.Time  `gorm:"type:timestamptz;default:now()" json:"created_at"`
}

func (VendorBillLine) TableName() string { return "oms.ap_vendor_bill_lines" }

type InvoiceMatchingResult struct {
	ID                 uuid.UUID          `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID           uuid.UUID          `gorm:"type:uuid;not null" json:"tenant_id"`
	APVendorBillID     uuid.UUID          `gorm:"type:uuid;not null;column:ap_vendor_bill_id" json:"ap_vendor_bill_id"`
	APVendorBillLineID *uuid.UUID         `gorm:"type:uuid;column:ap_vendor_bill_line_id" json:"ap_vendor_bill_line_id,omitempty"`
	MatchingStatus     MatchingStatus     `gorm:"type:varchar(30);not null" json:"matching_status"`
	ResultCode         MatchingResultCode `gorm:"type:varchar(40);not null" json:"result_code"`
	Severity           string             `gorm:"type:varchar(20);not null;default:'INFO'" json:"severity"`
	Details            []byte             `gorm:"type:jsonb;not null;default:'{}'" json:"details"`
	ToleranceSnapshot  []byte             `gorm:"type:jsonb;not null;default:'{}'" json:"tolerance_snapshot"`
	CreatedBy          *uuid.UUID         `gorm:"type:uuid" json:"created_by,omitempty"`
	CreatedAt          time.Time          `gorm:"type:timestamptz;default:now()" json:"created_at"`
}

func (InvoiceMatchingResult) TableName() string { return "oms.invoice_matching_results" }

type InvoiceEvent struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID  `gorm:"type:uuid;not null" json:"tenant_id"`
	InvoiceType  string     `gorm:"type:varchar(10);not null" json:"invoice_type"`
	InvoiceID    uuid.UUID  `gorm:"type:uuid;not null" json:"invoice_id"`
	EventType    string     `gorm:"type:varchar(100);not null" json:"event_type"`
	EventPayload []byte     `gorm:"type:jsonb;not null;default:'{}'" json:"event_payload"`
	CreatedBy    *uuid.UUID `gorm:"type:uuid" json:"created_by,omitempty"`
	CreatedAt    time.Time  `gorm:"type:timestamptz;default:now()" json:"created_at"`
}

func (InvoiceEvent) TableName() string { return "oms.invoice_events" }

type InvoiceApproval struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID        uuid.UUID  `gorm:"type:uuid;not null" json:"tenant_id"`
	InvoiceType     string     `gorm:"type:varchar(10);not null" json:"invoice_type"`
	InvoiceID       uuid.UUID  `gorm:"type:uuid;not null" json:"invoice_id"`
	ApprovalStatus  string     `gorm:"type:varchar(30);not null;default:'PENDING'" json:"approval_status"`
	ApprovalLevel   int        `gorm:"not null;default:1" json:"approval_level"`
	ApproverID      *uuid.UUID `gorm:"type:uuid" json:"approver_id,omitempty"`
	DecisionReason  string     `gorm:"type:text" json:"decision_reason,omitempty"`
	DecisionPayload []byte     `gorm:"type:jsonb;not null;default:'{}'" json:"decision_payload"`
	DecidedAt       *time.Time `gorm:"type:timestamptz" json:"decided_at,omitempty"`
	CreatedBy       *uuid.UUID `gorm:"type:uuid" json:"created_by,omitempty"`
	CreatedAt       time.Time  `gorm:"type:timestamptz;default:now()" json:"created_at"`
}

func (InvoiceApproval) TableName() string { return "oms.invoice_approvals" }

type TaxRule struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID      uuid.UUID  `gorm:"type:uuid;not null" json:"tenant_id"`
	RuleCode      string     `gorm:"type:varchar(50);not null" json:"rule_code"`
	RuleName      string     `gorm:"type:varchar(150);not null" json:"rule_name"`
	TaxType       string     `gorm:"type:varchar(30);not null;default:'VAT'" json:"tax_type"`
	Rate          float64    `gorm:"type:numeric(9,4);not null;default:0" json:"rate"`
	IsTaxExempt   bool       `gorm:"not null;default:false" json:"is_tax_exempt"`
	CustomerCode  string     `gorm:"type:varchar(50)" json:"customer_code,omitempty"`
	ProductCode   string     `gorm:"type:varchar(80)" json:"product_code,omitempty"`
	CategoryCode  string     `gorm:"type:varchar(80)" json:"category_code,omitempty"`
	WarehouseCode string     `gorm:"type:varchar(50)" json:"warehouse_code,omitempty"`
	Priority      int        `gorm:"not null;default:100" json:"priority"`
	EffectiveFrom time.Time  `gorm:"type:date;not null" json:"effective_from"`
	EffectiveTo   *time.Time `gorm:"type:date" json:"effective_to,omitempty"`
	IsActive      bool       `gorm:"not null;default:true" json:"is_active"`
	CreatedBy     *uuid.UUID `gorm:"type:uuid" json:"created_by,omitempty"`
	CreatedAt     time.Time  `gorm:"type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt     time.Time  `gorm:"type:timestamptz;default:now()" json:"updated_at"`
}

func (TaxRule) TableName() string { return "oms.tax_rules" }

type DiscountRule struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID      uuid.UUID  `gorm:"type:uuid;not null" json:"tenant_id"`
	RuleCode      string     `gorm:"type:varchar(50);not null" json:"rule_code"`
	RuleName      string     `gorm:"type:varchar(150);not null" json:"rule_name"`
	DiscountType  string     `gorm:"type:varchar(30);not null" json:"discount_type"`
	DiscountScope string     `gorm:"type:varchar(30);not null" json:"discount_scope"`
	Rate          float64    `gorm:"type:numeric(9,4);not null;default:0" json:"rate"`
	Amount        float64    `gorm:"type:numeric(18,4);not null;default:0" json:"amount"`
	MinQty        *float64   `gorm:"type:numeric(18,4)" json:"min_qty,omitempty"`
	MinAmount     *float64   `gorm:"type:numeric(18,4)" json:"min_amount,omitempty"`
	CustomerCode  string     `gorm:"type:varchar(50)" json:"customer_code,omitempty"`
	ProductCode   string     `gorm:"type:varchar(80)" json:"product_code,omitempty"`
	CategoryCode  string     `gorm:"type:varchar(80)" json:"category_code,omitempty"`
	PromoCode     string     `gorm:"type:varchar(50)" json:"promo_code,omitempty"`
	Priority      int        `gorm:"not null;default:100" json:"priority"`
	EffectiveFrom time.Time  `gorm:"type:date;not null" json:"effective_from"`
	EffectiveTo   *time.Time `gorm:"type:date" json:"effective_to,omitempty"`
	IsActive      bool       `gorm:"not null;default:true" json:"is_active"`
	CreatedBy     *uuid.UUID `gorm:"type:uuid" json:"created_by,omitempty"`
	CreatedAt     time.Time  `gorm:"type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt     time.Time  `gorm:"type:timestamptz;default:now()" json:"updated_at"`
}

func (DiscountRule) TableName() string { return "oms.discount_rules" }

// ---- AR Credit Memo -----------------------------------------------------

type CreditMemoStatus string

const (
	CreditMemoStatusDraft     CreditMemoStatus = "DRAFT"
	CreditMemoStatusGenerated CreditMemoStatus = "GENERATED"
	CreditMemoStatusApproved  CreditMemoStatus = "APPROVED"
	CreditMemoStatusApplied   CreditMemoStatus = "APPLIED"
	CreditMemoStatusCancelled CreditMemoStatus = "CANCELLED"
)

type ARCreditMemo struct {
	ID                   uuid.UUID          `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID             uuid.UUID          `gorm:"type:uuid;not null"`
	CreditMemoNo         string             `gorm:"type:varchar(50);not null"`
	ReturnOrderID        uuid.UUID          `gorm:"type:uuid;not null"`
	ReturnNo             string             `gorm:"type:varchar(50);not null"`
	SalesOrderID         *uuid.UUID         `gorm:"type:uuid"`
	CustomerID           uuid.UUID          `gorm:"type:uuid;not null"`
	CustomerCode         string             `gorm:"type:varchar(50)"`
	CreditMemoStatus     CreditMemoStatus   `gorm:"type:varchar(30);not null;default:'GENERATED'"`
	CurrencyCode         string             `gorm:"type:varchar(3);not null;default:'IDR'"`
	SubtotalAmount       float64            `gorm:"type:numeric(18,4);not null;default:0"`
	DiscountAmount       float64            `gorm:"type:numeric(18,4);not null;default:0"`
	TaxAmount            float64            `gorm:"type:numeric(18,4);not null;default:0"`
	TotalAmount          float64            `gorm:"type:numeric(18,4);not null;default:0"`
	CalculationBreakdown []byte             `gorm:"type:jsonb;not null;default:'{}'"`
	IdempotencyKey       string             `gorm:"type:varchar(150);not null"`
	ApprovedAt           *time.Time         `gorm:"type:timestamptz"`
	ApprovedBy           *uuid.UUID         `gorm:"type:uuid"`
	AppliedAt            *time.Time         `gorm:"type:timestamptz"`
	CancelledAt          *time.Time         `gorm:"type:timestamptz"`
	CancelReason         string             `gorm:"type:text"`
	CreatedBy            *uuid.UUID         `gorm:"type:uuid"`
	CreatedAt            time.Time          `gorm:"type:timestamptz;default:now()"`
	UpdatedAt            time.Time          `gorm:"type:timestamptz;default:now()"`
	Lines                []ARCreditMemoLine `gorm:"foreignKey:ARCreditMemoID"`
}

func (ARCreditMemo) TableName() string { return "oms.ar_credit_memos" }

type ARCreditMemoLine struct {
	ID                   uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID             uuid.UUID  `gorm:"type:uuid;not null"`
	ARCreditMemoID       uuid.UUID  `gorm:"type:uuid;not null"`
	ReturnOrderDetailID  *uuid.UUID `gorm:"type:uuid"`
	SalesOrderDetailID   *uuid.UUID `gorm:"type:uuid"`
	ProductID            uuid.UUID  `gorm:"type:uuid;not null"`
	LineNo               int        `gorm:"not null"`
	CreditedQty          float64    `gorm:"type:numeric(18,4);not null"`
	UnitPrice            float64    `gorm:"type:numeric(18,4);not null;default:0"`
	DiscountAmount       float64    `gorm:"type:numeric(18,4);not null;default:0"`
	TaxAmount            float64    `gorm:"type:numeric(18,4);not null;default:0"`
	LineTotal            float64    `gorm:"type:numeric(18,4);not null;default:0"`
	CalculationBreakdown []byte     `gorm:"type:jsonb;not null;default:'{}'"`
	CreatedAt            time.Time  `gorm:"type:timestamptz;default:now()"`
}

func (ARCreditMemoLine) TableName() string { return "oms.ar_credit_memo_lines" }
