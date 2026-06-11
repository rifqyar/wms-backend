package usecase

import (
	"fmt"
	"time"

	"github.com/rifqyar/wms-backend/internal/reporting/domain"
)

func arAgingTable(rows []domain.ARAgingRow) exportTable {
	table := exportTable{
		Title:   "AR Aging",
		Headers: []string{"invoice_no", "order_no", "customer_code", "customer_name", "status", "currency", "invoice_date", "due_date", "days_outstanding", "original_amount", "paid_amount", "outstanding_amount", "current", "days_1_30", "days_31_60", "days_61_90", "over_90"},
	}
	for _, r := range rows {
		table.Rows = append(table.Rows, []string{r.InvoiceNo, r.OrderNo, r.CustomerCode, r.CustomerName, r.InvoiceStatus, r.CurrencyCode, date(r.InvoiceDate), date(r.DueDate), intString(r.DaysOutstanding), money(r.OriginalAmount), money(r.PaidAmount), money(r.OutstandingAmount), money(r.Buckets.Current), money(r.Buckets.Days1To30), money(r.Buckets.Days31To60), money(r.Buckets.Days61To90), money(r.Buckets.Over90)})
	}
	return table
}

func apAgingTable(rows []domain.APAgingRow) exportTable {
	table := exportTable{
		Title:   "AP Aging",
		Headers: []string{"bill_no", "supplier_invoice_no", "po_no", "supplier_code", "supplier_name", "status", "matching_status", "currency", "bill_date", "due_date", "days_outstanding", "original_amount", "paid_amount", "outstanding_amount", "current", "days_1_30", "days_31_60", "days_61_90", "over_90"},
	}
	for _, r := range rows {
		table.Rows = append(table.Rows, []string{r.BillNo, r.SupplierInvoiceNo, r.PONo, r.SupplierCode, r.SupplierName, r.BillStatus, r.MatchingStatus, r.CurrencyCode, date(r.BillDate), date(r.DueDate), intString(r.DaysOutstanding), money(r.OriginalAmount), money(r.PaidAmount), money(r.OutstandingAmount), money(r.Buckets.Current), money(r.Buckets.Days1To30), money(r.Buckets.Days31To60), money(r.Buckets.Days61To90), money(r.Buckets.Over90)})
	}
	return table
}

func inventoryAgingTable(rows []domain.InventoryAgingRow) exportTable {
	table := exportTable{
		Title:   "Inventory Aging",
		Headers: []string{"product_code", "product_name", "category_code", "bin_code", "batch_no", "serial_no", "inventory_status", "last_movement_at", "age_days", "qty_on_hand", "current", "days_1_30", "days_31_60", "days_61_90", "over_90"},
	}
	for _, r := range rows {
		lastMovement := ""
		if r.LastMovementAt != nil {
			lastMovement = r.LastMovementAt.Format(time.RFC3339)
		}
		table.Rows = append(table.Rows, []string{r.ProductCode, r.ProductName, r.CategoryCode, r.BinCode, r.BatchNo, r.SerialNo, intString(int(r.InventoryStatus)), lastMovement, intString(r.AgeDays), qty(r.QtyOnHand), qty(r.Buckets.Current), qty(r.Buckets.Days1To30), qty(r.Buckets.Days31To60), qty(r.Buckets.Days61To90), qty(r.Buckets.Over90)})
	}
	return table
}

func workerProductivityTable(rows []domain.WorkerProductivityRow) exportTable {
	table := exportTable{
		Title:   "Worker Productivity",
		Headers: []string{"operational_date", "timezone", "daily_cutoff_time", "user_id", "task_type", "tasks_assigned", "tasks_completed", "tasks_cancelled", "expected_duration_secs", "actual_duration_secs", "avg_task_duration_secs", "total_active_hours", "productivity_pct", "utilization_pct", "accuracy_pct"},
	}
	for _, r := range rows {
		taskType := ""
		if r.TaskType != nil {
			taskType = intString(int(*r.TaskType))
		}
		table.Rows = append(table.Rows, []string{date(r.OperationalDate), r.Timezone, r.DailyCutoffTime, r.UserID.String(), taskType, intString(r.TasksAssigned), intString(r.TasksCompleted), intString(r.TasksCancelled), qty(r.ExpectedDurationSecs), qty(r.ActualDurationSecs), qty(r.AvgTaskDurationSecs), qty(r.TotalActiveHours), pct(r.ProductivityPct), pct(r.UtilizationPct), pct(r.AccuracyPct)})
	}
	return table
}

func date(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02")
}

func intString(v int) string {
	return fmt.Sprintf("%d", v)
}

func money(v float64) string {
	return fmt.Sprintf("%.2f", v)
}

func qty(v float64) string {
	return fmt.Sprintf("%.4f", v)
}

func pct(v float64) string {
	return fmt.Sprintf("%.2f", v)
}
