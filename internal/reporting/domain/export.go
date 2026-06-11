package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	ReportCodeARAging            = "ar_aging"
	ReportCodeAPAging            = "ap_aging"
	ReportCodeInventoryAging     = "inventory_aging"
	ReportCodeWorkerProductivity = "worker_productivity"

	ExportFormatCSV  = "csv"
	ExportFormatXLSX = "xlsx"
	ExportFormatPDF  = "pdf"

	ExportStatusQueued    = "QUEUED"
	ExportStatusRunning   = "RUNNING"
	ExportStatusCompleted = "COMPLETED"
	ExportStatusFailed    = "FAILED"
)

type ExportRequest struct {
	TenantID        uuid.UUID  `json:"-"`
	WarehouseID     *uuid.UUID `json:"-"`
	RequestedBy     uuid.UUID  `json:"-"`
	ReportCode      string     `json:"report_code"`
	Format          string     `json:"format"`
	AsOfDate        string     `json:"as_of_date"`
	DateFrom        string     `json:"date_from"`
	DateTo          string     `json:"date_to"`
	Timezone        string     `json:"timezone"`
	DailyCutoffTime string     `json:"daily_cutoff_time"`
	Search          string     `json:"search"`
	Status          string     `json:"status"`
	SortBy          string     `json:"sort_by"`
	SortOrder       string     `json:"sort_order"`
}

type ExportAccepted struct {
	ExportID   uuid.UUID `json:"export_id"`
	JobID      uuid.UUID `json:"job_id"`
	ReportCode string    `json:"report_code"`
	Format     string    `json:"format"`
	Status     string    `json:"status"`
	QueuedAt   time.Time `json:"queued_at"`
}

type ExportJob struct {
	ExportID uuid.UUID
	JobID    uuid.UUID
	Request  ExportRequest
}

type ExportFile struct {
	FileName string
	FilePath string
	MimeType string
	FileSize int64
}
