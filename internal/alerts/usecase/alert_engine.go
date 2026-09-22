package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	alertRepo "github.com/rifqyar/wms-backend/internal/alerts/repository"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	projection_domain "github.com/rifqyar/wms-backend/internal/projection/domain"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const (
	defaultLowStockThreshold      = 20.0
	defaultCriticalStockThreshold = 5.0
	defaultSLAWarningWindow       = 2 * time.Hour
	defaultWorkerHeartbeatTimeout = 2 * time.Minute
	defaultShipmentDelayWindow    = 24 * time.Hour
	defaultInvoiceOverdueWindow   = 7 * 24 * time.Hour
	defaultTaskStuckWindow        = 2 * time.Hour
	defaultERPQueueBacklog        = int64(100)
	defaultERPQueueOldestAge      = 30 * time.Minute
	defaultERPCheckpointLag       = 60 * time.Minute
)

type AlertEngine struct {
	db   *gorm.DB
	repo *alertRepo.AlertRepository
	log  *zap.Logger
	cfg  RuleConfig
}

type RuleConfig struct {
	LowStockThreshold      float64
	CriticalStockThreshold float64
	SLAWarningWindow       time.Duration
	WorkerHeartbeatTimeout time.Duration
	ShipmentDelayWindow    time.Duration
	InvoiceOverdueWindow   time.Duration
	TaskStuckWindow        time.Duration
}

func DefaultRuleConfig() RuleConfig {
	return RuleConfig{
		LowStockThreshold:      defaultLowStockThreshold,
		CriticalStockThreshold: defaultCriticalStockThreshold,
		SLAWarningWindow:       defaultSLAWarningWindow,
		WorkerHeartbeatTimeout: defaultWorkerHeartbeatTimeout,
		ShipmentDelayWindow:    defaultShipmentDelayWindow,
		InvoiceOverdueWindow:   defaultInvoiceOverdueWindow,
		TaskStuckWindow:        defaultTaskStuckWindow,
	}
}

func NewAlertEngine(db *gorm.DB, repo *alertRepo.AlertRepository, log *zap.Logger, cfg RuleConfig) *AlertEngine {
	if cfg.LowStockThreshold <= 0 {
		cfg.LowStockThreshold = defaultLowStockThreshold
	}
	if cfg.CriticalStockThreshold <= 0 {
		cfg.CriticalStockThreshold = defaultCriticalStockThreshold
	}
	if cfg.SLAWarningWindow <= 0 {
		cfg.SLAWarningWindow = defaultSLAWarningWindow
	}
	if cfg.WorkerHeartbeatTimeout <= 0 {
		cfg.WorkerHeartbeatTimeout = defaultWorkerHeartbeatTimeout
	}
	if cfg.ShipmentDelayWindow <= 0 {
		cfg.ShipmentDelayWindow = defaultShipmentDelayWindow
	}
	if cfg.InvoiceOverdueWindow <= 0 {
		cfg.InvoiceOverdueWindow = defaultInvoiceOverdueWindow
	}
	if cfg.TaskStuckWindow <= 0 {
		cfg.TaskStuckWindow = defaultTaskStuckWindow
	}
	return &AlertEngine{db: db, repo: repo, log: log, cfg: cfg}
}

func (e *AlertEngine) HandleInventoryMovement(ctx context.Context, record *int_domain.IntegrationOutbox) error {
	var payload struct {
		TenantID    uuid.UUID `json:"tenant_id"`
		WarehouseID uuid.UUID `json:"warehouse_id"`
		ProductID   uuid.UUID `json:"product_id"`
	}
	if err := json.Unmarshal(record.EventPayload, &payload); err != nil {
		return err
	}
	if payload.TenantID == uuid.Nil || payload.WarehouseID == uuid.Nil || payload.ProductID == uuid.Nil {
		return nil
	}
	return e.EvaluateInventoryForProduct(ctx, payload.TenantID, payload.WarehouseID, payload.ProductID)
}

func (e *AlertEngine) HandleBackorderCreated(ctx context.Context, record *int_domain.IntegrationOutbox) error {
	var payload struct {
		SalesOrderID string  `json:"sales_order_id"`
		ProductID    string  `json:"product_id"`
		BackorderQty float64 `json:"backorder_qty"`
		WarehouseID  string  `json:"warehouse_id"`
	}
	if err := json.Unmarshal(record.EventPayload, &payload); err != nil {
		return err
	}
	warehouseID := parseOptionalUUID(payload.WarehouseID)
	entityID := firstNonEmpty(payload.SalesOrderID, record.AggregateID.String())
	dedupe := fmt.Sprintf("BACKORDER_CREATED:%s:%s", entityID, payload.ProductID)
	meta, _ := json.Marshal(payload)
	return e.repo.RaiseOrTouch(ctx, alertRepo.RaiseAlertInput{
		TenantID:    record.TenantID,
		WarehouseID: warehouseID,
		AlertType:   projection_domain.AlertTypeBackorderCreated,
		Severity:    projection_domain.AlertSeverityWarning,
		EntityType:  "SalesOrder",
		EntityID:    entityID,
		DedupeKey:   dedupe,
		Title:       "Backorder created",
		Description: fmt.Sprintf("Backorder quantity %.4f was created for product %s.", payload.BackorderQty, payload.ProductID),
		Metadata:    meta,
	})
}

func (e *AlertEngine) HandleShipmentDeliveryFailed(ctx context.Context, record *int_domain.IntegrationOutbox) error {
	var payload struct {
		ShipmentID string `json:"shipment_id"`
		Reason     string `json:"reason"`
	}
	_ = json.Unmarshal(record.EventPayload, &payload)
	entityID := firstNonEmpty(payload.ShipmentID, record.AggregateID.String())
	meta, _ := json.Marshal(payload)
	return e.repo.RaiseOrTouch(ctx, alertRepo.RaiseAlertInput{
		TenantID:    record.TenantID,
		AlertType:   projection_domain.AlertTypeShipmentException,
		Severity:    projection_domain.AlertSeverityHigh,
		EntityType:  "Shipment",
		EntityID:    entityID,
		DedupeKey:   "SHIPMENT_EXCEPTION:" + entityID,
		Title:       "Shipment delivery failed",
		Description: firstNonEmpty(payload.Reason, "Shipment delivery failed and requires intervention."),
		Metadata:    meta,
	})
}

func (e *AlertEngine) HandleTaskFailed(ctx context.Context, record *int_domain.IntegrationOutbox) error {
	var payload struct {
		TaskID string `json:"task_id"`
		Reason string `json:"reason"`
	}
	_ = json.Unmarshal(record.EventPayload, &payload)
	entityID := firstNonEmpty(payload.TaskID, record.AggregateID.String())
	meta, _ := json.Marshal(payload)
	return e.repo.RaiseOrTouch(ctx, alertRepo.RaiseAlertInput{
		TenantID:    record.TenantID,
		AlertType:   projection_domain.AlertTypeFailedEvent,
		Severity:    projection_domain.AlertSeverityHigh,
		EntityType:  "Task",
		EntityID:    entityID,
		DedupeKey:   "TASK_FAILED:" + entityID,
		Title:       "Task failed",
		Description: firstNonEmpty(payload.Reason, "A warehouse task failed permanently."),
		Metadata:    meta,
	})
}

func (e *AlertEngine) HandleDLQMessage(ctx context.Context, dlqID uuid.UUID, sourceSystem string, payload []byte, errMsg string) error {
	meta, _ := json.Marshal(map[string]any{
		"dlq_id":        dlqID,
		"source_system": sourceSystem,
		"payload":       json.RawMessage(defaultJSON(payload)),
		"error":         errMsg,
	})
	return e.repo.RaiseOrTouch(ctx, alertRepo.RaiseAlertInput{
		TenantID:    uuid.Nil,
		AlertType:   projection_domain.AlertTypeDLQMessage,
		Severity:    projection_domain.AlertSeverityCritical,
		EntityType:  "DeadLetterQueue",
		EntityID:    dlqID.String(),
		DedupeKey:   "DLQ_MESSAGE:" + dlqID.String(),
		Title:       "Message moved to DLQ",
		Description: firstNonEmpty(errMsg, "An event was moved to the dead-letter queue."),
		Metadata:    meta,
	})
}

func (e *AlertEngine) EvaluateScheduledRules(ctx context.Context) error {
	if err := e.EvaluateInventoryHealth(ctx); err != nil {
		e.log.Error("alert inventory rule failed", zap.Error(err))
	}
	if err := e.EvaluateWorkerHeartbeats(ctx); err != nil {
		e.log.Error("alert worker heartbeat rule failed", zap.Error(err))
	}
	if err := e.EvaluateDLQ(ctx); err != nil {
		e.log.Error("alert dlq rule failed", zap.Error(err))
	}
	if err := e.EvaluateFailedOutbox(ctx); err != nil {
		e.log.Error("alert failed outbox rule failed", zap.Error(err))
	}
	if err := e.EvaluateSLA(ctx); err != nil {
		e.log.Error("alert sla rule failed", zap.Error(err))
	}
	if err := e.EvaluateShipments(ctx); err != nil {
		e.log.Error("alert shipment rule failed", zap.Error(err))
	}
	if err := e.EvaluateInvoices(ctx); err != nil {
		e.log.Error("alert invoice/payment rule failed", zap.Error(err))
	}
	if err := e.EvaluateStuckTasks(ctx); err != nil {
		e.log.Error("alert stuck task rule failed", zap.Error(err))
	}
	if err := e.EvaluateERPIntegration(ctx); err != nil {
		e.log.Error("alert ERP integration rule failed", zap.Error(err))
	}
	return nil
}

func (e *AlertEngine) EvaluateInventoryHealth(ctx context.Context) error {
	type row struct {
		TenantID     uuid.UUID
		WarehouseID  uuid.UUID
		ProductID    uuid.UUID
		QtyOnHand    float64
		QtyAvailable float64
		SKUCode      string
	}
	var rows []row
	if err := e.db.WithContext(ctx).Raw(`
SELECT ss.tenant_id, ss.warehouse_id, ss.product_id, ss.qty_on_hand, ss.qty_available, COALESCE(p.sku_code, ss.product_id::text) AS sku_code
FROM projection.stock_summary ss
LEFT JOIN master.ms_products p ON p.tenant_id = ss.tenant_id AND p.id = ss.product_id
WHERE ss.qty_on_hand < ? OR ss.qty_available < ?
LIMIT 500
`, e.cfg.LowStockThreshold, e.cfg.LowStockThreshold).Scan(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		if err := e.raiseInventoryAlert(ctx, row.TenantID, row.WarehouseID, row.ProductID, row.SKUCode, row.QtyOnHand, row.QtyAvailable); err != nil {
			return err
		}
	}
	return nil
}

func (e *AlertEngine) EvaluateInventoryForProduct(ctx context.Context, tenantID, warehouseID, productID uuid.UUID) error {
	type row struct {
		QtyOnHand    float64
		QtyAvailable float64
		SKUCode      string
	}
	var stock row
	err := e.db.WithContext(ctx).Raw(`
SELECT ss.qty_on_hand, ss.qty_available, COALESCE(p.sku_code, ss.product_id::text) AS sku_code
FROM projection.stock_summary ss
LEFT JOIN master.ms_products p ON p.tenant_id = ss.tenant_id AND p.id = ss.product_id
WHERE ss.tenant_id = ? AND ss.warehouse_id = ? AND ss.product_id = ?
`, tenantID, warehouseID, productID).Scan(&stock).Error
	if err != nil {
		return err
	}
	return e.raiseInventoryAlert(ctx, tenantID, warehouseID, productID, stock.SKUCode, stock.QtyOnHand, stock.QtyAvailable)
}

func (e *AlertEngine) raiseInventoryAlert(ctx context.Context, tenantID, warehouseID, productID uuid.UUID, sku string, qtyOnHand, qtyAvailable float64) error {
	warehouseIDPtr := warehouseID
	entityID := productID.String()
	meta, _ := json.Marshal(map[string]any{
		"product_id":     entityID,
		"sku":            sku,
		"qty_on_hand":    qtyOnHand,
		"qty_available":  qtyAvailable,
		"low_threshold":  e.cfg.LowStockThreshold,
		"crit_threshold": e.cfg.CriticalStockThreshold,
	})

	switch {
	case qtyOnHand < 0 || qtyAvailable < 0:
		return e.repo.RaiseOrTouch(ctx, alertRepo.RaiseAlertInput{
			TenantID: tenantID, WarehouseID: &warehouseIDPtr,
			AlertType: projection_domain.AlertTypeNegativeInventory, Severity: projection_domain.AlertSeverityCritical,
			EntityType: "Product", EntityID: entityID, DedupeKey: "NEGATIVE_INVENTORY:" + entityID,
			Title: "Negative inventory detected", Description: fmt.Sprintf("%s has negative inventory in this warehouse.", sku), Metadata: meta,
		})
	case qtyAvailable <= e.cfg.CriticalStockThreshold:
		return e.repo.RaiseOrTouch(ctx, alertRepo.RaiseAlertInput{
			TenantID: tenantID, WarehouseID: &warehouseIDPtr,
			AlertType: projection_domain.AlertTypeCriticalStock, Severity: projection_domain.AlertSeverityHigh,
			EntityType: "Product", EntityID: entityID, DedupeKey: "CRITICAL_STOCK:" + entityID,
			Title: "Critical stock", Description: fmt.Sprintf("%s available quantity is %.4f.", sku, qtyAvailable), Metadata: meta,
		})
	case qtyAvailable <= e.cfg.LowStockThreshold:
		return e.repo.RaiseOrTouch(ctx, alertRepo.RaiseAlertInput{
			TenantID: tenantID, WarehouseID: &warehouseIDPtr,
			AlertType: projection_domain.AlertTypeLowStock, Severity: projection_domain.AlertSeverityWarning,
			EntityType: "Product", EntityID: entityID, DedupeKey: "LOW_STOCK:" + entityID,
			Title: "Low stock", Description: fmt.Sprintf("%s available quantity is %.4f.", sku, qtyAvailable), Metadata: meta,
		})
	default:
		_ = e.repo.ResolveActive(ctx, tenantID, &warehouseIDPtr, "LOW_STOCK:"+entityID)
		_ = e.repo.ResolveActive(ctx, tenantID, &warehouseIDPtr, "CRITICAL_STOCK:"+entityID)
		_ = e.repo.ResolveActive(ctx, tenantID, &warehouseIDPtr, "NEGATIVE_INVENTORY:"+entityID)
	}
	return nil
}

func (e *AlertEngine) EvaluateWorkerHeartbeats(ctx context.Context) error {
	type row struct {
		WorkerName    string
		LastHeartbeat time.Time
		WorkerStatus  int16
	}
	var rows []row
	cutoff := time.Now().UTC().Add(-e.cfg.WorkerHeartbeatTimeout)
	if err := e.db.WithContext(ctx).Raw(`
SELECT worker_name, last_heartbeat, worker_status
FROM observability.obs_worker_heartbeat
WHERE worker_status <> 1 OR last_heartbeat < ?
LIMIT 200
`, cutoff).Scan(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		meta, _ := json.Marshal(row)
		if err := e.repo.RaiseOrTouch(ctx, alertRepo.RaiseAlertInput{
			TenantID: uuid.Nil, AlertType: projection_domain.AlertTypeWorkerOffline, Severity: projection_domain.AlertSeverityHigh,
			EntityType: "WorkerHeartbeat", EntityID: row.WorkerName, DedupeKey: "WORKER_OFFLINE:" + row.WorkerName,
			Title: "Worker offline", Description: fmt.Sprintf("%s heartbeat is stale or inactive.", row.WorkerName), Metadata: meta,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (e *AlertEngine) EvaluateDLQ(ctx context.Context) error {
	type row struct {
		ID           uuid.UUID
		SourceSystem string
		Payload      []byte
		ErrorMessage string
	}
	var rows []row
	if err := e.db.WithContext(ctx).Raw(`
SELECT id, source_system, payload, error_message
FROM observability.obs_dead_letter_queue
WHERE created_at >= NOW() - INTERVAL '7 days'
ORDER BY created_at DESC
LIMIT 200
`).Scan(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		if err := e.HandleDLQMessage(ctx, row.ID, row.SourceSystem, row.Payload, row.ErrorMessage); err != nil {
			return err
		}
	}
	return nil
}

func (e *AlertEngine) EvaluateFailedOutbox(ctx context.Context) error {
	type row struct {
		ID            uuid.UUID
		TenantID      uuid.UUID
		EventType     string
		AggregateType string
		AggregateID   uuid.UUID
		RetryCount    int
	}
	var rows []row
	if err := e.db.WithContext(ctx).Raw(`
SELECT id, tenant_id, event_type, aggregate_type, aggregate_id, retry_count
FROM integration.integration_outbox
WHERE publish_status = 2
ORDER BY created_at DESC
LIMIT 200
`).Scan(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		meta, _ := json.Marshal(row)
		if err := e.repo.RaiseOrTouch(ctx, alertRepo.RaiseAlertInput{
			TenantID: row.TenantID, AlertType: projection_domain.AlertTypeFailedEvent, Severity: projection_domain.AlertSeverityHigh,
			EntityType: firstNonEmpty(row.AggregateType, "IntegrationOutbox"), EntityID: row.AggregateID.String(), DedupeKey: "FAILED_EVENT:" + row.ID.String(),
			Title: "Event processing failed", Description: fmt.Sprintf("%s failed after %d retries.", row.EventType, row.RetryCount), Metadata: meta,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (e *AlertEngine) EvaluateSLA(ctx context.Context) error {
	type row struct {
		ID          uuid.UUID
		TenantID    uuid.UUID
		WarehouseID *uuid.UUID
		OrderNo     string
		SLADeadline time.Time
		Breached    bool
	}
	var rows []row
	deadlineCutoff := time.Now().UTC().Add(e.cfg.SLAWarningWindow)
	if err := e.db.WithContext(ctx).Raw(`
SELECT id, tenant_id, warehouse_id, order_no, sla_deadline,
       CASE WHEN sla_deadline < NOW() THEN TRUE ELSE FALSE END AS breached
FROM oms.oms_sales_orders
WHERE sla_deadline IS NOT NULL
  AND order_status NOT IN (9)
  AND sla_deadline <= ?
LIMIT 300
`, deadlineCutoff).Scan(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		alertType := projection_domain.AlertTypeSLABreachRisk
		severity := projection_domain.AlertSeverityHigh
		title := "SLA breach risk"
		if row.Breached {
			alertType = projection_domain.AlertTypeSLABreached
			severity = projection_domain.AlertSeverityCritical
			title = "SLA breached"
		}
		meta, _ := json.Marshal(row)
		if err := e.repo.RaiseOrTouch(ctx, alertRepo.RaiseAlertInput{
			TenantID: row.TenantID, WarehouseID: row.WarehouseID, AlertType: alertType, Severity: severity,
			EntityType: "SalesOrder", EntityID: row.ID.String(), DedupeKey: string(alertType) + ":" + row.ID.String(),
			Title: title, Description: fmt.Sprintf("Sales order %s SLA deadline is %s.", row.OrderNo, row.SLADeadline.Format(time.RFC3339)), Metadata: meta,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (e *AlertEngine) EvaluateShipments(ctx context.Context) error {
	type row struct {
		ID          uuid.UUID
		TenantID    uuid.UUID
		WarehouseID uuid.UUID
		ShipmentNo  string
		CreatedAt   time.Time
	}
	var rows []row
	delayCutoff := time.Now().UTC().Add(-e.cfg.ShipmentDelayWindow)
	if err := e.db.WithContext(ctx).Raw(`
SELECT id, tenant_id, warehouse_id, shipment_no, created_at
FROM wms.wms_shipments
WHERE shipment_status IN (1,2,3,4,5)
  AND created_at < ?
LIMIT 300
`, delayCutoff).Scan(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		warehouseID := row.WarehouseID
		meta, _ := json.Marshal(row)
		if err := e.repo.RaiseOrTouch(ctx, alertRepo.RaiseAlertInput{
			TenantID: row.TenantID, WarehouseID: &warehouseID, AlertType: projection_domain.AlertTypeShipmentDelay, Severity: projection_domain.AlertSeverityHigh,
			EntityType: "Shipment", EntityID: row.ID.String(), DedupeKey: "SHIPMENT_DELAY:" + row.ID.String(),
			Title: "Shipment delayed", Description: fmt.Sprintf("Shipment %s has not completed within the expected window.", row.ShipmentNo), Metadata: meta,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (e *AlertEngine) EvaluateInvoices(ctx context.Context) error {
	if err := e.evaluateARInvoices(ctx); err != nil {
		return err
	}
	return e.evaluateAPBills(ctx)
}

func (e *AlertEngine) evaluateARInvoices(ctx context.Context) error {
	type row struct {
		ID        uuid.UUID
		TenantID  uuid.UUID
		InvoiceNo string
		CreatedAt time.Time
	}
	var rows []row
	overdueCutoff := time.Now().UTC().Add(-e.cfg.InvoiceOverdueWindow)
	if err := e.db.WithContext(ctx).Raw(`
SELECT id, tenant_id, invoice_no, created_at
FROM oms.ar_invoices
WHERE invoice_status NOT IN ('PAID','CANCELLED')
  AND created_at < ?
LIMIT 300
`, overdueCutoff).Scan(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		meta, _ := json.Marshal(row)
		if err := e.repo.RaiseOrTouch(ctx, alertRepo.RaiseAlertInput{
			TenantID: row.TenantID, AlertType: projection_domain.AlertTypeInvoiceOverdue, Severity: projection_domain.AlertSeverityHigh,
			EntityType: "ARInvoice", EntityID: row.ID.String(), DedupeKey: "INVOICE_OVERDUE:" + row.ID.String(),
			Title: "Invoice overdue", Description: fmt.Sprintf("AR invoice %s is still unpaid.", row.InvoiceNo), Metadata: meta,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (e *AlertEngine) evaluateAPBills(ctx context.Context) error {
	type row struct {
		ID       uuid.UUID
		TenantID uuid.UUID
		BillNo   string
	}
	var rows []row
	overdueCutoff := time.Now().UTC().Add(-e.cfg.InvoiceOverdueWindow)
	if err := e.db.WithContext(ctx).Raw(`
SELECT id, tenant_id, bill_no
FROM oms.ap_vendor_bills
WHERE bill_status NOT IN ('PAID','CANCELLED','REJECTED')
  AND created_at < ?
LIMIT 300
`, overdueCutoff).Scan(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		meta, _ := json.Marshal(row)
		if err := e.repo.RaiseOrTouch(ctx, alertRepo.RaiseAlertInput{
			TenantID: row.TenantID, AlertType: projection_domain.AlertTypePaymentOverdue, Severity: projection_domain.AlertSeverityHigh,
			EntityType: "APVendorBill", EntityID: row.ID.String(), DedupeKey: "PAYMENT_OVERDUE:" + row.ID.String(),
			Title: "Payment overdue", Description: fmt.Sprintf("AP vendor bill %s is still unpaid.", row.BillNo), Metadata: meta,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (e *AlertEngine) EvaluateStuckTasks(ctx context.Context) error {
	type row struct {
		ID          uuid.UUID
		TenantID    uuid.UUID
		WarehouseID uuid.UUID
		TaskType    int16
		CreatedAt   time.Time
	}
	var rows []row
	stuckCutoff := time.Now().UTC().Add(-e.cfg.TaskStuckWindow)
	if err := e.db.WithContext(ctx).Raw(`
SELECT id, tenant_id, warehouse_id, task_type, created_at
FROM task.task_tasks
WHERE task_status IN (0,1,2)
  AND task_type IN (1,5)
  AND created_at < ?
LIMIT 300
`, stuckCutoff).Scan(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		alertType := projection_domain.AlertTypePickingStuck
		title := "Picking stuck"
		if row.TaskType == 5 {
			alertType = projection_domain.AlertTypePackingStuck
			title = "Packing stuck"
		}
		warehouseID := row.WarehouseID
		meta, _ := json.Marshal(row)
		if err := e.repo.RaiseOrTouch(ctx, alertRepo.RaiseAlertInput{
			TenantID: row.TenantID, WarehouseID: &warehouseID, AlertType: alertType, Severity: projection_domain.AlertSeverityHigh,
			EntityType: "Task", EntityID: row.ID.String(), DedupeKey: string(alertType) + ":" + row.ID.String(),
			Title: title, Description: "Warehouse execution task has exceeded the stuck-task threshold.", Metadata: meta,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (e *AlertEngine) EvaluateERPIntegration(ctx context.Context) error {
	type row struct {
		ID           uuid.UUID
		TenantID     uuid.UUID
		ERPType      string
		ErrorType    string
		ErrorMessage string
		ErrorPayload []byte
		CreatedAt    time.Time
	}
	var rows []row
	if err := e.db.WithContext(ctx).Raw(`
SELECT id, tenant_id, erp_type, error_type, error_message, error_payload, created_at
FROM integration.erp_error_logs
WHERE resolved = FALSE
 AND error_type IN (
	'ERP_CONNECTION_FAILED',
	'ERP_AUTH_FAILED',
	'ERP_UNKNOWN_RESULT',
	'ERP_CHECKPOINT_ADVANCE_FAILED',
	'ERP_PO_IMPORT_FAILED',
	'ERP_DO_IMPORT_FAILED',
	'ERP_GR_POST_FAILED',
	'ERP_POD_POST_FAILED',
	'ERP_MAPPING_FAILED',
	'ERP_DUPLICATE_BLOCKED',
	'ERP_RETRY_LIMIT_EXCEEDED'
  )
ORDER BY created_at DESC
LIMIT 300
`).Scan(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		alertType, severity, ok := erpAlertForError(row.ErrorType)
		if !ok {
			continue
		}
		meta, _ := json.Marshal(map[string]any{
			"erp_error_log_id": row.ID,
			"erp_type":         row.ERPType,
			"error_type":       row.ErrorType,
			"error_message":    row.ErrorMessage,
			"payload":          json.RawMessage(defaultJSON(row.ErrorPayload)),
			"created_at":       row.CreatedAt,
		})
		if err := e.repo.RaiseOrTouch(ctx, alertRepo.RaiseAlertInput{
			TenantID: row.TenantID, AlertType: alertType, Severity: severity,
			EntityType: "ERPIntegration", EntityID: row.ID.String(), DedupeKey: fmt.Sprintf("%s:%s:%s", alertType, row.ERPType, row.ErrorMessage),
			Title: erpAlertTitle(alertType), Description: firstNonEmpty(row.ErrorMessage, string(alertType)), Metadata: meta,
		}); err != nil {
			return err
		}
	}
	return e.evaluateERPOperationalAlerts(ctx)
}

func erpAlertForError(errorType string) (projection_domain.AlertType, projection_domain.AlertSeverity, bool) {
	switch strings.ToUpper(strings.TrimSpace(errorType)) {
	case "ERP_CONNECTION_FAILED", "ERP_CONNECTION_DOWN":
		return projection_domain.AlertTypeERPConnectionDown, projection_domain.AlertSeverityCritical, true
	case "ERP_AUTH_FAILED", "AUTH_FAILED", "AUTHENTICATION_FAILED":
		return projection_domain.AlertTypeERPAuthFailed, projection_domain.AlertSeverityCritical, true
	case "ERP_PULL_FAILED", "ERP_CHECKPOINT_ADVANCE_FAILED":
		return projection_domain.AlertTypeERPSyncFailed, projection_domain.AlertSeverityHigh, true
	case "ERP_UNKNOWN_RESULT":
		return projection_domain.AlertTypeERPUnknownResult, projection_domain.AlertSeverityCritical, true
	case "ERP_PO_IMPORT_FAILED":
		return projection_domain.AlertTypeERPPOImportFailed, projection_domain.AlertSeverityHigh, true
	case "ERP_DO_IMPORT_FAILED":
		return projection_domain.AlertTypeERPDOImportFailed, projection_domain.AlertSeverityHigh, true
	case "ERP_GR_POST_FAILED":
		return projection_domain.AlertTypeERPGRPostFailed, projection_domain.AlertSeverityHigh, true
	case "ERP_POD_POST_FAILED":
		return projection_domain.AlertTypeERPPODPostFailed, projection_domain.AlertSeverityHigh, true
	case "ERP_MAPPING_FAILED":
		return projection_domain.AlertTypeERPMappingFailed, projection_domain.AlertSeverityHigh, true
	case "ERP_DUPLICATE_BLOCKED":
		return projection_domain.AlertTypeERPDuplicateBlocked, projection_domain.AlertSeverityWarning, true
	case "ERP_RETRY_LIMIT_EXCEEDED":
		return projection_domain.AlertTypeERPRetryLimitExceeded, projection_domain.AlertSeverityCritical, true
	default:
		return "", "", false
	}
}

func erpAlertTitle(alertType projection_domain.AlertType) string {
	switch alertType {
	case projection_domain.AlertTypeERPConnectionDown:
		return "ERP connection down"
	case projection_domain.AlertTypeERPAuthFailed:
		return "ERP authentication failed"
	case projection_domain.AlertTypeERPSyncFailed:
		return "ERP synchronization failed"
	case projection_domain.AlertTypeERPSyncLag:
		return "ERP sync lag detected"
	case projection_domain.AlertTypeERPQueueBacklog:
		return "ERP queue backlog detected"
	case projection_domain.AlertTypeERPReconMismatch:
		return "ERP reconciliation mismatch"
	case projection_domain.AlertTypeERPUnknownResult:
		return "ERP posting result unknown"
	case projection_domain.AlertTypeERPDLQGrowing:
		return "ERP DLQ growing"
	case projection_domain.AlertTypeERPCheckpointStalled:
		return "ERP checkpoint stalled"
	case projection_domain.AlertTypeERPPOImportFailed:
		return "ERP purchase order import failed"
	case projection_domain.AlertTypeERPDOImportFailed:
		return "ERP delivery order import failed"
	case projection_domain.AlertTypeERPGRPostFailed:
		return "ERP goods receipt posting failed"
	case projection_domain.AlertTypeERPPODPostFailed:
		return "ERP POD posting failed"
	case projection_domain.AlertTypeERPMappingFailed:
		return "ERP mapping failed"
	case projection_domain.AlertTypeERPDuplicateBlocked:
		return "ERP duplicate document blocked"
	case projection_domain.AlertTypeERPRetryLimitExceeded:
		return "ERP retry limit exceeded"
	default:
		return "ERP sync alert"
	}
}

func (e *AlertEngine) evaluateERPOperationalAlerts(ctx context.Context) error {
	if err := e.evaluateERPConnectionAlerts(ctx); err != nil {
		return err
	}
	if err := e.evaluateERPQueueAlerts(ctx); err != nil {
		return err
	}
	if err := e.evaluateERPReconciliationAlerts(ctx); err != nil {
		return err
	}
	if err := e.evaluateERPUnknownResultAlerts(ctx); err != nil {
		return err
	}
	return e.evaluateERPCheckpointAlerts(ctx)
}

func (e *AlertEngine) evaluateERPConnectionAlerts(ctx context.Context) error {
	type row struct {
		TenantID         uuid.UUID
		ERPType          string
		ConnectionStatus string
		LastError        string
	}
	var rows []row
	if err := e.db.WithContext(ctx).Raw(`
SELECT tenant_id, erp_type, connection_status, COALESCE(last_error, '') AS last_error
FROM integration.erp_connections
WHERE enabled = TRUE AND connection_status NOT IN ('CONNECTED','HEALTHY','ACTIVE')
LIMIT 200
`).Scan(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		alertType := projection_domain.AlertTypeERPConnectionDown
		if strings.Contains(strings.ToUpper(row.LastError), "AUTH") || strings.Contains(strings.ToUpper(row.LastError), "LOGIN") {
			alertType = projection_domain.AlertTypeERPAuthFailed
		}
		if err := e.raiseERPOperationalAlert(ctx, row.TenantID, alertType, projection_domain.AlertSeverityCritical, "Connection", row.ERPType, fmt.Sprintf("%s:%s", alertType, row.ERPType), firstNonEmpty(row.LastError, "ERP connection is not healthy."), row); err != nil {
			return err
		}
	}
	return nil
}

func (e *AlertEngine) evaluateERPQueueAlerts(ctx context.Context) error {
	type row struct {
		TenantID         uuid.UUID
		ERPType          string
		QueueDepth       int64
		RetryCount       int64
		DLQCount         int64
		OldestAgeSeconds float64
	}
	var rows []row
	if err := e.db.WithContext(ctx).Raw(`
SELECT tenant_id, erp_type,
       COALESCE(SUM(CASE WHEN job_status IN ('QUEUED','RETRY','PROCESSING') THEN 1 ELSE 0 END), 0)::bigint AS queue_depth,
       COALESCE(SUM(CASE WHEN job_status = 'RETRY' THEN 1 ELSE 0 END), 0)::bigint AS retry_count,
       COALESCE(SUM(CASE WHEN job_status = 'DLQ' THEN 1 ELSE 0 END), 0)::bigint AS dlq_count,
       COALESCE(MAX(EXTRACT(EPOCH FROM (NOW() - created_at))) FILTER (WHERE job_status IN ('QUEUED','RETRY')), 0)::float8 AS oldest_age_seconds
FROM integration.erp_job_queue
GROUP BY tenant_id, erp_type
HAVING COALESCE(SUM(CASE WHEN job_status IN ('QUEUED','RETRY','PROCESSING') THEN 1 ELSE 0 END), 0) > 0
    OR COALESCE(SUM(CASE WHEN job_status = 'DLQ' THEN 1 ELSE 0 END), 0) > 0
LIMIT 300
`).Scan(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		if row.QueueDepth >= defaultERPQueueBacklog || time.Duration(row.OldestAgeSeconds)*time.Second >= defaultERPQueueOldestAge {
			if err := e.raiseERPOperationalAlert(ctx, row.TenantID, projection_domain.AlertTypeERPQueueBacklog, projection_domain.AlertSeverityHigh, "Queue", row.ERPType, fmt.Sprintf("ERP_QUEUE_BACKLOG:%s", row.ERPType), "ERP retry queue is backlogged or stale.", row); err != nil {
				return err
			}
		}
		if row.DLQCount > 0 {
			if err := e.raiseERPOperationalAlert(ctx, row.TenantID, projection_domain.AlertTypeERPDLQGrowing, projection_domain.AlertSeverityCritical, "DLQ", row.ERPType, fmt.Sprintf("ERP_DLQ_GROWING:%s", row.ERPType), "ERP dead-letter queue contains unrecoverable jobs.", row); err != nil {
				return err
			}
		}
		if row.RetryCount >= defaultERPQueueBacklog {
			if err := e.raiseERPOperationalAlert(ctx, row.TenantID, projection_domain.AlertTypeERPRetryOverLimit, projection_domain.AlertSeverityHigh, "Queue", row.ERPType, fmt.Sprintf("ERP_RETRY_OVER_LIMIT:%s", row.ERPType), "ERP retry volume exceeded operational threshold.", row); err != nil {
				return err
			}
		}
	}
	return nil
}

func (e *AlertEngine) evaluateERPReconciliationAlerts(ctx context.Context) error {
	type row struct {
		TenantID      uuid.UUID
		AdapterType   string
		MismatchCount int64
	}
	var rows []row
	if err := e.db.WithContext(ctx).Raw(`
SELECT tenant_id, adapter_type, COUNT(*)::bigint AS mismatch_count
FROM integration.erp_reconciliation_items
WHERE status NOT IN ('MATCHED','RESOLVED')
GROUP BY tenant_id, adapter_type
HAVING COUNT(*) > 0
LIMIT 300
`).Scan(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		if err := e.raiseERPOperationalAlert(ctx, row.TenantID, projection_domain.AlertTypeERPReconMismatch, projection_domain.AlertSeverityHigh, "Reconciliation", row.AdapterType, fmt.Sprintf("ERP_RECONCILIATION_MISMATCH:%s", row.AdapterType), "ERP reconciliation has unresolved mismatches.", row); err != nil {
			return err
		}
	}
	return nil
}

func (e *AlertEngine) evaluateERPUnknownResultAlerts(ctx context.Context) error {
	type row struct {
		TenantID      uuid.UUID
		AdapterType   string
		UnknownCount  int64
		LatestUpdated time.Time
	}
	var rows []row
	if err := e.db.WithContext(ctx).Raw(`
SELECT tenant_id, adapter_type, COUNT(*)::bigint AS unknown_count, MAX(updated_at) AS latest_updated
FROM integration.erp_imported_documents
WHERE status = 'UNKNOWN_RESULT'
GROUP BY tenant_id, adapter_type
HAVING COUNT(*) > 0
LIMIT 300
`).Scan(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		if err := e.raiseERPOperationalAlert(ctx, row.TenantID, projection_domain.AlertTypeERPUnknownResult, projection_domain.AlertSeverityCritical, "Posting", row.AdapterType, fmt.Sprintf("ERP_UNKNOWN_RESULT:%s", row.AdapterType), "ERP accepted-state is uncertain and requires external lookup before retry.", row); err != nil {
			return err
		}
	}
	return nil
}

func (e *AlertEngine) evaluateERPCheckpointAlerts(ctx context.Context) error {
	type row struct {
		TenantID    uuid.UUID
		AdapterType string
		ObjectType  string
		LastStatus  string
		LagSeconds  float64
	}
	var rows []row
	if err := e.db.WithContext(ctx).Raw(`
SELECT tenant_id, adapter_type, object_type, last_status,
       COALESCE(EXTRACT(EPOCH FROM (NOW() - COALESCE(last_completed_at, last_started_at, created_at))), 0)::float8 AS lag_seconds
FROM integration.erp_sync_checkpoints
WHERE last_status IN ('FAILED','STALLED')
   OR COALESCE(last_completed_at, last_started_at, created_at) < NOW() - INTERVAL '60 minutes'
LIMIT 300
`).Scan(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		if row.LastStatus == "FAILED" || row.LastStatus == "STALLED" {
			if err := e.raiseERPOperationalAlert(ctx, row.TenantID, projection_domain.AlertTypeERPCheckpointStalled, projection_domain.AlertSeverityHigh, "Checkpoint", row.AdapterType, fmt.Sprintf("ERP_CHECKPOINT_STALLED:%s:%s", row.AdapterType, row.ObjectType), "ERP sync checkpoint is failed or stalled.", row); err != nil {
				return err
			}
		}
		if time.Duration(row.LagSeconds)*time.Second >= defaultERPCheckpointLag {
			if err := e.raiseERPOperationalAlert(ctx, row.TenantID, projection_domain.AlertTypeERPSyncLag, projection_domain.AlertSeverityHigh, "Checkpoint", row.AdapterType, fmt.Sprintf("ERP_SYNC_LAG:%s:%s", row.AdapterType, row.ObjectType), "ERP checkpoint lag exceeded the operational threshold.", row); err != nil {
				return err
			}
		}
	}
	return nil
}

func (e *AlertEngine) raiseERPOperationalAlert(ctx context.Context, tenantID uuid.UUID, alertType projection_domain.AlertType, severity projection_domain.AlertSeverity, entityType, adapterType, dedupeKey, description string, metadata any) error {
	meta, _ := json.Marshal(metadata)
	return e.repo.RaiseOrTouch(ctx, alertRepo.RaiseAlertInput{
		TenantID:    tenantID,
		AlertType:   alertType,
		Severity:    severity,
		EntityType:  "ERP" + entityType,
		EntityID:    firstNonEmpty(adapterType, string(alertType)),
		DedupeKey:   dedupeKey,
		Title:       erpAlertTitle(alertType),
		Description: description,
		Metadata:    meta,
	})
}

func parseOptionalUUID(raw string) *uuid.UUID {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parsed, err := uuid.Parse(raw)
	if err != nil || parsed == uuid.Nil {
		return nil
	}
	return &parsed
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func defaultJSON(raw []byte) []byte {
	if len(raw) == 0 {
		return []byte("{}")
	}
	return raw
}
