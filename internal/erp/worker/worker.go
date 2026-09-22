package worker

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	erpdomain "github.com/rifqyar/wms-backend/internal/erp/domain"
	"github.com/rifqyar/wms-backend/internal/erp/usecase"
	intdomain "github.com/rifqyar/wms-backend/internal/integration/domain"
)

type SchedulerWorker struct {
	service  *usecase.Service
	log      *zap.Logger
	interval time.Duration
}

func NewSchedulerWorker(service *usecase.Service, log *zap.Logger, interval time.Duration) *SchedulerWorker {
	if interval <= 0 {
		interval = time.Minute
	}
	return &SchedulerWorker{service: service, log: log, interval: interval}
}

func (w *SchedulerWorker) Run(ctx context.Context) {
	w.log.Info("ERP scheduler worker started", zap.Duration("interval", w.interval))
	w.service.RecordWorkerHeartbeat(ctx, "erp_scheduler_worker", true)
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			w.service.RecordWorkerHeartbeat(context.Background(), "erp_scheduler_worker", false)
			w.log.Info("ERP scheduler worker stopping")
			return
		case <-ticker.C:
			w.service.RecordWorkerHeartbeat(ctx, "erp_scheduler_worker", true)
			w.runDue(ctx)
		}
	}
}

func (w *SchedulerWorker) runDue(ctx context.Context) {
	now := time.Now().UTC()
	rows, err := w.service.ListDueSchedulers(ctx, now, 50)
	if err != nil {
		w.log.Error("ERP scheduler: list due failed", zap.Error(err))
		return
	}
	for _, row := range rows {
		next := nextSchedulerRun(row, now)
		status := "SUCCESS"
		if err := w.service.RunScheduledSync(ctx, row); err != nil {
			status = "FAILED"
			w.log.Warn("ERP scheduled sync failed", zap.String("job", row.JobName), zap.String("tenant_id", row.TenantID.String()), zap.Error(err))
		}
		if err := w.service.MarkSchedulerRun(ctx, row.ID, status, &next); err != nil {
			w.log.Warn("ERP scheduler: mark run failed", zap.String("scheduler_id", row.ID.String()), zap.Error(err))
		}
	}
}

func nextSchedulerRun(row erpdomain.Scheduler, now time.Time) time.Time {
	switch row.SyncMode {
	case erpdomain.SyncModeRealtime, erpdomain.SyncModeNearRealtime:
		return now.Add(30 * time.Second)
	case erpdomain.SyncModeScheduled:
		return now.Add(15 * time.Minute)
	default:
		return now.Add(time.Hour)
	}
}

type RetryWorker struct {
	service  *usecase.Service
	log      *zap.Logger
	interval time.Duration
}

func NewRetryWorker(service *usecase.Service, log *zap.Logger, interval time.Duration) *RetryWorker {
	if interval <= 0 {
		interval = time.Minute
	}
	return &RetryWorker{service: service, log: log, interval: interval}
}

func (w *RetryWorker) Run(ctx context.Context) {
	w.log.Info("ERP retry worker started", zap.Duration("interval", w.interval))
	w.service.RecordWorkerHeartbeat(ctx, "erp_retry_worker", true)
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			w.service.RecordWorkerHeartbeat(context.Background(), "erp_retry_worker", false)
			w.log.Info("ERP retry worker stopping")
			return
		case <-ticker.C:
			w.service.RecordWorkerHeartbeat(ctx, "erp_retry_worker", true)
			if count, err := w.service.ProcessRetryJobs(ctx, "erp_retry_worker", 25); err != nil {
				w.log.Error("ERP retry worker failed", zap.Error(err))
			} else if count > 0 {
				w.log.Info("ERP retry worker processed jobs", zap.Int("count", count))
			}
		}
	}
}

type EventConsumer struct {
	service *usecase.Service
	log     *zap.Logger
}

func NewEventConsumer(service *usecase.Service, log *zap.Logger) *EventConsumer {
	return &EventConsumer{service: service, log: log}
}

func (c *EventConsumer) HandleReceivingCompleted(ctx context.Context, record *intdomain.IntegrationOutbox) error {
	payload := struct {
		TenantID    string `json:"tenant_id"`
		ReceivingID string `json:"receiving_id"`
	}{}
	_ = json.Unmarshal(record.EventPayload, &payload)
	tenantID := record.TenantID
	if payload.TenantID != "" {
		if parsed, err := uuid.Parse(payload.TenantID); err == nil {
			tenantID = parsed
		}
	}
	receivingID := record.AggregateID
	if payload.ReceivingID != "" {
		if parsed, err := uuid.Parse(payload.ReceivingID); err == nil {
			receivingID = parsed
		}
	}
	if tenantID == uuid.Nil || receivingID == uuid.Nil {
		return nil
	}
	c.log.Info("ERP GR push requested from receiving event", zap.String("tenant_id", tenantID.String()), zap.String("receiving_id", receivingID.String()))
	return c.service.HandleGoodsReceiptCompleted(ctx, tenantID, receivingID)
}

func (c *EventConsumer) HandlePODConfirmed(ctx context.Context, record *intdomain.IntegrationOutbox) error {
	payload := struct {
		TenantID   string `json:"tenant_id"`
		ShipmentID string `json:"shipment_id"`
	}{}
	_ = json.Unmarshal(record.EventPayload, &payload)
	tenantID := record.TenantID
	if payload.TenantID != "" {
		if parsed, err := uuid.Parse(payload.TenantID); err == nil {
			tenantID = parsed
		}
	}
	shipmentID := record.AggregateID
	if payload.ShipmentID != "" {
		if parsed, err := uuid.Parse(payload.ShipmentID); err == nil {
			shipmentID = parsed
		}
	}
	if tenantID == uuid.Nil || shipmentID == uuid.Nil {
		return nil
	}
	c.log.Info("ERP POD push requested from delivery event", zap.String("tenant_id", tenantID.String()), zap.String("shipment_id", shipmentID.String()))
	return c.service.HandlePODConfirmed(ctx, tenantID, shipmentID)
}
