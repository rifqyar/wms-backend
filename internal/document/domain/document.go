package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	TypeDeliveryOrder = "DELIVERY_ORDER"
	TypePurchaseNote  = "PURCHASE_NOTE"
	TypeSalesInvoice  = "SALES_INVOICE"
	TypePackingList   = "PACKING_LIST"

	StatusQueued    = "QUEUED"
	StatusRunning   = "RUNNING"
	StatusCompleted = "COMPLETED"
	StatusFailed    = "FAILED"
)

type GenerateDocumentRequest struct {
	TenantID      uuid.UUID
	WarehouseID   *uuid.UUID
	ReferenceID   uuid.UUID
	ReferenceType string
	DocumentType  string
	GeneratedBy   uuid.UUID
}

type GenerateDocumentResult struct {
	JobID        uuid.UUID `json:"job_id"`
	DocumentID   uuid.UUID `json:"document_id"`
	DocumentType string    `json:"document_type"`
	DocumentNo   string    `json:"document_no"`
	Status       string    `json:"status"`
	QueuedAt     time.Time `json:"queued_at"`
}

type DocumentListQuery struct {
	TenantID      uuid.UUID
	WarehouseID   *uuid.UUID
	DocumentType  string
	Status        string
	ReferenceType string
	Limit         int
	Offset        int
}

type GeneratedDocument struct {
	ID               uuid.UUID  `json:"id"`
	TenantID         uuid.UUID  `json:"tenant_id"`
	WarehouseID      *uuid.UUID `json:"warehouse_id,omitempty"`
	DocumentType     string     `json:"document_type"`
	DocumentNo       string     `json:"document_no"`
	ReferenceType    string     `json:"reference_type"`
	ReferenceID      uuid.UUID  `json:"reference_id"`
	FileID           *uuid.UUID `json:"file_id,omitempty"`
	FileName         string     `json:"file_name,omitempty"`
	MimeType         string     `json:"mime_type,omitempty"`
	FileSize         int64      `json:"file_size,omitempty"`
	DocumentStatus   string     `json:"document_status"`
	GenerationStatus string     `json:"generation_status"`
	JobID            uuid.UUID  `json:"job_id"`
	GeneratedAt      time.Time  `json:"generated_at"`
	DownloadedAt     *time.Time `json:"downloaded_at,omitempty"`
}

type DownloadFile struct {
	Document GeneratedDocument
	FilePath string
	FileName string
	MimeType string
}

type DocumentData struct {
	DocumentType string
	DocumentNo   string
	Title        string
	ReferenceNo  string
	PartyCode    string
	PartyName    string
	CurrencyCode string
	TotalAmount  float64
	Header       map[string]any
	Lines        []DocumentLine
}

type DocumentLine struct {
	LineNo         int
	ProductCode    string
	Description    string
	UOM            string
	Quantity       float64
	UnitPrice      float64
	DiscountAmount float64
	TaxAmount      float64
	LineTotal      float64
}
