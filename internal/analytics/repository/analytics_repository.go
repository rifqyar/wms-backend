package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	analyticsDomain "github.com/rifqyar/wms-backend/internal/analytics/domain"
	"github.com/rifqyar/wms-backend/internal/projection/domain"
)

type AnalyticsRepository struct {
	db *gorm.DB
}

func NewAnalyticsRepository(db *gorm.DB) *AnalyticsRepository {
	return &AnalyticsRepository{db: db}
}

func (r *AnalyticsRepository) GetWorkerProductivity(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) ([]domain.WorkerDailyProductivity, error) {
	var records []domain.WorkerDailyProductivity
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID).
		Order("record_date DESC, tasks_completed DESC").
		Limit(limit).
		Find(&records).Error
	if err != nil {
		return nil, err
	}
	if len(records) > 0 {
		return records, nil
	}

	return r.getWorkerProductivityFromTasks(ctx, tenantID, warehouseID, limit)
}

func (r *AnalyticsRepository) getWorkerProductivityFromTasks(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) ([]domain.WorkerDailyProductivity, error) {
	var records []domain.WorkerDailyProductivity
	err := r.db.WithContext(ctx).Raw(`
SELECT
	tenant_id,
	warehouse_id,
	assigned_user_id AS user_id,
	COALESCE(completed_at::date, created_at::date) AS record_date,
	COUNT(*)::int AS tasks_completed,
	COALESCE(AVG(NULLIF(
		CASE
			WHEN actual_duration_secs > 0 THEN actual_duration_secs
			WHEN started_at IS NOT NULL AND completed_at IS NOT NULL THEN EXTRACT(EPOCH FROM (completed_at - started_at))
			ELSE 0
		END, 0
	)), 0) AS avg_task_duration_secs,
	COALESCE(SUM(
		CASE
			WHEN actual_duration_secs > 0 THEN actual_duration_secs
			WHEN started_at IS NOT NULL AND completed_at IS NOT NULL THEN EXTRACT(EPOCH FROM (completed_at - started_at))
			ELSE 0
		END
	) / 3600.0, 0) AS total_active_hours,
	COALESCE(SUM(
		CASE
			WHEN expected_duration_secs > 0 THEN expected_duration_secs
			WHEN actual_duration_secs > 0 THEN actual_duration_secs
			WHEN started_at IS NOT NULL AND completed_at IS NOT NULL THEN EXTRACT(EPOCH FROM (completed_at - started_at))
			ELSE 0
		END
	), 0) AS expected_duration_secs,
	COALESCE(SUM(
		CASE
			WHEN actual_duration_secs > 0 THEN actual_duration_secs
			WHEN started_at IS NOT NULL AND completed_at IS NOT NULL THEN EXTRACT(EPOCH FROM (completed_at - started_at))
			ELSE 0
		END
	), 0) AS actual_duration_secs,
	COALESCE(SUM(travel_time_secs), 0) AS travel_time_secs,
	CASE
		WHEN COALESCE(SUM(
			CASE
				WHEN actual_duration_secs > 0 THEN actual_duration_secs
				WHEN started_at IS NOT NULL AND completed_at IS NOT NULL THEN EXTRACT(EPOCH FROM (completed_at - started_at))
				ELSE 0
			END
		), 0) > 0
		THEN (
			COALESCE(SUM(
				CASE
					WHEN expected_duration_secs > 0 THEN expected_duration_secs
					WHEN actual_duration_secs > 0 THEN actual_duration_secs
					WHEN started_at IS NOT NULL AND completed_at IS NOT NULL THEN EXTRACT(EPOCH FROM (completed_at - started_at))
					ELSE 0
				END
			), 0) / NULLIF(SUM(
				CASE
					WHEN actual_duration_secs > 0 THEN actual_duration_secs
					WHEN started_at IS NOT NULL AND completed_at IS NOT NULL THEN EXTRACT(EPOCH FROM (completed_at - started_at))
					ELSE 0
				END
			), 0)
		) * 100
		ELSE 0
	END AS productivity_pct,
	LEAST((COALESCE(SUM(
		CASE
			WHEN actual_duration_secs > 0 THEN actual_duration_secs
			WHEN started_at IS NOT NULL AND completed_at IS NOT NULL THEN EXTRACT(EPOCH FROM (completed_at - started_at))
			ELSE 0
		END
	), 0) / (8 * 3600)) * 100, 100) AS utilization_pct,
	MAX(COALESCE(completed_at, created_at)) AS updated_at
FROM task.task_tasks
WHERE tenant_id = ?
	AND warehouse_id = ?
	AND task_status = 3
	AND assigned_user_id IS NOT NULL
GROUP BY tenant_id, warehouse_id, assigned_user_id, COALESCE(completed_at::date, created_at::date)
ORDER BY record_date DESC, tasks_completed DESC
LIMIT ?`, tenantID, warehouseID, limit).Scan(&records).Error
	return records, err
}

func (r *AnalyticsRepository) GetBinHeatmap(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) ([]domain.BinHeatmap, error) {
	var records []domain.BinHeatmap
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID).
		Order("heat_score DESC").
		Limit(limit).
		Find(&records).Error
	return records, err
}

func (r *AnalyticsRepository) GetProductABCAnalysis(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) ([]domain.ProductABCAnalysis, error) {
	var records []domain.ProductABCAnalysis
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID).
		Order("volume_turnover DESC, movement_frequency DESC").
		Limit(limit).
		Find(&records).Error
	return records, err
}

func (r *AnalyticsRepository) GetInventoryAging(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) ([]domain.InventoryAging, error) {
	var records []domain.InventoryAging
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID).
		Order("qty_over_90_days DESC, qty_61_to_90_days DESC").
		Limit(limit).
		Find(&records).Error
	return records, err
}

func (r *AnalyticsRepository) GetSupplierPerformance(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.SupplierPerformance, error) {
	var records []domain.SupplierPerformance
	err := r.db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Order("total_deliveries DESC").
		Limit(limit).
		Find(&records).Error
	return records, err
}

func (r *AnalyticsRepository) GetInventoryAgingSummary(ctx context.Context, q analyticsDomain.AnalyticsQuery) (*analyticsDomain.InventoryAgingSummary, error) {
	var total analyticsDomain.AgingBucketSummary
	if err := r.db.WithContext(ctx).Raw(`
SELECT
	COALESCE(SUM(ia.qty_0_to_30_days), 0) AS qty0_to30_days,
	COALESCE(SUM(ia.qty_31_to_60_days), 0) AS qty31_to60_days,
	COALESCE(SUM(ia.qty_61_to_90_days), 0) AS qty61_to90_days,
	COALESCE(SUM(ia.qty_over_90_days), 0) AS qty_over90_days,
	COALESCE(SUM(ia.qty_0_to_30_days + ia.qty_31_to_60_days + ia.qty_61_to_90_days + ia.qty_over_90_days), 0) AS total_qty
FROM projection.inventory_aging ia
WHERE ia.tenant_id = ? AND ia.warehouse_id = ?`, q.TenantID, q.WarehouseID).Scan(&total).Error; err != nil {
		return nil, err
	}

	var bySKU []analyticsDomain.InventoryAgingBySKU
	if err := r.db.WithContext(ctx).Raw(`
SELECT
	ia.product_id,
	COALESCE(p.sku_code, '') AS product_code,
	COALESCE(p.sku_name, '') AS product_name,
	COALESCE(pc.category_code, '') AS category_code,
	ia.qty_0_to_30_days AS qty0_to30_days,
	ia.qty_31_to_60_days AS qty31_to60_days,
	ia.qty_61_to_90_days AS qty61_to90_days,
	ia.qty_over_90_days AS qty_over90_days,
	(ia.qty_0_to_30_days + ia.qty_31_to_60_days + ia.qty_61_to_90_days + ia.qty_over_90_days) AS total_qty
FROM projection.inventory_aging ia
LEFT JOIN master.ms_products p ON p.tenant_id = ia.tenant_id AND p.id = ia.product_id
LEFT JOIN master.ms_product_categories pc ON pc.tenant_id = p.tenant_id AND pc.id = p.category_id
WHERE ia.tenant_id = ? AND ia.warehouse_id = ?
ORDER BY ia.qty_over_90_days DESC, total_qty DESC
LIMIT ?`, q.TenantID, q.WarehouseID, q.Limit).Scan(&bySKU).Error; err != nil {
		return nil, err
	}

	var byCategory []analyticsDomain.InventoryAgingByCategory
	if err := r.db.WithContext(ctx).Raw(`
SELECT
	COALESCE(pc.category_code, 'UNCATEGORIZED') AS category_code,
	COALESCE(SUM(ia.qty_0_to_30_days), 0) AS qty0_to30_days,
	COALESCE(SUM(ia.qty_31_to_60_days), 0) AS qty31_to60_days,
	COALESCE(SUM(ia.qty_61_to_90_days), 0) AS qty61_to90_days,
	COALESCE(SUM(ia.qty_over_90_days), 0) AS qty_over90_days,
	COALESCE(SUM(ia.qty_0_to_30_days + ia.qty_31_to_60_days + ia.qty_61_to_90_days + ia.qty_over_90_days), 0) AS total_qty
FROM projection.inventory_aging ia
LEFT JOIN master.ms_products p ON p.tenant_id = ia.tenant_id AND p.id = ia.product_id
LEFT JOIN master.ms_product_categories pc ON pc.tenant_id = p.tenant_id AND pc.id = p.category_id
WHERE ia.tenant_id = ? AND ia.warehouse_id = ?
GROUP BY COALESCE(pc.category_code, 'UNCATEGORIZED')
ORDER BY qty_over90_days DESC, total_qty DESC
LIMIT ?`, q.TenantID, q.WarehouseID, q.Limit).Scan(&byCategory).Error; err != nil {
		return nil, err
	}

	var byBin []analyticsDomain.InventoryAgingByBin
	if err := r.db.WithContext(ctx).Raw(`
SELECT
	b.bin_location_id AS bin_id,
	COALESCE(bl.bin_code, '') AS bin_code,
	COALESCE(SUM(CASE WHEN (CURRENT_DATE - b.updated_at::date) <= 30 THEN b.qty_on_hand ELSE 0 END), 0) AS qty0_to30_days,
	COALESCE(SUM(CASE WHEN (CURRENT_DATE - b.updated_at::date) BETWEEN 31 AND 60 THEN b.qty_on_hand ELSE 0 END), 0) AS qty31_to60_days,
	COALESCE(SUM(CASE WHEN (CURRENT_DATE - b.updated_at::date) BETWEEN 61 AND 90 THEN b.qty_on_hand ELSE 0 END), 0) AS qty61_to90_days,
	COALESCE(SUM(CASE WHEN (CURRENT_DATE - b.updated_at::date) > 90 THEN b.qty_on_hand ELSE 0 END), 0) AS qty_over90_days,
	COALESCE(SUM(b.qty_on_hand), 0) AS total_qty
FROM inventory.inv_inventory_balance b
LEFT JOIN shared.shared_bin_locations bl ON bl.tenant_id = b.tenant_id AND bl.warehouse_id = b.warehouse_id AND bl.id = b.bin_location_id
WHERE b.tenant_id = ? AND b.warehouse_id = ? AND b.qty_on_hand > 0
GROUP BY b.bin_location_id, bl.bin_code
ORDER BY qty_over90_days DESC, total_qty DESC
LIMIT ?`, q.TenantID, q.WarehouseID, q.Limit).Scan(&byBin).Error; err != nil {
		return nil, err
	}

	var slowMoving []analyticsDomain.SlowMovingStock
	if err := r.db.WithContext(ctx).Raw(`
SELECT
	ia.product_id,
	COALESCE(p.sku_code, '') AS product_code,
	COALESCE(p.sku_name, '') AS product_name,
	COALESCE(pc.category_code, '') AS category_code,
	ia.qty_over_90_days AS qty_over90_days
FROM projection.inventory_aging ia
LEFT JOIN master.ms_products p ON p.tenant_id = ia.tenant_id AND p.id = ia.product_id
LEFT JOIN master.ms_product_categories pc ON pc.tenant_id = p.tenant_id AND pc.id = p.category_id
WHERE ia.tenant_id = ? AND ia.warehouse_id = ? AND ia.qty_over_90_days > 0
ORDER BY ia.qty_over_90_days DESC
LIMIT ?`, q.TenantID, q.WarehouseID, q.Limit).Scan(&slowMoving).Error; err != nil {
		return nil, err
	}

	if bySKU == nil {
		bySKU = []analyticsDomain.InventoryAgingBySKU{}
	}
	if byCategory == nil {
		byCategory = []analyticsDomain.InventoryAgingByCategory{}
	}
	if byBin == nil {
		byBin = []analyticsDomain.InventoryAgingByBin{}
	}
	if slowMoving == nil {
		slowMoving = []analyticsDomain.SlowMovingStock{}
	}
	return &analyticsDomain.InventoryAgingSummary{
		AsOfDate:        q.DateTo,
		Total:           total,
		BySKU:           bySKU,
		ByCategory:      byCategory,
		ByBin:           byBin,
		SlowMovingStock: slowMoving,
	}, nil
}

func (r *AnalyticsRepository) GetWorkerProductivitySummary(ctx context.Context, q analyticsDomain.AnalyticsQuery) (*analyticsDomain.WorkerProductivitySummary, error) {
	var summary analyticsDomain.WorkerProductivitySummary
	if err := r.db.WithContext(ctx).Raw(`
SELECT
	COALESCE(SUM(tasks_completed), 0)::int AS tasks_completed,
	COALESCE(AVG(NULLIF(avg_task_duration_secs, 0)), 0) AS avg_task_duration_secs,
	COALESCE(SUM(total_active_hours), 0) AS total_active_hours,
	COALESCE(AVG(NULLIF(productivity_pct, 0)), 0) AS productivity_pct,
	COALESCE(AVG(NULLIF(utilization_pct, 0)), 0) AS utilization_pct
FROM projection.worker_daily_productivity
WHERE tenant_id = ? AND warehouse_id = ? AND record_date BETWEEN ? AND ?`, q.TenantID, q.WarehouseID, q.DateFrom, q.DateTo).Scan(&summary).Error; err != nil {
		return nil, err
	}
	summary.DateFrom = q.DateFrom
	summary.DateTo = q.DateTo
	summary.Timezone = q.Timezone
	summary.DailyCutoffTime = q.DailyCutoffTime

	var receiver []analyticsDomain.WorkerRoleProductivity
	if err := r.db.WithContext(ctx).Raw(`
SELECT
	r.received_by AS user_id,
	'receiver' AS role,
	COUNT(DISTINCT r.id)::int AS tasks_completed,
	COALESCE(SUM(d.received_qty), 0) AS quantity_handled,
	0 AS avg_duration_secs,
	0 AS productivity_pct
FROM wms.wms_receiving r
JOIN wms.wms_receiving_details d ON d.tenant_id = r.tenant_id AND d.receiving_id = r.id
WHERE r.tenant_id = ? AND r.warehouse_id = ? AND r.received_by IS NOT NULL AND r.received_at::date BETWEEN ? AND ?
GROUP BY r.received_by
ORDER BY quantity_handled DESC
LIMIT ?`, q.TenantID, q.WarehouseID, q.DateFrom, q.DateTo, q.Limit).Scan(&receiver).Error; err != nil {
		return nil, err
	}

	var picker []analyticsDomain.WorkerRoleProductivity
	if err := r.db.WithContext(ctx).Raw(`
SELECT
	COALESCE(p.picked_by, p.assigned_to) AS user_id,
	'picker' AS role,
	COUNT(DISTINCT p.id)::int AS tasks_completed,
	COALESCE(SUM(p.picked_qty), 0) AS quantity_handled,
	COALESCE(AVG(EXTRACT(EPOCH FROM (p.completed_at - p.started_at))), 0) AS avg_duration_secs,
	CASE WHEN COALESCE(SUM(p.picked_qty + p.short_qty), 0) > 0 THEN ROUND((SUM(p.picked_qty) / NULLIF(SUM(p.picked_qty + p.short_qty), 0)) * 100, 2) ELSE 100 END AS productivity_pct
FROM wms.wms_picking p
WHERE p.tenant_id = ? AND p.warehouse_id = ? AND COALESCE(p.picked_at, p.completed_at, p.created_at)::date BETWEEN ? AND ? AND COALESCE(p.picked_by, p.assigned_to) IS NOT NULL
GROUP BY COALESCE(p.picked_by, p.assigned_to)
ORDER BY quantity_handled DESC
LIMIT ?`, q.TenantID, q.WarehouseID, q.DateFrom, q.DateTo, q.Limit).Scan(&picker).Error; err != nil {
		return nil, err
	}

	var taskKPIs []analyticsDomain.TaskTypeKPI
	if err := r.db.WithContext(ctx).Raw(taskKPIQuery(), q.Timezone, q.DailyCutoffTime, q.TenantID, q.WarehouseID, q.DateFrom, q.DateTo).Scan(&taskKPIs).Error; err != nil {
		return nil, err
	}

	if receiver == nil {
		receiver = []analyticsDomain.WorkerRoleProductivity{}
	}
	if picker == nil {
		picker = []analyticsDomain.WorkerRoleProductivity{}
	}
	if taskKPIs == nil {
		taskKPIs = []analyticsDomain.TaskTypeKPI{}
	}
	summary.ReceiverProductivity = receiver
	summary.PickerProductivity = picker
	summary.TaskKPIs = taskKPIs
	return &summary, nil
}

func (r *AnalyticsRepository) GetWarehouseKPI(ctx context.Context, q analyticsDomain.AnalyticsQuery) (*analyticsDomain.WarehouseKPI, error) {
	var daily []analyticsDomain.WarehouseDailyKPI
	if err := r.db.WithContext(ctx).Raw(`
SELECT record_date, receiving_volume, putaway_volume, cross_dock_volume, avg_putaway_time_mins, dock_utilization_pct
FROM projection.warehouse_daily_kpi
WHERE tenant_id = ? AND warehouse_id = ? AND record_date BETWEEN ? AND ?
ORDER BY record_date`, q.TenantID, q.WarehouseID, q.DateFrom, q.DateTo).Scan(&daily).Error; err != nil {
		return nil, err
	}

	if daily == nil {
		daily = []analyticsDomain.WarehouseDailyKPI{}
	}

	kpi := &analyticsDomain.WarehouseKPI{DateFrom: q.DateFrom, DateTo: q.DateTo, Daily: daily}
	for _, row := range daily {
		kpi.ReceivingVolume += row.ReceivingVolume
		kpi.PutawayVolume += row.PutawayVolume
		kpi.CrossDockVolume += row.CrossDockVolume
		kpi.AvgPutawayTimeMins += row.AvgPutawayTimeMins
		kpi.DockUtilizationPct += row.DockUtilizationPct
	}
	if len(daily) > 0 {
		kpi.AvgPutawayTimeMins = kpi.AvgPutawayTimeMins / float64(len(daily))
		kpi.DockUtilizationPct = kpi.DockUtilizationPct / float64(len(daily))
	}

	var taskMetrics struct {
		TaskCompletionTimeSecs float64
		TaskAccuracyPct        float64
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT
	COALESCE(AVG(EXTRACT(EPOCH FROM (completed_at - started_at))) FILTER (WHERE completed_at IS NOT NULL AND started_at IS NOT NULL), 0) AS task_completion_time_secs,
	CASE WHEN COUNT(*) FILTER (WHERE task_status IN (3, 5)) > 0 THEN ROUND(((COUNT(*) FILTER (WHERE task_status = 3))::numeric / (COUNT(*) FILTER (WHERE task_status IN (3, 5)))::numeric) * 100, 2) ELSE 100 END AS task_accuracy_pct
FROM task.task_tasks
WHERE tenant_id = ? AND warehouse_id = ? AND COALESCE(completed_at, started_at, created_at)::date BETWEEN ? AND ?`, q.TenantID, q.WarehouseID, q.DateFrom, q.DateTo).Scan(&taskMetrics).Error; err != nil {
		return nil, err
	}
	kpi.TaskCompletionTimeSecs = taskMetrics.TaskCompletionTimeSecs
	kpi.TaskAccuracyPct = taskMetrics.TaskAccuracyPct

	var efficiencies struct {
		PutawayEfficiencyPct float64
		PickingEfficiencyPct float64
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT
	(SELECT CASE WHEN COUNT(*) > 0 THEN ROUND((COUNT(*) FILTER (WHERE putaway_status = 2)::numeric / COUNT(*)::numeric) * 100, 2) ELSE 0 END
	 FROM wms.wms_putaway
	 WHERE tenant_id = ? AND warehouse_id = ? AND created_at::date BETWEEN ? AND ?) AS putaway_efficiency_pct,
	(SELECT CASE WHEN COALESCE(SUM(picked_qty + short_qty), 0) > 0 THEN ROUND((SUM(picked_qty)::numeric / NULLIF(SUM(picked_qty + short_qty), 0)::numeric) * 100, 2) ELSE 100 END
	 FROM wms.wms_picking
	 WHERE tenant_id = ? AND warehouse_id = ? AND COALESCE(completed_at, picked_at, created_at)::date BETWEEN ? AND ?) AS picking_efficiency_pct`,
		q.TenantID, q.WarehouseID, q.DateFrom, q.DateTo,
		q.TenantID, q.WarehouseID, q.DateFrom, q.DateTo,
	).Scan(&efficiencies).Error; err != nil {
		return nil, err
	}
	kpi.PutawayEfficiencyPct = efficiencies.PutawayEfficiencyPct
	kpi.PickingEfficiencyPct = efficiencies.PickingEfficiencyPct

	return kpi, nil
}

func taskKPIQuery() string {
	return `
SELECT
	t.task_type,
	COUNT(*)::int AS tasks_assigned,
	COUNT(*) FILTER (WHERE t.task_status = 3)::int AS tasks_completed,
	COALESCE(AVG(EXTRACT(EPOCH FROM (t.completed_at - t.started_at))) FILTER (WHERE t.completed_at IS NOT NULL AND t.started_at IS NOT NULL), 0) AS avg_completion_secs,
	CASE WHEN COUNT(*) FILTER (WHERE t.task_status IN (3, 5)) > 0 THEN ROUND(((COUNT(*) FILTER (WHERE t.task_status = 3))::numeric / (COUNT(*) FILTER (WHERE t.task_status IN (3, 5)))::numeric) * 100, 2) ELSE 100 END AS accuracy_pct,
	CASE WHEN COALESCE(SUM(t.actual_duration_secs), 0) > 0 THEN ROUND((SUM(t.expected_duration_secs) / NULLIF(SUM(t.actual_duration_secs), 0)) * 100, 2) ELSE 0 END AS productivity_pct
FROM task.task_tasks t
CROSS JOIN LATERAL (
	SELECT ((COALESCE(t.completed_at, t.started_at, t.created_at) AT TIME ZONE ?) - (?::time - time '00:00'))::date AS operational_date
) op
WHERE t.tenant_id = ? AND t.warehouse_id = ? AND op.operational_date BETWEEN ? AND ?
GROUP BY t.task_type
ORDER BY tasks_completed DESC`
}
