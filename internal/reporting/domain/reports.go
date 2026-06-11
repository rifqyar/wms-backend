package domain

import (
	"time"

	"github.com/google/uuid"
)

type ReportQuery struct {
	TenantID        uuid.UUID
	WarehouseID     *uuid.UUID
	AsOfDate        time.Time
	DateFrom        *time.Time
	DateTo          *time.Time
	OperationalFrom *time.Time
	OperationalTo   *time.Time
	Timezone        string
	DailyCutoffTime string
	Search          string
	Status          string
	SortBy          string
	SortOrder       string
	Limit           int
	Offset          int
}

type AgingBuckets struct {
	Current    float64 `json:"current"`
	Days1To30  float64 `json:"days_1_30"`
	Days31To60 float64 `json:"days_31_60"`
	Days61To90 float64 `json:"days_61_90"`
	Over90     float64 `json:"over_90"`
}

type ReportResult[T any] struct {
	Rows        []T            `json:"rows"`
	Aggregates  map[string]any `json:"aggregates"`
	ExportReady bool           `json:"export_ready"`
	Total       int64          `json:"-"`
}

type ARAgingRow struct {
	InvoiceID          uuid.UUID    `json:"invoice_id"`
	InvoiceNo          string       `json:"invoice_no"`
	OrderNo            string       `json:"order_no"`
	CustomerID         uuid.UUID    `json:"customer_id"`
	CustomerCode       string       `json:"customer_code"`
	CustomerName       string       `json:"customer_name"`
	InvoiceStatus      string       `json:"invoice_status"`
	CurrencyCode       string       `json:"currency_code"`
	InvoiceDate        time.Time    `json:"invoice_date"`
	DueDate            time.Time    `json:"due_date"`
	DaysOutstanding    int          `json:"days_outstanding"`
	OriginalAmount     float64      `json:"original_amount"`
	PaidAmount         float64      `json:"paid_amount"`
	OutstandingAmount  float64      `json:"outstanding_amount"`
	Buckets            AgingBuckets `json:"buckets" gorm:"-"`
	CurrentAmount      float64      `json:"-"`
	Bucket1To30Amount  float64      `json:"-"`
	Bucket31To60Amount float64      `json:"-"`
	Bucket61To90Amount float64      `json:"-"`
	BucketOver90Amount float64      `json:"-"`
}

type APAgingRow struct {
	VendorBillID       uuid.UUID    `json:"vendor_bill_id"`
	BillNo             string       `json:"bill_no"`
	SupplierInvoiceNo  string       `json:"supplier_invoice_no"`
	PONo               string       `json:"po_no"`
	SupplierID         uuid.UUID    `json:"supplier_id"`
	SupplierCode       string       `json:"supplier_code"`
	SupplierName       string       `json:"supplier_name"`
	BillStatus         string       `json:"bill_status"`
	MatchingStatus     string       `json:"matching_status"`
	CurrencyCode       string       `json:"currency_code"`
	BillDate           time.Time    `json:"bill_date"`
	DueDate            time.Time    `json:"due_date"`
	DaysOutstanding    int          `json:"days_outstanding"`
	OriginalAmount     float64      `json:"original_amount"`
	PaidAmount         float64      `json:"paid_amount"`
	OutstandingAmount  float64      `json:"outstanding_amount"`
	Buckets            AgingBuckets `json:"buckets" gorm:"-"`
	CurrentAmount      float64      `json:"-"`
	Bucket1To30Amount  float64      `json:"-"`
	Bucket31To60Amount float64      `json:"-"`
	Bucket61To90Amount float64      `json:"-"`
	BucketOver90Amount float64      `json:"-"`
}

type InventoryAgingRow struct {
	WarehouseID     uuid.UUID    `json:"warehouse_id"`
	ProductID       uuid.UUID    `json:"product_id"`
	ProductCode     string       `json:"product_code"`
	ProductName     string       `json:"product_name"`
	CategoryCode    string       `json:"category_code"`
	BinLocationID   uuid.UUID    `json:"bin_location_id"`
	BinCode         string       `json:"bin_code"`
	BatchNo         string       `json:"batch_no"`
	SerialNo        string       `json:"serial_no"`
	InventoryStatus int16        `json:"inventory_status"`
	LastMovementAt  *time.Time   `json:"last_movement_at"`
	AgeDays         int          `json:"age_days"`
	QtyOnHand       float64      `json:"qty_on_hand"`
	Buckets         AgingBuckets `json:"buckets" gorm:"-"`
	CurrentQty      float64      `json:"-"`
	Qty1To30Days    float64      `json:"-"`
	Qty31To60Days   float64      `json:"-"`
	Qty61To90Days   float64      `json:"-"`
	QtyOver90Days   float64      `json:"-"`
}

type WorkerProductivityRow struct {
	WarehouseID          uuid.UUID `json:"warehouse_id"`
	UserID               uuid.UUID `json:"user_id"`
	OperationalDate      time.Time `json:"operational_date"`
	Timezone             string    `json:"timezone"`
	DailyCutoffTime      string    `json:"daily_cutoff_time"`
	TaskType             *int16    `json:"task_type,omitempty"`
	TasksAssigned        int       `json:"tasks_assigned"`
	TasksCompleted       int       `json:"tasks_completed"`
	TasksCancelled       int       `json:"tasks_cancelled"`
	ExpectedDurationSecs float64   `json:"expected_duration_secs"`
	ActualDurationSecs   float64   `json:"actual_duration_secs"`
	AvgTaskDurationSecs  float64   `json:"avg_task_duration_secs"`
	TotalActiveHours     float64   `json:"total_active_hours"`
	ProductivityPct      float64   `json:"productivity_pct"`
	UtilizationPct       float64   `json:"utilization_pct"`
	AccuracyPct          float64   `json:"accuracy_pct"`
}
