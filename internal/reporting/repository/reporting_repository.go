package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/reporting/domain"
)

type ReportingRepository struct {
	db *gorm.DB
}

func NewReportingRepository(db *gorm.DB) *ReportingRepository {
	return &ReportingRepository{db: db}
}

func (r *ReportingRepository) CreateExport(ctx context.Context, job domain.ExportJob) error {
	filterBytes, _ := json.Marshal(job.Request)
	return r.db.WithContext(ctx).Exec(`
INSERT INTO reporting.report_exports (
	id, tenant_id, warehouse_id, report_code, export_format, export_status, job_id,
	requested_filters, requested_by, requested_at
) VALUES (?, ?, ?, ?, ?, 'QUEUED', ?, ?::jsonb, ?, NOW())`,
		job.ExportID, job.Request.TenantID, job.Request.WarehouseID, job.Request.ReportCode, job.Request.Format, job.JobID, string(filterBytes), job.Request.RequestedBy).Error
}

func (r *ReportingRepository) MarkExportRunning(ctx context.Context, tenantID, exportID uuid.UUID) error {
	return r.db.WithContext(ctx).Exec(`
UPDATE reporting.report_exports
SET export_status = 'RUNNING', started_at = NOW()
WHERE tenant_id = ? AND id = ?`, tenantID, exportID).Error
}

func (r *ReportingRepository) CompleteExport(ctx context.Context, tenantID, exportID uuid.UUID, file domain.ExportFile) error {
	return r.db.WithContext(ctx).Exec(`
UPDATE reporting.report_exports
SET export_status = 'COMPLETED', file_name = ?, file_path = ?, mime_type = ?, file_size = ?, completed_at = NOW()
WHERE tenant_id = ? AND id = ?`, file.FileName, file.FilePath, file.MimeType, file.FileSize, tenantID, exportID).Error
}

func (r *ReportingRepository) FailExport(ctx context.Context, tenantID, exportID uuid.UUID, message string) error {
	return r.db.WithContext(ctx).Exec(`
UPDATE reporting.report_exports
SET export_status = 'FAILED', error_message = ?, completed_at = NOW()
WHERE tenant_id = ? AND id = ?`, message, tenantID, exportID).Error
}

func (r *ReportingRepository) AuditExport(ctx context.Context, tenantID uuid.UUID, warehouseID *uuid.UUID, reportCode, action string, exportID, actorID uuid.UUID) error {
	return r.db.WithContext(ctx).Exec(`
INSERT INTO reporting.report_audit_logs (
	tenant_id, warehouse_id, report_code, action, reference_type, reference_id, actor_id, metadata, created_at
) VALUES (?, ?, ?, ?, 'report_export', ?, ?, '{}'::jsonb, NOW())`,
		tenantID, warehouseID, reportCode, action, exportID, actorID).Error
}

func (r *ReportingRepository) CreateReportRun(ctx context.Context, tenantID uuid.UUID, warehouseID *uuid.UUID, reportCode string, q domain.ReportQuery, totalRows int64, aggregates map[string]any, requestedBy uuid.UUID) error {
	aggregateBytes, _ := json.Marshal(aggregates)
	filterBytes, _ := json.Marshal(q)
	return r.db.WithContext(ctx).Exec(`
INSERT INTO reporting.report_runs (
	tenant_id, warehouse_id, report_code, report_name, as_of_date, date_from, date_to,
	timezone, daily_cutoff_time, filters, status, total_rows, aggregate_payload,
	requested_by, started_at, completed_at, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, '')::time, ?::jsonb, 'COMPLETED', ?, ?::jsonb, ?, NOW(), NOW(), NOW())`,
		tenantID, warehouseID, reportCode, reportDisplayName(reportCode), nullableDate(q.AsOfDate), q.DateFrom, q.DateTo, q.Timezone, q.DailyCutoffTime, string(filterBytes), totalRows, string(aggregateBytes), requestedBy).Error
}

func reportDisplayName(code string) string {
	switch code {
	case domain.ReportCodeARAging:
		return "AR Aging"
	case domain.ReportCodeAPAging:
		return "AP Aging"
	case domain.ReportCodeInventoryAging:
		return "Inventory Aging"
	case domain.ReportCodeWorkerProductivity:
		return "Worker Productivity"
	default:
		return code
	}
}

func nullableDate(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t
}

func (r *ReportingRepository) GetARAging(ctx context.Context, q domain.ReportQuery) (domain.ReportResult[domain.ARAgingRow], error) {
	where := []string{"i.tenant_id = ?", "i.issued_at <= (?::date + interval '1 day')", "i.invoice_status NOT IN ('PAID', 'CANCELLED')"}
	args := []any{q.TenantID, q.AsOfDate}
	if q.WarehouseID != nil {
		where = append(where, "s.warehouse_id = ?")
		args = append(args, *q.WarehouseID)
	}
	if q.Status != "" {
		where = append(where, "i.invoice_status = ?")
		args = append(args, q.Status)
	}
	if q.Search != "" {
		where = append(where, "(i.invoice_no ILIKE ? OR i.order_no ILIKE ? OR COALESCE(c.customer_code, i.customer_code, '') ILIKE ? OR COALESCE(c.customer_name, '') ILIKE ?)")
		like := "%" + q.Search + "%"
		args = append(args, like, like, like, like)
	}

	base := fmt.Sprintf(`
FROM oms.ar_invoices i
LEFT JOIN master.ms_customers c ON c.tenant_id = i.tenant_id AND c.id = i.customer_id
LEFT JOIN wms.wms_shipments s ON s.tenant_id = i.tenant_id AND s.id = i.shipment_id
WHERE %s`, strings.Join(where, " AND "))

	total, err := r.count(ctx, "SELECT COUNT(1) "+base, args...)
	if err != nil {
		return domain.ReportResult[domain.ARAgingRow]{}, err
	}

	order := orderClause(q.SortBy, q.SortOrder, map[string]string{
		"invoice_no":         "i.invoice_no",
		"customer_code":      "customer_code",
		"invoice_date":       "invoice_date",
		"due_date":           "due_date",
		"days_outstanding":   "days_outstanding",
		"outstanding_amount": "outstanding_amount",
	}, "days_outstanding DESC, outstanding_amount DESC")

	rowArgs := append([]any{q.AsOfDate, q.AsOfDate, q.AsOfDate, q.AsOfDate, q.AsOfDate, q.AsOfDate}, args...)
	rowArgs = append(rowArgs, q.Limit, q.Offset)
	var rows []domain.ARAgingRow
	err = r.db.WithContext(ctx).Raw(`
SELECT
	i.id AS invoice_id,
	i.invoice_no,
	i.order_no,
	i.customer_id,
	COALESCE(c.customer_code, i.customer_code, '') AS customer_code,
	COALESCE(c.customer_name, '') AS customer_name,
	i.invoice_status,
	i.currency_code,
	i.issued_at::date AS invoice_date,
	i.issued_at::date AS due_date,
	GREATEST((?::date - i.issued_at::date), 0)::int AS days_outstanding,
	i.total_amount AS original_amount,
	i.paid_amount,
	GREATEST(i.total_amount - i.paid_amount, 0) AS outstanding_amount,
	CASE WHEN (?::date - i.issued_at::date) <= 0 THEN GREATEST(i.total_amount - i.paid_amount, 0) ELSE 0 END AS current_amount,
	CASE WHEN (?::date - i.issued_at::date) BETWEEN 1 AND 30 THEN GREATEST(i.total_amount - i.paid_amount, 0) ELSE 0 END AS bucket1_to30_amount,
	CASE WHEN (?::date - i.issued_at::date) BETWEEN 31 AND 60 THEN GREATEST(i.total_amount - i.paid_amount, 0) ELSE 0 END AS bucket31_to60_amount,
	CASE WHEN (?::date - i.issued_at::date) BETWEEN 61 AND 90 THEN GREATEST(i.total_amount - i.paid_amount, 0) ELSE 0 END AS bucket61_to90_amount,
	CASE WHEN (?::date - i.issued_at::date) > 90 THEN GREATEST(i.total_amount - i.paid_amount, 0) ELSE 0 END AS bucket_over90_amount
`+base+`
ORDER BY `+order+`
LIMIT ? OFFSET ?`, rowArgs...).Scan(&rows).Error
	if err != nil {
		return domain.ReportResult[domain.ARAgingRow]{}, err
	}
	for i := range rows {
		rows[i].Buckets = agingBuckets(rows[i].CurrentAmount, rows[i].Bucket1To30Amount, rows[i].Bucket31To60Amount, rows[i].Bucket61To90Amount, rows[i].BucketOver90Amount)
	}

	aggregates, err := r.agingAggregates(ctx, "ar", base, args, q.AsOfDate, "i.issued_at::date", "GREATEST(i.total_amount - i.paid_amount, 0)")
	if err != nil {
		return domain.ReportResult[domain.ARAgingRow]{}, err
	}
	return domain.ReportResult[domain.ARAgingRow]{Rows: rows, Total: total, Aggregates: aggregates, ExportReady: true}, nil
}

func (r *ReportingRepository) GetAPAging(ctx context.Context, q domain.ReportQuery) (domain.ReportResult[domain.APAgingRow], error) {
	where := []string{"b.tenant_id = ?", "b.received_at <= (?::date + interval '1 day')", "b.bill_status NOT IN ('PAID', 'CANCELLED', 'REJECTED')"}
	args := []any{q.TenantID, q.AsOfDate}
	if q.WarehouseID != nil {
		where = append(where, "ih.warehouse_id = ?")
		args = append(args, *q.WarehouseID)
	}
	if q.Status != "" {
		where = append(where, "b.bill_status = ?")
		args = append(args, q.Status)
	}
	if q.Search != "" {
		where = append(where, "(b.bill_no ILIKE ? OR b.supplier_invoice_no ILIKE ? OR b.po_no ILIKE ? OR COALESCE(s.supplier_code, b.supplier_code, '') ILIKE ? OR COALESCE(s.supplier_name, '') ILIKE ?)")
		like := "%" + q.Search + "%"
		args = append(args, like, like, like, like, like)
	}

	base := fmt.Sprintf(`
FROM oms.ap_vendor_bills b
LEFT JOIN master.ms_suppliers s ON s.tenant_id = b.tenant_id AND s.id = b.supplier_id
LEFT JOIN wms.wms_inbound_headers ih ON ih.tenant_id = b.tenant_id AND ih.id = b.inbound_header_id
WHERE %s`, strings.Join(where, " AND "))

	total, err := r.count(ctx, "SELECT COUNT(1) "+base, args...)
	if err != nil {
		return domain.ReportResult[domain.APAgingRow]{}, err
	}

	order := orderClause(q.SortBy, q.SortOrder, map[string]string{
		"bill_no":            "b.bill_no",
		"supplier_code":      "supplier_code",
		"bill_date":          "bill_date",
		"due_date":           "due_date",
		"days_outstanding":   "days_outstanding",
		"outstanding_amount": "outstanding_amount",
	}, "days_outstanding DESC, outstanding_amount DESC")

	rowArgs := append([]any{q.AsOfDate, q.AsOfDate, q.AsOfDate, q.AsOfDate, q.AsOfDate, q.AsOfDate}, args...)
	rowArgs = append(rowArgs, q.Limit, q.Offset)
	var rows []domain.APAgingRow
	err = r.db.WithContext(ctx).Raw(`
SELECT
	b.id AS vendor_bill_id,
	b.bill_no,
	b.supplier_invoice_no,
	b.po_no,
	b.supplier_id,
	COALESCE(s.supplier_code, b.supplier_code, '') AS supplier_code,
	COALESCE(s.supplier_name, '') AS supplier_name,
	b.bill_status,
	b.matching_status,
	b.currency_code,
	b.received_at::date AS bill_date,
	b.received_at::date AS due_date,
	GREATEST((?::date - b.received_at::date), 0)::int AS days_outstanding,
	b.total_amount AS original_amount,
	b.paid_amount,
	GREATEST(b.total_amount - b.paid_amount, 0) AS outstanding_amount,
	CASE WHEN (?::date - b.received_at::date) <= 0 THEN GREATEST(b.total_amount - b.paid_amount, 0) ELSE 0 END AS current_amount,
	CASE WHEN (?::date - b.received_at::date) BETWEEN 1 AND 30 THEN GREATEST(b.total_amount - b.paid_amount, 0) ELSE 0 END AS bucket1_to30_amount,
	CASE WHEN (?::date - b.received_at::date) BETWEEN 31 AND 60 THEN GREATEST(b.total_amount - b.paid_amount, 0) ELSE 0 END AS bucket31_to60_amount,
	CASE WHEN (?::date - b.received_at::date) BETWEEN 61 AND 90 THEN GREATEST(b.total_amount - b.paid_amount, 0) ELSE 0 END AS bucket61_to90_amount,
	CASE WHEN (?::date - b.received_at::date) > 90 THEN GREATEST(b.total_amount - b.paid_amount, 0) ELSE 0 END AS bucket_over90_amount
`+base+`
ORDER BY `+order+`
LIMIT ? OFFSET ?`, rowArgs...).Scan(&rows).Error
	if err != nil {
		return domain.ReportResult[domain.APAgingRow]{}, err
	}
	for i := range rows {
		rows[i].Buckets = agingBuckets(rows[i].CurrentAmount, rows[i].Bucket1To30Amount, rows[i].Bucket31To60Amount, rows[i].Bucket61To90Amount, rows[i].BucketOver90Amount)
	}

	aggregates, err := r.agingAggregates(ctx, "ap", base, args, q.AsOfDate, "b.received_at::date", "GREATEST(b.total_amount - b.paid_amount, 0)")
	if err != nil {
		return domain.ReportResult[domain.APAgingRow]{}, err
	}
	return domain.ReportResult[domain.APAgingRow]{Rows: rows, Total: total, Aggregates: aggregates, ExportReady: true}, nil
}

func (r *ReportingRepository) GetInventoryAging(ctx context.Context, q domain.ReportQuery) (domain.ReportResult[domain.InventoryAgingRow], error) {
	where := []string{"b.tenant_id = ?", "b.warehouse_id = ?", "b.qty_on_hand > 0"}
	args := []any{q.TenantID, *q.WarehouseID}
	if q.Search != "" {
		where = append(where, "(p.sku_code ILIKE ? OR p.sku_name ILIKE ? OR COALESCE(pc.category_code, '') ILIKE ? OR bl.bin_code ILIKE ? OR COALESCE(b.batch_no, '') ILIKE ? OR COALESCE(b.serial_no, '') ILIKE ?)")
		like := "%" + q.Search + "%"
		args = append(args, like, like, like, like, like, like)
	}

	base := fmt.Sprintf(`
FROM inventory.inv_inventory_balance b
LEFT JOIN master.ms_products p ON p.tenant_id = b.tenant_id AND p.id = b.product_id
LEFT JOIN master.ms_product_categories pc ON pc.tenant_id = p.tenant_id AND pc.id = p.category_id
LEFT JOIN shared.shared_bin_locations bl ON bl.tenant_id = b.tenant_id AND bl.warehouse_id = b.warehouse_id AND bl.id = b.bin_location_id
LEFT JOIN LATERAL (
	SELECT MAX(m.movement_date) AS last_movement_at
	FROM inventory.inv_inventory_movements m
	WHERE m.tenant_id = b.tenant_id
		AND m.warehouse_id = b.warehouse_id
		AND m.product_id = b.product_id
		AND (m.source_bin_id = b.bin_location_id OR m.target_bin_id = b.bin_location_id)
		AND COALESCE(m.batch_no, '') = COALESCE(b.batch_no, '')
		AND COALESCE(m.serial_no, '') = COALESCE(b.serial_no, '')
		AND m.movement_date <= (?::date + interval '1 day')
) lm ON TRUE
WHERE %s`, strings.Join(where, " AND "))
	baseArgs := append([]any{q.AsOfDate}, args...)

	total, err := r.count(ctx, "SELECT COUNT(1) "+base, baseArgs...)
	if err != nil {
		return domain.ReportResult[domain.InventoryAgingRow]{}, err
	}
	order := orderClause(q.SortBy, q.SortOrder, map[string]string{
		"product_code":     "product_code",
		"product_name":     "product_name",
		"category_code":    "category_code",
		"bin_code":         "bin_code",
		"age_days":         "age_days",
		"qty_on_hand":      "b.qty_on_hand",
		"qty_over_90_days": "qty_over90_days",
	}, "age_days DESC, b.qty_on_hand DESC")

	rowArgs := append([]any{q.AsOfDate, q.AsOfDate, q.AsOfDate, q.AsOfDate, q.AsOfDate, q.AsOfDate}, baseArgs...)
	rowArgs = append(rowArgs, q.Limit, q.Offset)
	var rows []domain.InventoryAgingRow
	err = r.db.WithContext(ctx).Raw(`
SELECT
	b.warehouse_id,
	b.product_id,
	COALESCE(p.sku_code, '') AS product_code,
	COALESCE(p.sku_name, '') AS product_name,
	COALESCE(pc.category_code, '') AS category_code,
	b.bin_location_id,
	COALESCE(bl.bin_code, '') AS bin_code,
	COALESCE(b.batch_no, '') AS batch_no,
	COALESCE(b.serial_no, '') AS serial_no,
	b.inventory_status,
	lm.last_movement_at,
	GREATEST((?::date - COALESCE(lm.last_movement_at, b.updated_at)::date), 0)::int AS age_days,
	b.qty_on_hand,
	CASE WHEN (?::date - COALESCE(lm.last_movement_at, b.updated_at)::date) <= 0 THEN b.qty_on_hand ELSE 0 END AS current_qty,
	CASE WHEN (?::date - COALESCE(lm.last_movement_at, b.updated_at)::date) BETWEEN 1 AND 30 THEN b.qty_on_hand ELSE 0 END AS qty1_to30_days,
	CASE WHEN (?::date - COALESCE(lm.last_movement_at, b.updated_at)::date) BETWEEN 31 AND 60 THEN b.qty_on_hand ELSE 0 END AS qty31_to60_days,
	CASE WHEN (?::date - COALESCE(lm.last_movement_at, b.updated_at)::date) BETWEEN 61 AND 90 THEN b.qty_on_hand ELSE 0 END AS qty61_to90_days,
	CASE WHEN (?::date - COALESCE(lm.last_movement_at, b.updated_at)::date) > 90 THEN b.qty_on_hand ELSE 0 END AS qty_over90_days
`+base+`
ORDER BY `+order+`
LIMIT ? OFFSET ?`, rowArgs...).Scan(&rows).Error
	if err != nil {
		return domain.ReportResult[domain.InventoryAgingRow]{}, err
	}
	for i := range rows {
		rows[i].Buckets = agingBuckets(rows[i].CurrentQty, rows[i].Qty1To30Days, rows[i].Qty31To60Days, rows[i].Qty61To90Days, rows[i].QtyOver90Days)
	}
	aggregates, err := r.inventoryAggregates(ctx, base, baseArgs, q.AsOfDate)
	if err != nil {
		return domain.ReportResult[domain.InventoryAgingRow]{}, err
	}
	return domain.ReportResult[domain.InventoryAgingRow]{Rows: rows, Total: total, Aggregates: aggregates, ExportReady: true}, nil
}

func (r *ReportingRepository) GetWorkerProductivity(ctx context.Context, q domain.ReportQuery) (domain.ReportResult[domain.WorkerProductivityRow], error) {
	where := []string{"t.tenant_id = ?", "t.warehouse_id = ?", "t.assigned_user_id IS NOT NULL"}
	args := []any{q.TenantID, *q.WarehouseID}
	if q.DateFrom != nil {
		where = append(where, "op.operational_date >= ?")
		args = append(args, *q.DateFrom)
	}
	if q.DateTo != nil {
		where = append(where, "op.operational_date <= ?")
		args = append(args, *q.DateTo)
	}
	if q.Status != "" {
		where = append(where, "t.task_status = ?")
		args = append(args, q.Status)
	}

	base := fmt.Sprintf(`
FROM task.task_tasks t
CROSS JOIN LATERAL (
	SELECT ((COALESCE(t.completed_at, t.started_at, t.created_at) AT TIME ZONE ?) - (?::time - time '00:00'))::date AS operational_date
) op
WHERE %s`, strings.Join(where, " AND "))
	baseArgs := append([]any{q.Timezone, q.DailyCutoffTime}, args...)

	total, err := r.count(ctx, "SELECT COUNT(1) FROM (SELECT t.warehouse_id, t.assigned_user_id, op.operational_date, t.task_type "+base+" GROUP BY t.warehouse_id, t.assigned_user_id, op.operational_date, t.task_type) x", baseArgs...)
	if err != nil {
		return domain.ReportResult[domain.WorkerProductivityRow]{}, err
	}
	order := orderClause(q.SortBy, q.SortOrder, map[string]string{
		"operational_date":       "operational_date",
		"tasks_completed":        "tasks_completed",
		"productivity_pct":       "productivity_pct",
		"accuracy_pct":           "accuracy_pct",
		"avg_task_duration_secs": "avg_task_duration_secs",
	}, "operational_date DESC, tasks_completed DESC")

	rowArgs := append([]any{q.Timezone, q.DailyCutoffTime}, baseArgs...)
	rowArgs = append(rowArgs, q.Limit, q.Offset)
	var rows []domain.WorkerProductivityRow
	err = r.db.WithContext(ctx).Raw(`
SELECT
	t.warehouse_id,
	t.assigned_user_id AS user_id,
	op.operational_date,
	? AS timezone,
	? AS daily_cutoff_time,
	t.task_type,
	COUNT(*)::int AS tasks_assigned,
	COUNT(*) FILTER (WHERE t.task_status = 3)::int AS tasks_completed,
	COUNT(*) FILTER (WHERE t.task_status = 4)::int AS tasks_cancelled,
	COALESCE(SUM(t.expected_duration_secs), 0) AS expected_duration_secs,
	COALESCE(SUM(t.actual_duration_secs), 0) AS actual_duration_secs,
	COALESCE(AVG(NULLIF(t.actual_duration_secs, 0)), 0) AS avg_task_duration_secs,
	COALESCE(SUM(t.actual_duration_secs) / 3600.0, 0) AS total_active_hours,
	CASE WHEN COALESCE(SUM(t.actual_duration_secs), 0) > 0 THEN ROUND((SUM(t.expected_duration_secs) / NULLIF(SUM(t.actual_duration_secs), 0)) * 100, 2) ELSE 0 END AS productivity_pct,
	CASE WHEN COUNT(*) > 0 THEN ROUND(((COUNT(*) FILTER (WHERE t.task_status = 3))::numeric / COUNT(*)::numeric) * 100, 2) ELSE 0 END AS utilization_pct,
	CASE WHEN (COUNT(*) FILTER (WHERE t.task_status IN (3, 5))) > 0 THEN ROUND(((COUNT(*) FILTER (WHERE t.task_status = 3))::numeric / (COUNT(*) FILTER (WHERE t.task_status IN (3, 5)))::numeric) * 100, 2) ELSE 100 END AS accuracy_pct
`+base+`
GROUP BY t.warehouse_id, t.assigned_user_id, op.operational_date, t.task_type
ORDER BY `+order+`
LIMIT ? OFFSET ?`, rowArgs...).Scan(&rows).Error
	if err != nil {
		return domain.ReportResult[domain.WorkerProductivityRow]{}, err
	}
	aggregates, err := r.workerAggregates(ctx, base, baseArgs)
	if err != nil {
		return domain.ReportResult[domain.WorkerProductivityRow]{}, err
	}
	return domain.ReportResult[domain.WorkerProductivityRow]{Rows: rows, Total: total, Aggregates: aggregates, ExportReady: true}, nil
}

func (r *ReportingRepository) count(ctx context.Context, sql string, args ...any) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Raw(sql, args...).Scan(&total).Error
	return total, err
}

func (r *ReportingRepository) agingAggregates(ctx context.Context, prefix, base string, args []any, asOf any, dateExpr, amountExpr string) (map[string]any, error) {
	aggArgs := append([]any{asOf, asOf, asOf, asOf, asOf}, args...)
	var row struct {
		Outstanding float64
		Current     float64
		Days1To30   float64
		Days31To60  float64
		Days61To90  float64
		Over90      float64
	}
	err := r.db.WithContext(ctx).Raw(`
SELECT
	COALESCE(SUM(`+amountExpr+`), 0) AS outstanding,
	COALESCE(SUM(CASE WHEN (?::date - `+dateExpr+`) <= 0 THEN `+amountExpr+` ELSE 0 END), 0) AS current,
	COALESCE(SUM(CASE WHEN (?::date - `+dateExpr+`) BETWEEN 1 AND 30 THEN `+amountExpr+` ELSE 0 END), 0) AS days1_to30,
	COALESCE(SUM(CASE WHEN (?::date - `+dateExpr+`) BETWEEN 31 AND 60 THEN `+amountExpr+` ELSE 0 END), 0) AS days31_to60,
	COALESCE(SUM(CASE WHEN (?::date - `+dateExpr+`) BETWEEN 61 AND 90 THEN `+amountExpr+` ELSE 0 END), 0) AS days61_to90,
	COALESCE(SUM(CASE WHEN (?::date - `+dateExpr+`) > 90 THEN `+amountExpr+` ELSE 0 END), 0) AS over90
`+base, aggArgs...).Scan(&row).Error
	if err != nil {
		return nil, err
	}
	return map[string]any{
		prefix + "_outstanding_amount": row.Outstanding,
		"buckets":                      agingBuckets(row.Current, row.Days1To30, row.Days31To60, row.Days61To90, row.Over90),
	}, nil
}

func orderClause(sortBy, sortOrder string, allowed map[string]string, fallback string) string {
	col, ok := allowed[sortBy]
	if !ok || col == "" {
		return fallback
	}
	dir := "DESC"
	if strings.EqualFold(sortOrder, "asc") {
		dir = "ASC"
	}
	return col + " " + dir
}

func agingBuckets(current, days1To30, days31To60, days61To90, over90 float64) domain.AgingBuckets {
	return domain.AgingBuckets{Current: current, Days1To30: days1To30, Days31To60: days31To60, Days61To90: days61To90, Over90: over90}
}

func (r *ReportingRepository) inventoryAggregates(ctx context.Context, base string, args []any, asOf any) (map[string]any, error) {
	aggArgs := append([]any{asOf, asOf, asOf, asOf, asOf}, args...)
	var row struct {
		QtyOnHand  float64
		Current    float64
		Days1To30  float64
		Days31To60 float64
		Days61To90 float64
		Over90     float64
	}
	err := r.db.WithContext(ctx).Raw(`
SELECT
	COALESCE(SUM(b.qty_on_hand), 0) AS qty_on_hand,
	COALESCE(SUM(CASE WHEN (?::date - COALESCE(lm.last_movement_at, b.updated_at)::date) <= 0 THEN b.qty_on_hand ELSE 0 END), 0) AS current,
	COALESCE(SUM(CASE WHEN (?::date - COALESCE(lm.last_movement_at, b.updated_at)::date) BETWEEN 1 AND 30 THEN b.qty_on_hand ELSE 0 END), 0) AS days1_to30,
	COALESCE(SUM(CASE WHEN (?::date - COALESCE(lm.last_movement_at, b.updated_at)::date) BETWEEN 31 AND 60 THEN b.qty_on_hand ELSE 0 END), 0) AS days31_to60,
	COALESCE(SUM(CASE WHEN (?::date - COALESCE(lm.last_movement_at, b.updated_at)::date) BETWEEN 61 AND 90 THEN b.qty_on_hand ELSE 0 END), 0) AS days61_to90,
	COALESCE(SUM(CASE WHEN (?::date - COALESCE(lm.last_movement_at, b.updated_at)::date) > 90 THEN b.qty_on_hand ELSE 0 END), 0) AS over90
`+base, aggArgs...).Scan(&row).Error
	if err != nil {
		return nil, err
	}
	return map[string]any{"qty_on_hand": row.QtyOnHand, "buckets": agingBuckets(row.Current, row.Days1To30, row.Days31To60, row.Days61To90, row.Over90)}, nil
}

func (r *ReportingRepository) workerAggregates(ctx context.Context, base string, args []any) (map[string]any, error) {
	var row struct {
		TasksAssigned        int
		TasksCompleted       int
		TasksCancelled       int
		ExpectedDurationSecs float64
		ActualDurationSecs   float64
		TotalActiveHours     float64
		ProductivityPct      float64
	}
	err := r.db.WithContext(ctx).Raw(`
SELECT
	COUNT(*)::int AS tasks_assigned,
	COUNT(*) FILTER (WHERE t.task_status = 3)::int AS tasks_completed,
	COUNT(*) FILTER (WHERE t.task_status = 4)::int AS tasks_cancelled,
	COALESCE(SUM(t.expected_duration_secs), 0) AS expected_duration_secs,
	COALESCE(SUM(t.actual_duration_secs), 0) AS actual_duration_secs,
	COALESCE(SUM(t.actual_duration_secs) / 3600.0, 0) AS total_active_hours,
	CASE WHEN COALESCE(SUM(t.actual_duration_secs), 0) > 0 THEN ROUND((SUM(t.expected_duration_secs) / NULLIF(SUM(t.actual_duration_secs), 0)) * 100, 2) ELSE 0 END AS productivity_pct
`+base, args...).Scan(&row).Error
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"tasks_assigned":         row.TasksAssigned,
		"tasks_completed":        row.TasksCompleted,
		"tasks_cancelled":        row.TasksCancelled,
		"expected_duration_secs": row.ExpectedDurationSecs,
		"actual_duration_secs":   row.ActualDurationSecs,
		"total_active_hours":     row.TotalActiveHours,
		"productivity_pct":       row.ProductivityPct,
	}, nil
}
