package worker

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	alertRepo "github.com/rifqyar/wms-backend/internal/alerts/repository"
	"github.com/rifqyar/wms-backend/internal/erp/domain"
	"github.com/rifqyar/wms-backend/internal/erp/repository"
	projectionDomain "github.com/rifqyar/wms-backend/internal/projection/domain"
	"go.uber.org/zap"
)

type Worker struct {
	name     string
	repo     repository.Repository
	alerts   *alertRepo.AlertRepository
	log      *zap.Logger
	interval time.Duration
}

func NewERPWorker(repo repository.Repository, log *zap.Logger) *Worker {
	return newWorker("ERP Worker", repo, log, time.Minute)
}

func NewRetryWorker(repo repository.Repository, log *zap.Logger) *Worker {
	return newWorker("ERP Retry Worker", repo, log, 90*time.Second)
}

func NewSchedulerWorker(repo repository.Repository, log *zap.Logger) *Worker {
	return newWorker("ERP Scheduler Worker", repo, log, time.Minute)
}

func NewHealthWorker(repo repository.Repository, log *zap.Logger, alerts ...*alertRepo.AlertRepository) *Worker {
	worker := newWorker("ERP Health Worker", repo, log, 2*time.Minute)
	if len(alerts) > 0 {
		worker.alerts = alerts[0]
	}
	return worker
}

func newWorker(name string, repo repository.Repository, log *zap.Logger, interval time.Duration) *Worker {
	if log == nil {
		log = zap.NewNop()
	}
	return &Worker{name: name, repo: repo, log: log, interval: interval}
}

func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	w.tick(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.tick(ctx)
		}
	}
}

func (w *Worker) tick(ctx context.Context) {
	tenantIDs, err := w.repo.EnabledTenantIDs(ctx)
	if err != nil {
		w.log.Error("erp worker failed to list enabled tenants", zap.String("worker", w.name), zap.Error(err))
		return
	}
	for _, tenantID := range tenantIDs {
		w.recordHeartbeat(ctx, tenantID)
		if w.name == "ERP Health Worker" {
			w.evaluateAlerts(ctx, tenantID)
		}
	}
}

func (w *Worker) recordHeartbeat(ctx context.Context, tenantID uuid.UUID) {
	now := time.Now().UTC()
	_ = w.repo.RecordSyncLog(ctx, &domain.ERPSyncLog{
		ID:         uuid.New(),
		TenantID:   tenantID,
		ObjectType: "foundation",
		Direction:  "INTERNAL",
		SyncMode:   domain.SyncModeManual,
		Status:     "HEARTBEAT",
		Message:    w.name + " active; business synchronization is not enabled in this foundation phase.",
		StartedAt:  now,
		FinishedAt: &now,
	})
}

func (w *Worker) evaluateAlerts(ctx context.Context, tenantID uuid.UUID) {
	if w.alerts == nil {
		return
	}
	health, err := w.repo.Health(ctx, tenantID)
	if err != nil {
		w.log.Error("erp health alert evaluation failed", zap.Error(err))
		return
	}
	meta, _ := json.Marshal(health)
	if health.ConnectionStatus != domain.ConnectionConnected {
		alertType := projectionDomain.AlertTypeERPConnectionDown
		title := "ERP connection down"
		description := "ERP connection is not connected."
		if health.ConnectionStatus == domain.ConnectionAuthFailed || health.ConnectionStatus == domain.ConnectionPermissionDenied {
			alertType = projectionDomain.AlertTypeERPAuthFailed
			title = "ERP authentication failed"
			description = "ERP Service Layer authentication or permission verification failed."
		}
		_ = w.alerts.RaiseOrTouch(ctx, alertRepo.RaiseAlertInput{
			TenantID: tenantID, AlertType: alertType, Severity: projectionDomain.AlertSeverityHigh,
			EntityType: "ERPConnection", EntityID: firstID(health.ConnectionID), DedupeKey: string(alertType) + ":" + firstID(health.ConnectionID),
			Title: title, Description: description, Metadata: meta,
		})
	}
	if health.SchedulerStatus == "STOPPED" && health.FeatureEnabled {
		_ = w.alerts.RaiseOrTouch(ctx, alertRepo.RaiseAlertInput{
			TenantID: tenantID, AlertType: projectionDomain.AlertTypeERPSchedulerStopped, Severity: projectionDomain.AlertSeverityWarning,
			EntityType: "ERPScheduler", EntityID: tenantID.String(), DedupeKey: "ERP_SCHEDULER_STOPPED:" + tenantID.String(),
			Title: "ERP scheduler stopped", Description: "ERP scheduler has no active jobs for an enabled tenant.", Metadata: meta,
		})
	}
	if health.FailedJobs > 0 {
		_ = w.alerts.RaiseOrTouch(ctx, alertRepo.RaiseAlertInput{
			TenantID: tenantID, AlertType: projectionDomain.AlertTypeERPSyncFailed, Severity: projectionDomain.AlertSeverityHigh,
			EntityType: "ERPJobQueue", EntityID: tenantID.String(), DedupeKey: "ERP_SYNC_FAILED:" + tenantID.String(),
			Title: "ERP sync job failed", Description: "One or more ERP foundation jobs are in failed state.", Metadata: meta,
		})
	}
	if health.RetryQueue > 100 {
		_ = w.alerts.RaiseOrTouch(ctx, alertRepo.RaiseAlertInput{
			TenantID: tenantID, AlertType: projectionDomain.AlertTypeERPRetryOverLimit, Severity: projectionDomain.AlertSeverityCritical,
			EntityType: "ERPJobQueue", EntityID: tenantID.String(), DedupeKey: "ERP_RETRY_OVER_LIMIT:" + tenantID.String(),
			Title: "ERP retry queue over limit", Description: "ERP retry queue exceeds the operational threshold.", Metadata: meta,
		})
	}
}

func firstID(id *uuid.UUID) string {
	if id == nil {
		return "tenant"
	}
	return id.String()
}
