package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/erp/adapter"
	"github.com/rifqyar/wms-backend/internal/erp/domain"
	"github.com/rifqyar/wms-backend/internal/infrastructure/security"
	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	integrationdomain "github.com/rifqyar/wms-backend/internal/integration/domain"
	omsdomain "github.com/rifqyar/wms-backend/internal/oms/domain"
	wmsdomain "github.com/rifqyar/wms-backend/internal/wms/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository interface {
	ListERPTypes(ctx context.Context) ([]domain.ERPTypeDefinition, error)
	GetFeatureFlag(ctx context.Context, tenantID uuid.UUID) (*domain.FeatureFlag, error)
	UpsertFeatureFlag(ctx context.Context, flag *domain.FeatureFlag) error
	ListEnabledFeatureFlags(ctx context.Context) ([]domain.FeatureFlag, error)

	UpsertConnection(ctx context.Context, conn *domain.Connection) error
	GetConnection(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) (*domain.Connection, error)
	ListConnections(ctx context.Context, tenantID uuid.UUID) ([]domain.Connection, error)
	UpdateConnectionStatus(ctx context.Context, id uuid.UUID, status domain.ConnectionStatus, errMsg string) error
	UpdateConnectionTestResult(ctx context.Context, id uuid.UUID, status domain.ConnectionStatus, errMsg string, result []byte) error

	UpsertMapping(ctx context.Context, mapping *domain.ObjectMapping) error
	ListMappings(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) ([]domain.ObjectMapping, error)

	UpsertScheduler(ctx context.Context, scheduler *domain.Scheduler) error
	ListSchedulers(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) ([]domain.Scheduler, error)
	ListDueSchedulers(ctx context.Context, now time.Time, limit int) ([]domain.Scheduler, error)
	MarkSchedulerRun(ctx context.Context, id uuid.UUID, status string, nextRunAt *time.Time) error

	ListJobs(ctx context.Context, tenantID uuid.UUID, statuses []domain.JobStatus, limit int) ([]domain.Job, error)
	ClaimDueJobs(ctx context.Context, workerName string, limit int) ([]domain.Job, error)
	CompleteJob(ctx context.Context, jobID uuid.UUID) error
	FailJob(ctx context.Context, jobID uuid.UUID, errMsg string, retryAt *time.Time) error
	RetryJob(ctx context.Context, tenantID, jobID uuid.UUID) error
	ReplayJob(ctx context.Context, tenantID, jobID uuid.UUID, reason string, userID *uuid.UUID) (*domain.Job, error)
	CountFailedJobs(ctx context.Context, tenantID uuid.UUID) (int64, error)
	CountRetryJobs(ctx context.Context, tenantID uuid.UUID) (int64, error)

	ListSyncLogs(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.SyncLog, error)
	ListErrorLogs(ctx context.Context, tenantID uuid.UUID, unresolvedOnly bool, limit int) ([]domain.ErrorLog, error)
	ListPayloadLogs(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.PayloadLog, error)
	SaveSyncLog(ctx context.Context, log *domain.SyncLog) error
	SaveErrorLog(ctx context.Context, log *domain.ErrorLog) error
	QueueErrorRetry(ctx context.Context, tenantID, errorID uuid.UUID) error
	SavePayloadLog(ctx context.Context, log *domain.PayloadLog) error
	UpsertImportedDocument(ctx context.Context, doc *domain.ImportedDocument) (bool, error)
	UpdateImportedDocumentStatus(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, status string, payload []byte, localObjectID *uuid.UUID) error
	GetImportedDocumentByIdempotencyKey(ctx context.Context, tenantID uuid.UUID, key string) (*domain.ImportedDocument, error)
	UpdateImportedDocumentStatusByIdempotencyKey(ctx context.Context, tenantID uuid.UUID, key, status string, payload []byte, localObjectID *uuid.UUID) error
	ListImportedDocuments(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ImportedDocument, error)
	ListImportedDocumentsByObject(ctx context.Context, tenantID uuid.UUID, objectType, direction string, limit int) ([]domain.ImportedDocument, error)
	GetImportedDocumentByLocalObject(ctx context.Context, tenantID uuid.UUID, objectType, direction string, localObjectID uuid.UUID) (*domain.ImportedDocument, error)
	GetImportedDocumentByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.ImportedDocument, error)
	ImportPurchaseOrder(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, po adapter.PurchaseOrder) (*domain.ImportedDocument, bool, error)
	ImportDeliveryOrder(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, delivery adapter.DeliveryOrder) (*domain.ImportedDocument, bool, error)
	BuildGoodsReceiptFromReceiving(ctx context.Context, tenantID, receivingID uuid.UUID) (*adapter.GoodsReceipt, uuid.UUID, error)
	BuildProofOfDeliveryFromShipment(ctx context.Context, tenantID, shipmentID uuid.UUID) (*adapter.ProofOfDelivery, uuid.UUID, error)

	CreateReconciliationRun(ctx context.Context, run *domain.ReconciliationRun) error
	SaveReconciliationItems(ctx context.Context, items []domain.ReconciliationItem) error
	FinishReconciliationRun(ctx context.Context, runID uuid.UUID, status string, totalItems, mismatchCount int, errMsg string) error
	ListReconciliationRuns(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ReconciliationRun, error)
	ListReconciliationItems(ctx context.Context, tenantID uuid.UUID, runID *uuid.UUID, statuses []domain.ReconciliationStatus, limit int) ([]domain.ReconciliationItem, error)
	GetReconciliationItem(ctx context.Context, tenantID, id uuid.UUID) (*domain.ReconciliationItem, error)
	ResolveReconciliationItem(ctx context.Context, tenantID, id uuid.UUID, notes string, userID *uuid.UUID) error
	BuildReconciliationItems(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, warehouseID *uuid.UUID, documentID *uuid.UUID, runID uuid.UUID) ([]domain.ReconciliationItem, error)

	UpsertConflicts(ctx context.Context, conflicts []domain.ERPConflict) error
	ListConflicts(ctx context.Context, tenantID uuid.UUID, statuses []domain.ConflictStatus, limit int) ([]domain.ERPConflict, error)
	GetConflict(ctx context.Context, tenantID, id uuid.UUID) (*domain.ERPConflict, error)
	ResolveConflict(ctx context.Context, tenantID, id uuid.UUID, status domain.ConflictStatus, strategy domain.ConflictResolutionStrategy, notes string, userID *uuid.UUID) error
	ListConflictAuditLogs(ctx context.Context, tenantID, conflictID uuid.UUID) ([]domain.ERPConflictAuditLog, error)
	BuildConflictItems(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, warehouseID *uuid.UUID, documentID *uuid.UUID) ([]domain.ERPConflict, error)

	GetSyncSetting(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, objectType string, warehouseID *uuid.UUID) (*domain.SyncSetting, error)
	UpsertSyncSetting(ctx context.Context, setting *domain.SyncSetting) error
	ListSyncSettings(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) ([]domain.SyncSetting, error)
	GetSyncCheckpoint(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, objectType, direction string, warehouseID *uuid.UUID) (*domain.SyncCheckpoint, error)
	ListSyncCheckpoints(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) ([]domain.SyncCheckpoint, error)
	BeginSyncCheckpoint(ctx context.Context, checkpoint *domain.SyncCheckpoint, pendingHighWater *time.Time, pendingCursor, pendingToken string) error
	CommitSyncCheckpoint(ctx context.Context, checkpoint *domain.SyncCheckpoint, processed, duplicates int) error
	FailSyncCheckpoint(ctx context.Context, checkpoint *domain.SyncCheckpoint, errMsg string) error
	GetOperationalMetrics(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) (*domain.OperationalMetrics, error)
	UpsertWorkerHeartbeat(ctx context.Context, workerName string, status int16) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) q(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.db).WithContext(ctx)
}

func (r *repository) ListERPTypes(ctx context.Context) ([]domain.ERPTypeDefinition, error) {
	var rows []domain.ERPTypeDefinition
	err := r.q(ctx).Where("is_active = TRUE").Order("erp_name ASC").Find(&rows).Error
	return rows, err
}

func (r *repository) GetFeatureFlag(ctx context.Context, tenantID uuid.UUID) (*domain.FeatureFlag, error) {
	var flag domain.FeatureFlag
	err := r.q(ctx).Where("tenant_id = ?", tenantID).First(&flag).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("erp feature flag")
	}
	return &flag, err
}

func (r *repository) UpsertFeatureFlag(ctx context.Context, flag *domain.FeatureFlag) error {
	return r.q(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "tenant_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"enabled", "erp_type", "sync_mode", "enabled_by", "enabled_at", "disabled_at", "updated_at",
		}),
	}).Create(flag).Error
}

func (r *repository) ListEnabledFeatureFlags(ctx context.Context) ([]domain.FeatureFlag, error) {
	var flags []domain.FeatureFlag
	err := r.q(ctx).Where("enabled = TRUE AND erp_type IS NOT NULL").Find(&flags).Error
	return flags, err
}

func (r *repository) UpsertConnection(ctx context.Context, conn *domain.Connection) error {
	return r.q(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "tenant_id"}, {Name: "erp_type"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"connection_name", "base_url", "company_database", "username", "password_secret",
			"authentication_mode", "ssl_enabled", "timeout_seconds", "retry_policy", "enabled",
			"mock_mode", "endpoint_mapping", "field_mapping", "payload_template", "object_mapping",
			"updated_by", "updated_at",
		}),
	}).Create(conn).Error
}

func (r *repository) GetConnection(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) (*domain.Connection, error) {
	var conn domain.Connection
	err := r.q(ctx).Where("tenant_id = ? AND erp_type = ?", tenantID, erpType).First(&conn).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("erp connection")
	}
	return &conn, err
}

func (r *repository) ListConnections(ctx context.Context, tenantID uuid.UUID) ([]domain.Connection, error) {
	var rows []domain.Connection
	err := r.q(ctx).Where("tenant_id = ?", tenantID).Order("created_at DESC").Find(&rows).Error
	return rows, err
}

func (r *repository) UpdateConnectionStatus(ctx context.Context, id uuid.UUID, status domain.ConnectionStatus, errMsg string) error {
	updates := map[string]any{"connection_status": status, "last_error": errMsg, "updated_at": gorm.Expr("NOW()")}
	if status == domain.ConnectionStatusConnected {
		updates["last_success"] = gorm.Expr("NOW()")
		updates["last_failure"] = nil
	} else {
		updates["last_failure"] = gorm.Expr("NOW()")
	}
	return r.q(ctx).Model(&domain.Connection{}).Where("id = ?", id).Updates(updates).Error
}

func (r *repository) UpdateConnectionTestResult(ctx context.Context, id uuid.UUID, status domain.ConnectionStatus, errMsg string, result []byte) error {
	updates := map[string]any{
		"connection_status": status,
		"last_error":        errMsg,
		"last_test_result":  result,
		"updated_at":        gorm.Expr("NOW()"),
	}
	if status == domain.ConnectionStatusConnected {
		updates["last_success"] = gorm.Expr("NOW()")
		updates["last_failure"] = nil
	} else {
		updates["last_failure"] = gorm.Expr("NOW()")
	}
	return r.q(ctx).Model(&domain.Connection{}).Where("id = ?", id).Updates(updates).Error
}

func (r *repository) UpsertMapping(ctx context.Context, mapping *domain.ObjectMapping) error {
	return r.q(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "tenant_id"}, {Name: "erp_type"}, {Name: "object_type"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"local_object_type", "erp_object_type", "field_mapping", "transform_rules", "enabled", "updated_by", "updated_at",
		}),
	}).Create(mapping).Error
}

func (r *repository) ListMappings(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) ([]domain.ObjectMapping, error) {
	var rows []domain.ObjectMapping
	err := r.q(ctx).Where("tenant_id = ? AND erp_type = ?", tenantID, erpType).Order("object_type ASC").Find(&rows).Error
	return rows, err
}

func (r *repository) UpsertScheduler(ctx context.Context, scheduler *domain.Scheduler) error {
	return r.q(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "tenant_id"}, {Name: "erp_type"}, {Name: "job_name"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"object_type", "sync_direction", "sync_mode", "cron_expression", "enabled",
			"next_run_at", "updated_by", "updated_at",
		}),
	}).Create(scheduler).Error
}

func (r *repository) ListSchedulers(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) ([]domain.Scheduler, error) {
	var rows []domain.Scheduler
	err := r.q(ctx).Where("tenant_id = ? AND erp_type = ?", tenantID, erpType).Order("job_name ASC").Find(&rows).Error
	return rows, err
}

func (r *repository) ListDueSchedulers(ctx context.Context, now time.Time, limit int) ([]domain.Scheduler, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var rows []domain.Scheduler
	syncModes := []string{
		string(domain.SyncModeScheduled), string(domain.SyncModeNearRealtime), string(domain.SyncModeRealtime),
		"SCHEDULED", "NEAR_REALTIME", "REALTIME",
	}
	err := r.q(ctx).
		Where("enabled = TRUE AND sync_mode IN ? AND (next_run_at IS NULL OR next_run_at <= ?)", syncModes, now).
		Order("COALESCE(next_run_at, created_at) ASC").
		Limit(limit).
		Find(&rows).Error
	return rows, err
}

func (r *repository) MarkSchedulerRun(ctx context.Context, id uuid.UUID, status string, nextRunAt *time.Time) error {
	updates := map[string]any{
		"last_run_at": gorm.Expr("NOW()"),
		"last_status": status,
		"status":      status,
		"updated_at":  gorm.Expr("NOW()"),
		"next_run_at": nextRunAt,
	}
	return r.q(ctx).Model(&domain.Scheduler{}).Where("id = ?", id).Updates(updates).Error
}

func (r *repository) ListJobs(ctx context.Context, tenantID uuid.UUID, statuses []domain.JobStatus, limit int) ([]domain.Job, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var rows []domain.Job
	q := r.q(ctx).Where("tenant_id = ?", tenantID)
	if len(statuses) > 0 {
		q = q.Where("job_status IN ?", statuses)
	}
	err := q.Order("priority ASC, created_at ASC").Limit(limit).Find(&rows).Error
	return rows, err
}

func (r *repository) ClaimDueJobs(ctx context.Context, workerName string, limit int) ([]domain.Job, error) {
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	var rows []domain.Job
	now := time.Now().UTC()
	leaseUntil := now.Add(10 * time.Minute)
	err := r.q(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.WithContext(ctx).
			Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where(`
				(job_status IN ? AND (next_retry_at IS NULL OR next_retry_at <= ?))
				OR (job_status = ? AND processing_lease_until IS NOT NULL AND processing_lease_until <= ?)
			`, []domain.JobStatus{domain.JobStatusQueued, domain.JobStatusRetry}, now, domain.JobStatusProcessing, now).
			Order("priority ASC, created_at ASC").
			Limit(limit).
			Find(&rows).Error; err != nil {
			return err
		}
		for i, row := range rows {
			if err := tx.WithContext(ctx).Model(&domain.Job{}).
				Where("id = ?", row.ID).
				Updates(map[string]any{
					"job_status":             domain.JobStatusProcessing,
					"status":                 "PROCESSING",
					"locked_by":              workerName,
					"locked_at":              now,
					"last_attempt_at":        now,
					"processing_lease_until": leaseUntil,
					"updated_at":             now,
				}).Error; err != nil {
				return err
			}
			rows[i].JobStatus = domain.JobStatusProcessing
			rows[i].LockedBy = workerName
			rows[i].LockedAt = &now
			rows[i].LastAttemptAt = &now
			rows[i].ProcessingLeaseUntil = &leaseUntil
		}
		return nil
	})
	return rows, err
}

func (r *repository) CompleteJob(ctx context.Context, jobID uuid.UUID) error {
	return r.q(ctx).Model(&domain.Job{}).
		Where("id = ?", jobID).
		Updates(map[string]any{
			"job_status":    domain.JobStatusDone,
			"status":        "DONE",
			"locked_by":     nil,
			"locked_at":     nil,
			"last_error":    "",
			"error_message": "",
			"updated_at":    gorm.Expr("NOW()"),
		}).Error
}

func (r *repository) FailJob(ctx context.Context, jobID uuid.UUID, errMsg string, retryAt *time.Time) error {
	var job domain.Job
	if err := r.q(ctx).Where("id = ?", jobID).First(&job).Error; err != nil {
		return err
	}
	nextRetry := job.RetryCount + 1
	status := domain.JobStatusRetry
	legacyStatus := "RETRY"
	if nextRetry >= job.MaxRetries || isUnknownResultFailure(errMsg) {
		status = domain.JobStatusDLQ
		legacyStatus = "DLQ"
		retryAt = nil
	}
	return r.q(ctx).Model(&domain.Job{}).
		Where("id = ?", jobID).
		Updates(map[string]any{
			"job_status":             status,
			"status":                 legacyStatus,
			"retry_count":            nextRetry,
			"next_retry_at":          retryAt,
			"processing_lease_until": nil,
			"locked_by":              nil,
			"locked_at":              nil,
			"dlq_reason":             dlqReason(status, errMsg),
			"last_error":             errMsg,
			"error_message":          errMsg,
			"updated_at":             gorm.Expr("NOW()"),
		}).Error
}

func (r *repository) RetryJob(ctx context.Context, tenantID, jobID uuid.UUID) error {
	res := r.q(ctx).Model(&domain.Job{}).
		Where("tenant_id = ? AND id = ? AND job_status IN ?", tenantID, jobID, []domain.JobStatus{domain.JobStatusFailed, domain.JobStatusRetry, domain.JobStatusDLQ}).
		Updates(map[string]any{
			"job_status":             domain.JobStatusQueued,
			"status":                 "QUEUED",
			"next_retry_at":          nil,
			"processing_lease_until": nil,
			"locked_by":              nil,
			"locked_at":              nil,
			"dlq_reason":             "",
			"last_error":             "",
			"updated_at":             gorm.Expr("NOW()"),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apperr.ErrNotFound("erp retry job")
	}
	return nil
}

func (r *repository) ReplayJob(ctx context.Context, tenantID, jobID uuid.UUID, reason string, userID *uuid.UUID) (*domain.Job, error) {
	var replay domain.Job
	now := time.Now().UTC()
	err := r.q(ctx).Transaction(func(tx *gorm.DB) error {
		var source domain.Job
		if err := tx.WithContext(ctx).Where("tenant_id = ? AND id = ? AND job_status IN ?", tenantID, jobID, []domain.JobStatus{domain.JobStatusFailed, domain.JobStatusDLQ}).First(&source).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperr.ErrNotFound("erp replay job")
			}
			return err
		}
		replay = source
		replay.ID = uuid.New()
		replay.JobStatus = domain.JobStatusQueued
		replay.RetryCount = 0
		replay.NextRetryAt = nil
		replay.LockedBy = ""
		replay.LockedAt = nil
		replay.ProcessingLeaseUntil = nil
		replay.LastAttemptAt = nil
		replay.DLQReason = ""
		replay.LastError = ""
		replay.ReplayedFromJobID = &source.ID
		replay.ReplayedBy = userID
		replay.ReplayedAt = &now
		replay.CreatedAt = now
		replay.UpdatedAt = now
		replay.IdempotencyKey = strings.Join([]string{source.IdempotencyKey, "replay", now.Format(time.RFC3339Nano)}, "|")
		if replay.IdempotencyKey == "" || strings.HasPrefix(replay.IdempotencyKey, "|") {
			replay.IdempotencyKey = jobIdempotencyKey(&replay)
		}
		if err := tx.WithContext(ctx).Create(&replay).Error; err != nil {
			return err
		}
		audit := domain.ReplayAuditLog{
			ID:             uuid.New(),
			TenantID:       tenantID,
			SourceJobID:    &source.ID,
			ReplayJobID:    &replay.ID,
			Operation:      source.Operation,
			ObjectType:     source.ObjectType,
			IdempotencyKey: replay.IdempotencyKey,
			ReplayReason:   reason,
			ReplayedBy:     userID,
			ReplayedAt:     now,
			Payload:        source.Payload,
		}
		return tx.WithContext(ctx).Create(&audit).Error
	})
	if err != nil {
		return nil, err
	}
	return &replay, nil
}

func (r *repository) CountFailedJobs(ctx context.Context, tenantID uuid.UUID) (int64, error) {
	var count int64
	err := r.q(ctx).Model(&domain.Job{}).Where("tenant_id = ? AND job_status IN ?", tenantID, []domain.JobStatus{domain.JobStatusFailed, domain.JobStatusDLQ}).Count(&count).Error
	return count, err
}

func (r *repository) CountRetryJobs(ctx context.Context, tenantID uuid.UUID) (int64, error) {
	var count int64
	err := r.q(ctx).Model(&domain.Job{}).Where("tenant_id = ? AND job_status = ?", tenantID, domain.JobStatusRetry).Count(&count).Error
	return count, err
}

func (r *repository) ListSyncLogs(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.SyncLog, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var rows []domain.SyncLog
	err := r.q(ctx).Where("tenant_id = ?", tenantID).Order("started_at DESC").Limit(limit).Find(&rows).Error
	return rows, err
}

func (r *repository) ListErrorLogs(ctx context.Context, tenantID uuid.UUID, unresolvedOnly bool, limit int) ([]domain.ErrorLog, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var rows []domain.ErrorLog
	q := r.q(ctx).Where("tenant_id = ?", tenantID)
	if unresolvedOnly {
		q = q.Where("resolved = FALSE")
	}
	err := q.Order("created_at DESC").Limit(limit).Find(&rows).Error
	for i := range rows {
		rows[i].ErrorPayload = security.MaskSensitiveJSON(rows[i].ErrorPayload)
	}
	return rows, err
}

func (r *repository) ListPayloadLogs(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.PayloadLog, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var rows []domain.PayloadLog
	err := r.q(ctx).Where("tenant_id = ?", tenantID).Order("created_at DESC").Limit(limit).Find(&rows).Error
	for i := range rows {
		rows[i].RequestPayload = security.MaskSensitiveJSON(rows[i].RequestPayload)
		rows[i].ResponsePayload = security.MaskSensitiveJSON(rows[i].ResponsePayload)
	}
	return rows, err
}

func (r *repository) SaveSyncLog(ctx context.Context, log *domain.SyncLog) error {
	return r.q(ctx).Create(log).Error
}

func (r *repository) SaveErrorLog(ctx context.Context, log *domain.ErrorLog) error {
	log.ErrorPayload = security.MaskSensitiveJSON(log.ErrorPayload)
	return r.q(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.WithContext(ctx).Create(log).Error; err != nil {
			return err
		}
		return r.raiseERPAlert(ctx, tx, log)
	})
}

func (r *repository) QueueErrorRetry(ctx context.Context, tenantID, errorID uuid.UUID) error {
	var errLog domain.ErrorLog
	if err := r.q(ctx).Where("tenant_id = ? AND id = ?", tenantID, errorID).First(&errLog).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperr.ErrNotFound("erp error")
		}
		return err
	}
	if isUnknownResultFailure(errLog.ErrorType) || isUnknownResultFailure(errLog.ErrorMessage) {
		return apperr.ErrConflict("UNKNOWN_RESULT requires external lookup, reconciliation, and manual review before retry")
	}
	job := &domain.Job{
		ID:            uuid.New(),
		TenantID:      tenantID,
		ERPType:       errLog.ERPType,
		ObjectType:    errLog.ErrorType,
		Operation:     "retry_error",
		ReferenceType: "erp_error_log",
		ReferenceID:   &errLog.ID,
		Payload:       errLog.ErrorPayload,
		JobStatus:     domain.JobStatusQueued,
		Priority:      50,
		MaxRetries:    3,
	}
	job.IdempotencyKey = jobIdempotencyKey(job)
	return r.q(ctx).Transaction(func(tx *gorm.DB) error {
		var existing domain.Job
		err := tx.WithContext(ctx).
			Where("tenant_id = ? AND idempotency_key = ? AND job_status IN ?", tenantID, job.IdempotencyKey, []domain.JobStatus{domain.JobStatusQueued, domain.JobStatusRetry, domain.JobStatusProcessing}).
			First(&existing).Error
		if err == nil {
			job.ID = existing.ID
			if err := tx.WithContext(ctx).Model(&domain.Job{}).Where("id = ?", existing.ID).Updates(map[string]any{
				"job_status":             domain.JobStatusQueued,
				"status":                 "QUEUED",
				"next_retry_at":          nil,
				"processing_lease_until": nil,
				"locked_by":              nil,
				"locked_at":              nil,
				"updated_at":             gorm.Expr("NOW()"),
			}).Error; err != nil {
				return err
			}
		} else if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := tx.WithContext(ctx).Create(job).Error; err != nil {
				return err
			}
		} else {
			return err
		}
		return tx.WithContext(ctx).Model(&domain.ErrorLog{}).
			Where("tenant_id = ? AND id = ?", tenantID, errorID).
			Updates(map[string]any{"job_id": job.ID, "resolved": false}).Error
	})
}

func (r *repository) SavePayloadLog(ctx context.Context, log *domain.PayloadLog) error {
	log.RequestPayload = security.MaskSensitiveJSON(log.RequestPayload)
	log.ResponsePayload = security.MaskSensitiveJSON(log.ResponsePayload)
	return r.q(ctx).Create(log).Error
}

func (r *repository) UpsertImportedDocument(ctx context.Context, doc *domain.ImportedDocument) (bool, error) {
	prepareImportedDocument(doc)
	res := r.q(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "tenant_id"},
			{Name: "idempotency_key"},
		},
		DoNothing: true,
	}).Create(doc)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *repository) UpdateImportedDocumentStatus(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, status string, payload []byte, localObjectID *uuid.UUID) error {
	updates := map[string]any{"status": status, "updated_at": gorm.Expr("NOW()")}
	if len(payload) > 0 {
		updates["payload"] = payload
	}
	if localObjectID != nil {
		updates["local_object_id"] = *localObjectID
		updates["avolex_entity_id"] = *localObjectID
	}
	res := r.q(ctx).Model(&domain.ImportedDocument{}).Where("tenant_id = ? AND id = ?", tenantID, id).Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apperr.ErrNotFound("erp imported document")
	}
	return nil
}

func (r *repository) GetImportedDocumentByIdempotencyKey(ctx context.Context, tenantID uuid.UUID, key string) (*domain.ImportedDocument, error) {
	var row domain.ImportedDocument
	err := r.q(ctx).Where("tenant_id = ? AND idempotency_key = ?", tenantID, key).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("erp imported document")
	}
	return &row, err
}

func (r *repository) UpdateImportedDocumentStatusByIdempotencyKey(ctx context.Context, tenantID uuid.UUID, key, status string, payload []byte, localObjectID *uuid.UUID) error {
	updates := map[string]any{"status": status, "updated_at": gorm.Expr("NOW()")}
	if len(payload) > 0 {
		updates["payload"] = payload
	}
	if localObjectID != nil {
		updates["local_object_id"] = *localObjectID
		updates["avolex_entity_id"] = *localObjectID
	}
	res := r.q(ctx).Model(&domain.ImportedDocument{}).Where("tenant_id = ? AND idempotency_key = ?", tenantID, key).Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apperr.ErrNotFound("erp imported document")
	}
	return nil
}

func (r *repository) ListImportedDocuments(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ImportedDocument, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var rows []domain.ImportedDocument
	err := r.q(ctx).Where("tenant_id = ?", tenantID).Order("created_at DESC").Limit(limit).Find(&rows).Error
	return rows, err
}

func (r *repository) ListImportedDocumentsByObject(ctx context.Context, tenantID uuid.UUID, objectType, direction string, limit int) ([]domain.ImportedDocument, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var rows []domain.ImportedDocument
	err := r.q(ctx).
		Where("tenant_id = ? AND external_object_type = ? AND direction = ?", tenantID, objectType, direction).
		Order("created_at DESC").
		Limit(limit).
		Find(&rows).Error
	return rows, err
}

func (r *repository) GetImportedDocumentByLocalObject(ctx context.Context, tenantID uuid.UUID, objectType, direction string, localObjectID uuid.UUID) (*domain.ImportedDocument, error) {
	var row domain.ImportedDocument
	err := r.q(ctx).
		Where("tenant_id = ? AND external_object_type = ? AND direction = ? AND local_object_id = ?", tenantID, objectType, direction, localObjectID).
		Order("created_at DESC").
		First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("erp sync document")
	}
	return &row, err
}

func (r *repository) GetImportedDocumentByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.ImportedDocument, error) {
	var row domain.ImportedDocument
	err := r.q(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("erp imported document")
	}
	return &row, err
}

func (r *repository) CreateReconciliationRun(ctx context.Context, run *domain.ReconciliationRun) error {
	if run.ID == uuid.Nil {
		run.ID = uuid.New()
	}
	return r.q(ctx).Create(run).Error
}

func (r *repository) SaveReconciliationItems(ctx context.Context, items []domain.ReconciliationItem) error {
	if len(items) == 0 {
		return nil
	}
	for i := range items {
		if items[i].ID == uuid.Nil {
			items[i].ID = uuid.New()
		}
		if len(items[i].Details) == 0 {
			items[i].Details = []byte("{}")
		}
	}
	return r.q(ctx).CreateInBatches(items, 100).Error
}

func (r *repository) FinishReconciliationRun(ctx context.Context, runID uuid.UUID, status string, totalItems, mismatchCount int, errMsg string) error {
	finished := time.Now().UTC()
	return r.q(ctx).Model(&domain.ReconciliationRun{}).
		Where("id = ?", runID).
		Updates(map[string]any{
			"status":         status,
			"finished_at":    &finished,
			"total_items":    totalItems,
			"mismatch_count": mismatchCount,
			"error_message":  errMsg,
		}).Error
}

func (r *repository) ListReconciliationRuns(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ReconciliationRun, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var rows []domain.ReconciliationRun
	err := r.q(ctx).Where("tenant_id = ?", tenantID).Order("started_at DESC").Limit(limit).Find(&rows).Error
	return rows, err
}

func (r *repository) ListReconciliationItems(ctx context.Context, tenantID uuid.UUID, runID *uuid.UUID, statuses []domain.ReconciliationStatus, limit int) ([]domain.ReconciliationItem, error) {
	if limit <= 0 || limit > 1000 {
		limit = 250
	}
	q := r.q(ctx).Where("tenant_id = ?", tenantID)
	if runID != nil {
		q = q.Where("run_id = ?", *runID)
	}
	if len(statuses) > 0 {
		q = q.Where("status IN ?", statuses)
	}
	var rows []domain.ReconciliationItem
	err := q.Order("created_at DESC").Limit(limit).Find(&rows).Error
	return rows, err
}

func (r *repository) GetReconciliationItem(ctx context.Context, tenantID, id uuid.UUID) (*domain.ReconciliationItem, error) {
	var row domain.ReconciliationItem
	err := r.q(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("erp reconciliation item")
	}
	return &row, err
}

func (r *repository) ResolveReconciliationItem(ctx context.Context, tenantID, id uuid.UUID, notes string, userID *uuid.UUID) error {
	now := time.Now().UTC()
	res := r.q(ctx).Model(&domain.ReconciliationItem{}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Updates(map[string]any{
			"status":           domain.ReconciliationStatusResolved,
			"resolved_by":      userID,
			"resolved_at":      &now,
			"resolution_notes": notes,
			"updated_at":       gorm.Expr("NOW()"),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apperr.ErrNotFound("erp reconciliation item")
	}
	return nil
}

func (r *repository) GetSyncSetting(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, objectType string, warehouseID *uuid.UUID) (*domain.SyncSetting, error) {
	var row domain.SyncSetting
	q := r.q(ctx).Where("tenant_id = ? AND adapter_type = ? AND object_type = ?", tenantID, erpType, objectType)
	if warehouseID == nil {
		q = q.Where("warehouse_id IS NULL")
	} else {
		q = q.Where("warehouse_id = ?", *warehouseID)
	}
	err := q.First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		row = defaultSyncSetting(tenantID, erpType, objectType, warehouseID)
		if err := r.UpsertSyncSetting(ctx, &row); err != nil {
			return nil, err
		}
		return &row, nil
	}
	return &row, err
}

func (r *repository) UpsertSyncSetting(ctx context.Context, setting *domain.SyncSetting) error {
	if setting.ID == uuid.Nil {
		setting.ID = uuid.New()
	}
	q := r.q(ctx).Model(&domain.SyncSetting{}).
		Where("tenant_id = ? AND adapter_type = ? AND object_type = ?", setting.TenantID, setting.AdapterType, setting.ObjectType)
	if setting.WarehouseID == nil {
		q = q.Where("warehouse_id IS NULL")
	} else {
		q = q.Where("warehouse_id = ?", *setting.WarehouseID)
	}
	res := q.Updates(map[string]any{
		"sync_batch_size":            setting.SyncBatchSize,
		"sync_overlap_minutes":       setting.SyncOverlapMinutes,
		"sync_timeout_seconds":       setting.SyncTimeoutSeconds,
		"sync_max_pages":             setting.SyncMaxPages,
		"sync_object_enabled":        setting.SyncObjectEnabled,
		"cancellation_sync_policy":   setting.CancellationSyncPolicy,
		"manual_full_resync_allowed": setting.ManualFullResyncAllowed,
		"updated_at":                 gorm.Expr("NOW()"),
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected > 0 {
		return nil
	}
	return r.q(ctx).Create(setting).Error
}

func (r *repository) ListSyncSettings(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) ([]domain.SyncSetting, error) {
	var rows []domain.SyncSetting
	err := r.q(ctx).Where("tenant_id = ? AND adapter_type = ?", tenantID, erpType).Order("object_type ASC").Find(&rows).Error
	return rows, err
}

func (r *repository) GetSyncCheckpoint(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, objectType, direction string, warehouseID *uuid.UUID) (*domain.SyncCheckpoint, error) {
	var row domain.SyncCheckpoint
	q := r.q(ctx).Where("tenant_id = ? AND adapter_type = ? AND object_type = ? AND sync_direction = ?", tenantID, erpType, objectType, direction)
	if warehouseID == nil {
		q = q.Where("warehouse_id IS NULL")
	} else {
		q = q.Where("warehouse_id = ?", *warehouseID)
	}
	err := q.First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		row = domain.SyncCheckpoint{
			ID:            uuid.New(),
			TenantID:      tenantID,
			WarehouseID:   warehouseID,
			AdapterType:   erpType,
			ObjectType:    objectType,
			SyncDirection: direction,
			LastStatus:    "IDLE",
		}
		if err := r.q(ctx).Create(&row).Error; err != nil {
			return nil, err
		}
		return &row, nil
	}
	return &row, err
}

func (r *repository) ListSyncCheckpoints(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) ([]domain.SyncCheckpoint, error) {
	var rows []domain.SyncCheckpoint
	err := r.q(ctx).Where("tenant_id = ? AND adapter_type = ?", tenantID, erpType).Order("object_type ASC, updated_at DESC").Find(&rows).Error
	return rows, err
}

func (r *repository) BeginSyncCheckpoint(ctx context.Context, checkpoint *domain.SyncCheckpoint, pendingHighWater *time.Time, pendingCursor, pendingToken string) error {
	now := time.Now().UTC()
	return r.q(ctx).Model(&domain.SyncCheckpoint{}).
		Where("id = ?", checkpoint.ID).
		Updates(map[string]any{
			"last_started_at":            &now,
			"last_status":                "RUNNING",
			"last_error":                 "",
			"pending_high_water_mark":    pendingHighWater,
			"pending_cursor":             pendingCursor,
			"pending_continuation_token": pendingToken,
			"updated_at":                 gorm.Expr("NOW()"),
		}).Error
}

func (r *repository) CommitSyncCheckpoint(ctx context.Context, checkpoint *domain.SyncCheckpoint, processed, duplicates int) error {
	now := time.Now().UTC()
	updates := map[string]any{
		"last_completed_at":       &now,
		"last_successful_sync_at": &now,
		"last_status":             "SUCCESS",
		"last_error":              "",
		"processed_count":         gorm.Expr("processed_count + ?", processed),
		"duplicate_count":         gorm.Expr("duplicate_count + ?", duplicates),
		"updated_at":              gorm.Expr("NOW()"),
	}
	if checkpoint.PendingHighWaterMark != nil {
		updates["external_high_water_mark"] = checkpoint.PendingHighWaterMark
	}
	if checkpoint.PendingCursor != "" {
		updates["pagination_cursor"] = checkpoint.PendingCursor
	}
	if checkpoint.PendingContinuationToken != "" {
		updates["continuation_token"] = checkpoint.PendingContinuationToken
	}
	updates["pending_high_water_mark"] = nil
	updates["pending_cursor"] = ""
	updates["pending_continuation_token"] = ""
	return r.q(ctx).Model(&domain.SyncCheckpoint{}).Where("id = ?", checkpoint.ID).Updates(updates).Error
}

func (r *repository) FailSyncCheckpoint(ctx context.Context, checkpoint *domain.SyncCheckpoint, errMsg string) error {
	return r.q(ctx).Model(&domain.SyncCheckpoint{}).
		Where("id = ?", checkpoint.ID).
		Updates(map[string]any{
			"last_status":                "FAILED",
			"last_error":                 errMsg,
			"pending_high_water_mark":    nil,
			"pending_cursor":             "",
			"pending_continuation_token": "",
			"updated_at":                 gorm.Expr("NOW()"),
		}).Error
}

func (r *repository) GetOperationalMetrics(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) (*domain.OperationalMetrics, error) {
	now := time.Now().UTC()
	out := &domain.OperationalMetrics{
		TenantID:      tenantID,
		AdapterType:   erpType,
		GeneratedAt:   now,
		AdapterHealth: "UNKNOWN",
	}

	var syncAgg struct {
		SuccessCount int64
		FailureCount int64
		AvgLatency   float64
		P95Latency   float64
		P99Latency   float64
		LastPull     *time.Time
		LastPush     *time.Time
	}
	if err := r.q(ctx).Raw(`
SELECT
	COALESCE(SUM(CASE WHEN status IN ('SUCCESS','DONE','DUPLICATE') THEN 1 ELSE 0 END), 0)::bigint AS success_count,
	COALESCE(SUM(CASE WHEN status NOT IN ('SUCCESS','DONE','DUPLICATE') THEN 1 ELSE 0 END), 0)::bigint AS failure_count,
	COALESCE(AVG(duration_ms), 0)::float8 AS avg_latency,
	COALESCE(percentile_cont(0.95) WITHIN GROUP (ORDER BY duration_ms), 0)::float8 AS p95_latency,
	COALESCE(percentile_cont(0.99) WITHIN GROUP (ORDER BY duration_ms), 0)::float8 AS p99_latency,
	MAX(finished_at) FILTER (WHERE direction = 'inbound' AND status IN ('SUCCESS','DONE')) AS last_pull,
	MAX(finished_at) FILTER (WHERE direction = 'outbound' AND status IN ('SUCCESS','DONE')) AS last_push
FROM integration.erp_sync_logs
WHERE tenant_id = ? AND erp_type = ? AND started_at >= NOW() - INTERVAL '24 hours'
`, tenantID, erpType).Scan(&syncAgg).Error; err != nil {
		return nil, err
	}
	out.SyncSuccessCount = syncAgg.SuccessCount
	out.SyncFailureCount = syncAgg.FailureCount
	out.AverageLatencyMS = syncAgg.AvgLatency
	out.P95LatencyMS = syncAgg.P95Latency
	out.P99LatencyMS = syncAgg.P99Latency
	out.LastSuccessfulPullAt = syncAgg.LastPull
	out.LastSuccessfulPushAt = syncAgg.LastPush
	totalSync := out.SyncSuccessCount + out.SyncFailureCount
	if totalSync > 0 {
		out.SyncSuccessRate = float64(out.SyncSuccessCount) / float64(totalSync)
		out.SyncFailureRate = float64(out.SyncFailureCount) / float64(totalSync)
	}

	var queueAgg struct {
		QueueDepth       int64
		RetryCount       int64
		DLQCount         int64
		OldestAgeSeconds float64
	}
	if err := r.q(ctx).Raw(`
SELECT
	COALESCE(SUM(CASE WHEN job_status IN ('QUEUED','RETRY','PROCESSING') THEN 1 ELSE 0 END), 0)::bigint AS queue_depth,
	COALESCE(SUM(CASE WHEN job_status = 'RETRY' THEN 1 ELSE 0 END), 0)::bigint AS retry_count,
	COALESCE(SUM(CASE WHEN job_status = 'DLQ' THEN 1 ELSE 0 END), 0)::bigint AS dlq_count,
	COALESCE(MAX(EXTRACT(EPOCH FROM (NOW() - created_at))) FILTER (WHERE job_status IN ('QUEUED','RETRY')), 0)::float8 AS oldest_age_seconds
FROM integration.erp_job_queue
WHERE tenant_id = ? AND erp_type = ?
`, tenantID, erpType).Scan(&queueAgg).Error; err != nil {
		return nil, err
	}
	out.QueueDepth = queueAgg.QueueDepth
	out.RetryCount = queueAgg.RetryCount
	out.DLQCount = queueAgg.DLQCount
	out.OldestQueuedJobAgeSeconds = queueAgg.OldestAgeSeconds

	if err := r.q(ctx).Raw(`
SELECT COALESCE(COUNT(*), 0)::bigint
FROM integration.erp_reconciliation_items
WHERE tenant_id = ?
  AND adapter_type = ?
  AND status NOT IN ('MATCHED','RESOLVED')
`, tenantID, erpType).Scan(&out.ReconciliationMismatchCount).Error; err != nil {
		return nil, err
	}

	if err := r.q(ctx).Raw(`
SELECT
	(
		SELECT COALESCE(COUNT(*), 0)::bigint
		FROM integration.erp_imported_documents
		WHERE tenant_id = ? AND adapter_type = ? AND status = 'UNKNOWN_RESULT'
	) +
	(
		SELECT COALESCE(COUNT(*), 0)::bigint
		FROM integration.erp_error_logs
		WHERE tenant_id = ? AND erp_type = ? AND error_type = 'ERP_UNKNOWN_RESULT' AND resolved = FALSE
	) AS unknown_count
`, tenantID, erpType, tenantID, erpType).Scan(&out.UnknownResultCount).Error; err != nil {
		return nil, err
	}

	var checkpointAgg struct {
		LagSeconds float64
		Stalled    int64
	}
	if err := r.q(ctx).Raw(`
SELECT
	COALESCE(MAX(EXTRACT(EPOCH FROM (NOW() - COALESCE(last_completed_at, last_started_at, created_at)))), 0)::float8 AS lag_seconds,
	COALESCE(SUM(CASE WHEN last_status IN ('FAILED','STALLED') THEN 1 ELSE 0 END), 0)::bigint AS stalled
FROM integration.erp_sync_checkpoints
WHERE tenant_id = ? AND adapter_type = ?
`, tenantID, erpType).Scan(&checkpointAgg).Error; err != nil {
		return nil, err
	}
	out.CheckpointLagSeconds = checkpointAgg.LagSeconds

	var processed int64
	if err := r.q(ctx).Raw(`
SELECT COALESCE(COUNT(*), 0)::bigint
FROM integration.erp_imported_documents
WHERE tenant_id = ? AND adapter_type = ? AND updated_at >= NOW() - INTERVAL '1 minute'
`, tenantID, erpType).Scan(&processed).Error; err != nil {
		return nil, err
	}
	out.DocumentsProcessedPerMinute = float64(processed)

	var conn struct {
		Status  string
		Enabled bool
	}
	_ = r.q(ctx).Raw(`
SELECT connection_status AS status, enabled
FROM integration.erp_connections
WHERE tenant_id = ? AND erp_type = ?
ORDER BY updated_at DESC
LIMIT 1
`, tenantID, erpType).Scan(&conn).Error
	out.AdapterHealth = firstString(conn.Status, "UNKNOWN")
	out.ERPConnectivityHealth = out.AdapterHealth
	if !conn.Enabled && conn.Status != "" {
		out.AdapterHealth = "DISABLED"
		out.ERPConnectivityHealth = "DISABLED"
	}

	out.SchedulerHealth = "IDLE"
	var schedulerAgg struct {
		Enabled int64
		Failed  int64
		Stale   int64
	}
	if err := r.q(ctx).Raw(`
SELECT
	COALESCE(SUM(CASE WHEN enabled = TRUE THEN 1 ELSE 0 END), 0)::bigint AS enabled,
	COALESCE(SUM(CASE WHEN last_status = 'FAILED' THEN 1 ELSE 0 END), 0)::bigint AS failed,
	COALESCE(SUM(CASE WHEN enabled = TRUE AND (last_run_at IS NULL OR last_run_at < NOW() - INTERVAL '30 minutes') THEN 1 ELSE 0 END), 0)::bigint AS stale
FROM integration.erp_scheduler
WHERE tenant_id = ? AND erp_type = ?
`, tenantID, erpType).Scan(&schedulerAgg).Error; err != nil {
		return nil, err
	}
	if schedulerAgg.Enabled > 0 {
		out.SchedulerHealth = "HEALTHY"
	}
	if schedulerAgg.Failed > 0 || schedulerAgg.Stale > 0 {
		out.SchedulerHealth = "DEGRADED"
	}

	out.QueueHealth = "HEALTHY"
	if out.DLQCount > 0 || out.OldestQueuedJobAgeSeconds > 1800 {
		out.QueueHealth = "DEGRADED"
	}
	if out.QueueDepth > 100 || out.OldestQueuedJobAgeSeconds > 3600 {
		out.QueueHealth = "CRITICAL"
	}
	if checkpointAgg.Stalled > 0 {
		out.QueueHealth = "DEGRADED"
	}

	out.WorkerHeartbeatHealth = "UNKNOWN"
	var unhealthyWorkers int64
	if err := r.q(ctx).Raw(`
SELECT COALESCE(COUNT(*), 0)::bigint
FROM observability.obs_worker_heartbeat
WHERE worker_name IN ('erp_scheduler_worker', 'erp_retry_worker')
  AND (worker_status <> 1 OR last_heartbeat < NOW() - INTERVAL '2 minutes')
`).Scan(&unhealthyWorkers).Error; err != nil {
		return nil, err
	}
	var knownWorkers int64
	if err := r.q(ctx).Raw(`
SELECT COALESCE(COUNT(*), 0)::bigint
FROM observability.obs_worker_heartbeat
WHERE worker_name IN ('erp_scheduler_worker', 'erp_retry_worker')
`).Scan(&knownWorkers).Error; err != nil {
		return nil, err
	}
	if knownWorkers > 0 {
		out.WorkerHeartbeatHealth = "HEALTHY"
	}
	if unhealthyWorkers > 0 {
		out.WorkerHeartbeatHealth = "DEGRADED"
	}

	return out, nil
}

func (r *repository) UpsertWorkerHeartbeat(ctx context.Context, workerName string, status int16) error {
	return r.q(ctx).Exec(`
INSERT INTO observability.obs_worker_heartbeat (worker_name, last_heartbeat, worker_status)
VALUES (?, NOW(), ?)
ON CONFLICT (worker_name) DO UPDATE SET
	last_heartbeat = NOW(),
	worker_status = EXCLUDED.worker_status
`, workerName, status).Error
}

func (r *repository) BuildReconciliationItems(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, warehouseID *uuid.UUID, documentID *uuid.UUID, runID uuid.UUID) ([]domain.ReconciliationItem, error) {
	var docs []domain.ImportedDocument
	q := r.q(ctx).Where("tenant_id = ? AND adapter_type = ?", tenantID, erpType)
	if warehouseID != nil {
		q = q.Where("warehouse_id = ?", *warehouseID)
	}
	if documentID != nil {
		q = q.Where("id = ?", *documentID)
	}
	if err := q.Order("created_at ASC").Find(&docs).Error; err != nil {
		return nil, err
	}

	items := make([]domain.ReconciliationItem, 0, len(docs)*3+8)
	for _, doc := range docs {
		items = append(items, r.reconcileImportedDocument(ctx, runID, doc)...)
	}
	items = append(items, r.reconcileOrphanAvolexDocuments(ctx, tenantID, erpType, warehouseID, runID)...)
	items = append(items, r.reconcileUnprocessedOutbox(ctx, tenantID, erpType, warehouseID, runID)...)
	return items, nil
}

func (r *repository) UpsertConflicts(ctx context.Context, conflicts []domain.ERPConflict) error {
	if len(conflicts) == 0 {
		return nil
	}
	now := time.Now().UTC()
	return r.q(ctx).Transaction(func(tx *gorm.DB) error {
		for i := range conflicts {
			if conflicts[i].ID == uuid.Nil {
				conflicts[i].ID = uuid.New()
			}
			if conflicts[i].Status == "" {
				conflicts[i].Status = domain.ConflictStatusOpen
			}
			if strings.TrimSpace(conflicts[i].Severity) == "" {
				conflicts[i].Severity = "HIGH"
			}
			if len(conflicts[i].BeforeSnapshot) == 0 {
				conflicts[i].BeforeSnapshot = mustRepoJSON(map[string]any{}, map[string]any{})
			}
			if len(conflicts[i].AfterSnapshot) == 0 {
				conflicts[i].AfterSnapshot = mustRepoJSON(map[string]any{}, map[string]any{})
			}
			conflicts[i].UpdatedAt = now
			if conflicts[i].CreatedAt.IsZero() {
				conflicts[i].CreatedAt = now
			}
			if err := tx.WithContext(ctx).Clauses(clause.OnConflict{
				Columns: []clause.Column{{Name: "tenant_id"}, {Name: "dedupe_key"}},
				DoUpdates: clause.Assignments(map[string]any{
					"warehouse_id":         conflicts[i].WarehouseID,
					"status":               conflicts[i].Status,
					"severity":             conflicts[i].Severity,
					"external_object_type": conflicts[i].ExternalObjectType,
					"external_doc_no":      conflicts[i].ExternalDocNo,
					"external_line_no":     conflicts[i].ExternalLineNo,
					"source_document_no":   conflicts[i].SourceDocumentNo,
					"target_document_no":   conflicts[i].TargetDocumentNo,
					"local_object_type":    conflicts[i].LocalObjectType,
					"local_object_id":      conflicts[i].LocalObjectID,
					"avolex_entity_type":   conflicts[i].AvolexEntityType,
					"avolex_entity_id":     conflicts[i].AvolexEntityID,
					"reason":               conflicts[i].Reason,
					"before_snapshot":      conflicts[i].BeforeSnapshot,
					"after_snapshot":       conflicts[i].AfterSnapshot,
					"resolution_strategy":  "",
					"resolution_notes":     "",
					"resolved_by":          nil,
					"resolved_at":          nil,
					"updated_at":           now,
				}),
			}).Create(&conflicts[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *repository) ListConflicts(ctx context.Context, tenantID uuid.UUID, statuses []domain.ConflictStatus, limit int) ([]domain.ERPConflict, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	q := r.q(ctx).Where("tenant_id = ?", tenantID)
	if len(statuses) > 0 {
		q = q.Where("status IN ?", statuses)
	}
	var rows []domain.ERPConflict
	err := q.Order("created_at DESC").Limit(limit).Find(&rows).Error
	return rows, err
}

func (r *repository) GetConflict(ctx context.Context, tenantID, id uuid.UUID) (*domain.ERPConflict, error) {
	var row domain.ERPConflict
	err := r.q(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("erp conflict")
	}
	return &row, err
}

func (r *repository) ResolveConflict(ctx context.Context, tenantID, id uuid.UUID, status domain.ConflictStatus, strategy domain.ConflictResolutionStrategy, notes string, userID *uuid.UUID) error {
	return r.q(ctx).Transaction(func(tx *gorm.DB) error {
		var current domain.ERPConflict
		if err := tx.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).First(&current).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperr.ErrNotFound("erp conflict")
			}
			return err
		}
		now := time.Now().UTC()
		updates := map[string]any{
			"status":              status,
			"resolution_strategy": strategy,
			"resolution_notes":    notes,
			"resolved_by":         userID,
			"resolved_at":         now,
			"updated_at":          now,
		}
		if err := tx.WithContext(ctx).Model(&domain.ERPConflict{}).
			Where("tenant_id = ? AND id = ?", tenantID, id).
			Updates(updates).Error; err != nil {
			return err
		}
		audit := domain.ERPConflictAuditLog{
			ID:                 uuid.New(),
			TenantID:           tenantID,
			ConflictID:         id,
			Action:             "RESOLVE_CONFLICT",
			FromStatus:         current.Status,
			ToStatus:           status,
			ResolutionStrategy: strategy,
			Notes:              notes,
			ActorID:            userID,
			BeforeSnapshot:     mustRepoJSON(current, map[string]any{}),
			AfterSnapshot: mustRepoJSON(map[string]any{
				"status":              status,
				"resolution_strategy": strategy,
				"resolution_notes":    notes,
				"resolved_by":         userID,
				"resolved_at":         now,
			}, map[string]any{}),
			CreatedAt: now,
		}
		return tx.WithContext(ctx).Create(&audit).Error
	})
}

func (r *repository) ListConflictAuditLogs(ctx context.Context, tenantID, conflictID uuid.UUID) ([]domain.ERPConflictAuditLog, error) {
	var rows []domain.ERPConflictAuditLog
	err := r.q(ctx).
		Where("tenant_id = ? AND conflict_id = ?", tenantID, conflictID).
		Order("created_at ASC").
		Find(&rows).Error
	return rows, err
}

func (r *repository) BuildConflictItems(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, warehouseID *uuid.UUID, documentID *uuid.UUID) ([]domain.ERPConflict, error) {
	var docs []domain.ImportedDocument
	q := r.q(ctx).Where("tenant_id = ? AND adapter_type = ? AND direction = 'inbound'", tenantID, erpType)
	if warehouseID != nil {
		q = q.Where("warehouse_id = ?", *warehouseID)
	}
	if documentID != nil {
		q = q.Where("id = ?", *documentID)
	}
	if err := q.Order("updated_at DESC").Find(&docs).Error; err != nil {
		return nil, err
	}
	conflicts := make([]domain.ERPConflict, 0, len(docs)*3)
	seenDocs := map[string]int{}
	for _, doc := range docs {
		key := strings.ToLower(strings.Join([]string{string(doc.AdapterType), doc.ExternalObjectType, doc.ExternalDocNo}, "|"))
		seenDocs[key]++
		if seenDocs[key] > 1 {
			conflicts = append(conflicts, conflictFromDoc(doc, "DUPLICATE_EXTERNAL_DOCUMENT", nil, "Duplicate external document mapping detected", map[string]any{"duplicate_count": seenDocs[key]}, map[string]any{"imported_document_id": doc.ID}))
		}
		switch doc.ExternalObjectType {
		case "purchase_order":
			conflicts = append(conflicts, r.detectPurchaseOrderConflicts(ctx, doc)...)
		case "delivery_order":
			conflicts = append(conflicts, r.detectDeliveryOrderConflicts(ctx, doc)...)
		}
	}
	return conflicts, nil
}

func (r *repository) reconcileImportedDocument(ctx context.Context, runID uuid.UUID, doc domain.ImportedDocument) []domain.ReconciliationItem {
	items := []domain.ReconciliationItem{}
	items = append(items, r.reconcileMappingConsistency(ctx, runID, doc))
	if doc.LocalObjectID != nil && !r.localObjectExists(ctx, doc) {
		orphan := reconciliationItem(runID, doc, "ORPHANED_ERP_MAPPINGS", domain.ReconciliationStatusTargetMissing, "ERP mapping points to a missing Avolex target document")
		orphan.Severity = "HIGH"
		items = append(items, orphan)
	}
	switch doc.ExternalObjectType {
	case "purchase_order":
		items = append(items, r.reconcilePurchaseOrder(ctx, runID, doc)...)
	case "delivery_order":
		items = append(items, r.reconcileDeliveryOrder(ctx, runID, doc)...)
	case "goods_receipt":
		items = append(items, r.reconcileGoodsReceipt(ctx, runID, doc))
	case "proof_of_delivery":
		items = append(items, r.reconcileProofOfDelivery(ctx, runID, doc))
	}
	return items
}

func (r *repository) reconcileMappingConsistency(ctx context.Context, runID uuid.UUID, doc domain.ImportedDocument) domain.ReconciliationItem {
	item := reconciliationItem(runID, doc, "EXTERNAL_DOCUMENT_MAPPING_CONSISTENCY", domain.ReconciliationStatusMatched, "External document mapping is consistent")
	if strings.TrimSpace(doc.SourceDocumentNo) == "" || strings.TrimSpace(doc.TargetDocumentNo) == "" || doc.LocalObjectID == nil {
		item.Status = domain.ReconciliationStatusMappingMissing
		item.Severity = "HIGH"
		item.Message = "External document mapping is missing source, target, or local object linkage"
		return item
	}
	if !r.localObjectExists(ctx, doc) {
		item.Status = domain.ReconciliationStatusTargetMissing
		item.Severity = "HIGH"
		item.Message = "Mapped Avolex target document no longer exists"
	}
	return item
}

func (r *repository) reconcilePurchaseOrder(ctx context.Context, runID uuid.UUID, doc domain.ImportedDocument) []domain.ReconciliationItem {
	items := []domain.ReconciliationItem{}
	header := reconciliationItem(runID, doc, "ERP_PO_VS_AVOLEX_INBOUND", domain.ReconciliationStatusMatched, "ERP purchase order is linked to Avolex inbound")
	if doc.LocalObjectID == nil || !r.localObjectExists(ctx, doc) {
		header.Status = domain.ReconciliationStatusTargetMissing
		header.Severity = "HIGH"
		header.Message = "Avolex inbound target is missing for ERP purchase order"
		items = append(items, header)
		return items
	}
	items = append(items, header)

	expected := purchaseOrderLinesFromPayload(doc.Payload)
	actual := r.inboundLineQuantities(ctx, doc.TenantID, *doc.LocalObjectID)
	for _, line := range expected {
		lineNo := line.LineNo
		if line.ExternalLineNo != 0 {
			lineNo = line.ExternalLineNo
		}
		item := reconciliationItem(runID, doc, "ERP_PO_LINE_VS_AVOLEX_INBOUND_LINE", domain.ReconciliationStatusMatched, "ERP PO line quantity matches Avolex inbound line")
		item.ExternalLineNo = &lineNo
		item.ExpectedQuantity = floatPtr(line.Quantity)
		actualQty, ok := actual[lineNo]
		item.ActualQuantity = floatPtr(actualQty)
		delta := actualQty - line.Quantity
		item.DeltaQuantity = floatPtr(delta)
		if !ok {
			item.Status = domain.ReconciliationStatusTargetMissing
			item.Severity = "HIGH"
			item.Message = "Avolex inbound line is missing for ERP PO line"
		} else if !quantitiesEqual(line.Quantity, actualQty) {
			item.Status = domain.ReconciliationStatusQuantityMismatch
			item.Severity = "HIGH"
			item.Message = "ERP PO line quantity differs from Avolex inbound expected quantity"
		}
		items = append(items, item)
	}
	return items
}

func (r *repository) reconcileDeliveryOrder(ctx context.Context, runID uuid.UUID, doc domain.ImportedDocument) []domain.ReconciliationItem {
	items := []domain.ReconciliationItem{}
	header := reconciliationItem(runID, doc, "ERP_DO_VS_AVOLEX_OUTBOUND", domain.ReconciliationStatusMatched, "ERP delivery order is linked to Avolex outbound")
	if doc.LocalObjectID == nil || !r.localObjectExists(ctx, doc) {
		header.Status = domain.ReconciliationStatusTargetMissing
		header.Severity = "HIGH"
		header.Message = "Avolex outbound target is missing for ERP delivery order"
		items = append(items, header)
		return items
	}
	items = append(items, header)

	expected := deliveryOrderLinesFromPayload(doc.Payload)
	actual := r.outboundLineQuantities(ctx, doc.TenantID, *doc.LocalObjectID)
	for _, line := range expected {
		lineNo := line.LineNo
		if line.ExternalLineNo != 0 {
			lineNo = line.ExternalLineNo
		}
		item := reconciliationItem(runID, doc, "ERP_DO_LINE_VS_AVOLEX_OUTBOUND_LINE", domain.ReconciliationStatusMatched, "ERP DO line quantity matches Avolex outbound line")
		item.ExternalLineNo = &lineNo
		item.ExpectedQuantity = floatPtr(line.Quantity)
		actualQty, ok := actual[lineNo]
		item.ActualQuantity = floatPtr(actualQty)
		delta := actualQty - line.Quantity
		item.DeltaQuantity = floatPtr(delta)
		if !ok {
			item.Status = domain.ReconciliationStatusTargetMissing
			item.Severity = "HIGH"
			item.Message = "Avolex outbound line is missing for ERP DO line"
		} else if !quantitiesEqual(line.Quantity, actualQty) {
			item.Status = domain.ReconciliationStatusQuantityMismatch
			item.Severity = "HIGH"
			item.Message = "ERP DO line quantity differs from Avolex outbound ordered quantity"
		}
		items = append(items, item)
	}
	return items
}

func (r *repository) reconcileGoodsReceipt(ctx context.Context, runID uuid.UUID, doc domain.ImportedDocument) domain.ReconciliationItem {
	item := reconciliationItem(runID, doc, "RECEIVED_QTY_VS_ERP_GR_POSTED_QTY", domain.ReconciliationStatusMatched, "Received quantity matches ERP GR posted quantity")
	expected := 0.0
	if doc.LocalObjectID != nil {
		expected = r.receivedQuantity(ctx, doc.TenantID, *doc.LocalObjectID)
	}
	actual := goodsReceiptPostedQuantity(doc.Payload)
	item.ExpectedQuantity = floatPtr(expected)
	item.ActualQuantity = floatPtr(actual)
	item.DeltaQuantity = floatPtr(actual - expected)
	if doc.LocalObjectID == nil {
		item.Status = domain.ReconciliationStatusMappingMissing
		item.Severity = "HIGH"
		item.Message = "ERP GR posting is not linked to an Avolex receiving document"
	} else if !quantitiesEqual(expected, actual) {
		item.Status = domain.ReconciliationStatusQuantityMismatch
		item.Severity = "HIGH"
		item.Message = "Avolex accepted receiving quantity differs from ERP GR posted quantity"
	}
	return item
}

func (r *repository) reconcileProofOfDelivery(ctx context.Context, runID uuid.UUID, doc domain.ImportedDocument) domain.ReconciliationItem {
	item := reconciliationItem(runID, doc, "DELIVERED_QTY_VS_ERP_POD_POSTED_QTY", domain.ReconciliationStatusMatched, "Delivered quantity matches ERP POD posted quantity")
	expected := 0.0
	if doc.LocalObjectID != nil {
		expected = r.shippedQuantity(ctx, doc.TenantID, *doc.LocalObjectID)
	}
	actual := podPostedQuantity(doc.Payload)
	item.ExpectedQuantity = floatPtr(expected)
	item.ActualQuantity = floatPtr(actual)
	item.DeltaQuantity = floatPtr(actual - expected)
	if doc.LocalObjectID == nil {
		item.Status = domain.ReconciliationStatusMappingMissing
		item.Severity = "HIGH"
		item.Message = "ERP POD posting is not linked to an Avolex shipment"
	} else if !quantitiesEqual(expected, actual) {
		item.Status = domain.ReconciliationStatusQuantityMismatch
		item.Severity = "HIGH"
		item.Message = "Avolex shipped quantity differs from ERP POD posted quantity"
	}
	return item
}

func (r *repository) reconcileOrphanAvolexDocuments(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, warehouseID *uuid.UUID, runID uuid.UUID) []domain.ReconciliationItem {
	items := []domain.ReconciliationItem{}
	type orphanRow struct {
		ID          uuid.UUID
		WarehouseID uuid.UUID
		DocumentNo  string
		SourceDocNo string
		LocalObject string
		ObjectType  string
	}
	var rows []orphanRow
	inboundQuery := r.q(ctx).Raw(`
SELECT h.id, h.warehouse_id, h.inbound_no AS document_no,
       COALESCE(h.extension_data->>'external_doc_no', h.extension_data->>'doc_no', h.inbound_no) AS source_doc_no,
       'inbound_planning' AS local_object, 'purchase_order' AS object_type
FROM wms.wms_inbound_headers h
LEFT JOIN integration.erp_imported_documents d
  ON d.tenant_id = h.tenant_id AND d.local_object_id = h.id AND d.external_object_type = 'purchase_order'
WHERE h.tenant_id = ?
  AND h.extension_data->>'source' = 'ERP'
  AND d.id IS NULL
  AND (?::uuid IS NULL OR h.warehouse_id = ?::uuid)
`, tenantID, warehouseID, warehouseID).Scan(&rows)
	if inboundQuery.Error == nil {
		for _, row := range rows {
			items = append(items, orphanAvolexItem(runID, tenantID, erpType, row))
		}
	}

	rows = nil
	outboundQuery := r.q(ctx).Raw(`
SELECT h.id, h.warehouse_id, h.outbound_no AS document_no,
       COALESCE(h.extension_data->>'external_doc_no', h.extension_data->>'doc_no', h.outbound_no) AS source_doc_no,
       'outbound_request' AS local_object, 'delivery_order' AS object_type
FROM wms.wms_outbound_headers h
LEFT JOIN integration.erp_imported_documents d
  ON d.tenant_id = h.tenant_id AND d.local_object_id = h.id AND d.external_object_type = 'delivery_order'
WHERE h.tenant_id = ?
  AND h.extension_data->>'source' = 'ERP'
  AND d.id IS NULL
  AND (?::uuid IS NULL OR h.warehouse_id = ?::uuid)
`, tenantID, warehouseID, warehouseID).Scan(&rows)
	if outboundQuery.Error == nil {
		for _, row := range rows {
			items = append(items, orphanAvolexItem(runID, tenantID, erpType, row))
		}
	}
	return items
}

func (r *repository) reconcileUnprocessedOutbox(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, warehouseID *uuid.UUID, runID uuid.UUID) []domain.ReconciliationItem {
	type outboxRow struct {
		ID            uuid.UUID
		AggregateType string
		AggregateID   uuid.UUID
		EventType     string
		PublishStatus int16
		RetryCount    int
	}
	var rows []outboxRow
	err := r.q(ctx).Raw(`
SELECT id, aggregate_type, aggregate_id, event_type, publish_status, retry_count
FROM integration.integration_outbox
WHERE tenant_id = ?
  AND publish_status <> 1
  AND event_type IN ('AvolexInboundCreatedFromERPPO', 'AvolexOutboundCreatedFromERPDO', 'ReceivingCompleted', 'PODConfirmed')
ORDER BY created_at ASC
LIMIT 500
`, tenantID).Scan(&rows).Error
	if err != nil {
		return nil
	}
	items := make([]domain.ReconciliationItem, 0, len(rows))
	for _, row := range rows {
		localID := row.AggregateID
		status := domain.ReconciliationStatusManualReview
		if row.PublishStatus == 2 {
			status = domain.ReconciliationStatusConflict
		}
		items = append(items, domain.ReconciliationItem{
			RunID:              runID,
			TenantID:           tenantID,
			WarehouseID:        warehouseID,
			AdapterType:        erpType,
			ReconciliationType: "UNPROCESSED_INTEGRATION_EVENTS",
			Status:             status,
			Severity:           "HIGH",
			LocalObjectType:    row.AggregateType,
			LocalObjectID:      &localID,
			Message:            "Integration outbox event is not published",
			Details: mustRepoJSON(map[string]any{
				"event_type":     row.EventType,
				"publish_status": row.PublishStatus,
				"retry_count":    row.RetryCount,
			}, map[string]any{}),
		})
	}
	return items
}

func orphanAvolexItem(runID uuid.UUID, tenantID uuid.UUID, erpType domain.ERPType, row struct {
	ID          uuid.UUID
	WarehouseID uuid.UUID
	DocumentNo  string
	SourceDocNo string
	LocalObject string
	ObjectType  string
}) domain.ReconciliationItem {
	localID := row.ID
	warehouseID := row.WarehouseID
	return domain.ReconciliationItem{
		RunID:              runID,
		TenantID:           tenantID,
		WarehouseID:        &warehouseID,
		AdapterType:        erpType,
		ReconciliationType: "ORPHANED_AVOLEX_DOCUMENTS",
		Status:             domain.ReconciliationStatusSourceMissing,
		Severity:           "HIGH",
		ExternalObjectType: row.ObjectType,
		ExternalDocNo:      row.SourceDocNo,
		SourceDocumentNo:   row.SourceDocNo,
		TargetDocumentNo:   row.DocumentNo,
		LocalObjectType:    row.LocalObject,
		LocalObjectID:      &localID,
		AvolexEntityType:   row.LocalObject,
		AvolexEntityID:     &localID,
		Message:            "Avolex document has ERP source metadata but no ERP imported document mapping",
		Details:            mustRepoJSON(row, map[string]any{}),
	}
}

func (r *repository) localObjectExists(ctx context.Context, doc domain.ImportedDocument) bool {
	if doc.LocalObjectID == nil {
		return false
	}
	table := ""
	switch doc.ExternalObjectType {
	case "purchase_order":
		table = "wms.wms_inbound_headers"
	case "delivery_order":
		table = "wms.wms_outbound_headers"
	case "goods_receipt":
		table = "wms.wms_receiving"
	case "proof_of_delivery":
		table = "wms.wms_shipments"
	default:
		return true
	}
	var count int64
	_ = r.q(ctx).Table(table).Where("tenant_id = ? AND id = ?", doc.TenantID, *doc.LocalObjectID).Count(&count).Error
	return count > 0
}

func reconciliationItem(runID uuid.UUID, doc domain.ImportedDocument, recType string, status domain.ReconciliationStatus, message string) domain.ReconciliationItem {
	return domain.ReconciliationItem{
		RunID:              runID,
		TenantID:           doc.TenantID,
		WarehouseID:        doc.WarehouseID,
		AdapterType:        doc.AdapterType,
		ReconciliationType: recType,
		Status:             status,
		Severity:           severityForStatus(status),
		ExternalObjectType: doc.ExternalObjectType,
		ExternalDocNo:      doc.ExternalDocNo,
		ExternalLineNo:     doc.ExternalLineNum,
		SourceDocumentNo:   doc.SourceDocumentNo,
		TargetDocumentNo:   doc.TargetDocumentNo,
		LocalObjectType:    doc.LocalObjectType,
		LocalObjectID:      doc.LocalObjectID,
		AvolexEntityType:   doc.AvolexEntityType,
		AvolexEntityID:     doc.AvolexEntityID,
		Message:            message,
		Details: mustRepoJSON(map[string]any{
			"imported_document_id": doc.ID,
			"idempotency_key":      doc.IdempotencyKey,
			"correlation_id":       doc.CorrelationID,
			"sync_status":          doc.Status,
		}, map[string]any{}),
	}
}

func severityForStatus(status domain.ReconciliationStatus) string {
	switch status {
	case domain.ReconciliationStatusMatched, domain.ReconciliationStatusResolved:
		return "INFO"
	case domain.ReconciliationStatusPartial, domain.ReconciliationStatusManualReview:
		return "WARNING"
	default:
		return "HIGH"
	}
}

func (r *repository) detectPurchaseOrderConflicts(ctx context.Context, doc domain.ImportedDocument) []domain.ERPConflict {
	if doc.LocalObjectID == nil {
		return nil
	}
	expected := purchaseOrderLinesFromPayload(doc.Payload)
	if len(expected) == 0 {
		return nil
	}
	localLines := r.inboundLineSnapshots(ctx, doc.TenantID, *doc.LocalObjectID)
	state := r.inboundExecutionState(ctx, doc.TenantID, *doc.LocalObjectID)
	status := externalStatusFromPayload(doc.Payload)
	conflicts := make([]domain.ERPConflict, 0, len(expected)+2)
	expectedByLine := map[int]adapter.DocumentLine{}
	for _, line := range expected {
		lineNo := normalizedExternalLine(line)
		expectedByLine[lineNo] = line
		local, ok := localLines[lineNo]
		if !ok {
			continue
		}
		if !quantitiesEqual(line.Quantity, local.Quantity) && state.ReceivedQty > 0 {
			conflicts = append(conflicts, conflictFromDoc(doc, "ERP_PO_QUANTITY_CHANGED_AFTER_RECEIVING_STARTED", &lineNo, "ERP PO quantity changed after receiving had already started", map[string]any{
				"erp_quantity":      line.Quantity,
				"avolex_quantity":   local.Quantity,
				"received_quantity": state.ReceivedQty,
			}, map[string]any{"recommended_action": "manual_review"}))
		}
		if !sameTrimmed(line.WarehouseCode, local.WarehouseCode) && state.HasExecution {
			conflicts = append(conflicts, conflictFromDoc(doc, "WAREHOUSE_MAPPING_CHANGED_MID_PROCESS", &lineNo, "ERP warehouse mapping changed after warehouse execution started", map[string]any{"erp_warehouse_code": line.WarehouseCode, "avolex_warehouse_code": local.WarehouseCode}, map[string]any{"recommended_action": "manual_review"}))
		}
		if !sameTrimmed(line.ItemCode, local.ItemCode) && state.HasExecution {
			conflicts = append(conflicts, conflictFromDoc(doc, "PRODUCT_MAPPING_CHANGED", &lineNo, "ERP product mapping changed after warehouse execution started", map[string]any{"erp_item_code": line.ItemCode, "avolex_item_code": local.ItemCode}, map[string]any{"recommended_action": "manual_review"}))
		}
		if !sameTrimmed(line.UOM, local.UOM) && state.HasExecution {
			conflicts = append(conflicts, conflictFromDoc(doc, "UOM_CHANGED", &lineNo, "ERP UOM changed after warehouse execution started", map[string]any{"erp_uom": line.UOM, "avolex_uom": local.UOM}, map[string]any{"recommended_action": "manual_review"}))
		}
		if state.ReceivedQty > line.Quantity {
			conflicts = append(conflicts, conflictFromDoc(doc, "RECEIVED_QUANTITY_EXCEEDS_SOURCE_QUANTITY", &lineNo, "Avolex received quantity exceeds ERP PO source quantity", map[string]any{"erp_quantity": line.Quantity, "received_quantity": state.ReceivedQty}, map[string]any{"recommended_action": "create_adjustment_or_supervisor_waiver"}))
		}
	}
	for lineNo, local := range localLines {
		if _, ok := expectedByLine[lineNo]; !ok && state.HasExecution {
			conflicts = append(conflicts, conflictFromDoc(doc, "EXTERNAL_LINE_REMOVED", &lineNo, "ERP PO line was removed after Avolex execution data existed", map[string]any{"avolex_quantity": local.Quantity, "received_quantity": state.ReceivedQty}, map[string]any{"recommended_action": "manual_review"}))
		}
	}
	if isCancelledExternalStatus(status) && state.ReceivedQty > 0 {
		conflicts = append(conflicts, conflictFromDoc(doc, "ERP_PO_CANCELLED_AFTER_PARTIAL_RECEIVING", nil, "ERP PO was cancelled after receiving had started", map[string]any{"erp_status": status, "received_quantity": state.ReceivedQty}, map[string]any{"recommended_action": "cancel_remaining_or_compensate"}))
	}
	if status != "" && !statusCompatibleWithLocal(status, state.LocalStatus) {
		conflicts = append(conflicts, conflictFromDoc(doc, "AVOLEX_AND_ERP_STATUSES_DIVERGE", nil, "ERP PO status diverges from Avolex inbound status", map[string]any{"erp_status": status, "avolex_status": state.LocalStatus}, map[string]any{"recommended_action": "manual_review"}))
	}
	return conflicts
}

func (r *repository) detectDeliveryOrderConflicts(ctx context.Context, doc domain.ImportedDocument) []domain.ERPConflict {
	if doc.LocalObjectID == nil {
		return nil
	}
	expected := deliveryOrderLinesFromPayload(doc.Payload)
	if len(expected) == 0 {
		return nil
	}
	localLines := r.outboundLineSnapshots(ctx, doc.TenantID, *doc.LocalObjectID)
	state := r.outboundExecutionState(ctx, doc.TenantID, *doc.LocalObjectID)
	status := externalStatusFromPayload(doc.Payload)
	conflicts := make([]domain.ERPConflict, 0, len(expected)+2)
	expectedByLine := map[int]adapter.DocumentLine{}
	for _, line := range expected {
		lineNo := normalizedExternalLine(line)
		expectedByLine[lineNo] = line
		local, ok := localLines[lineNo]
		if !ok {
			continue
		}
		if !quantitiesEqual(line.Quantity, local.Quantity) && state.AllocatedQty > 0 {
			conflicts = append(conflicts, conflictFromDoc(doc, "ERP_DO_CHANGED_AFTER_ALLOCATION", &lineNo, "ERP DO quantity changed after allocation had already started", map[string]any{"erp_quantity": line.Quantity, "avolex_quantity": local.Quantity, "allocated_quantity": state.AllocatedQty}, map[string]any{"recommended_action": "manual_review"}))
		}
		if !sameTrimmed(line.WarehouseCode, local.WarehouseCode) && state.HasExecution {
			conflicts = append(conflicts, conflictFromDoc(doc, "WAREHOUSE_MAPPING_CHANGED_MID_PROCESS", &lineNo, "ERP warehouse mapping changed after outbound execution started", map[string]any{"erp_warehouse_code": line.WarehouseCode, "avolex_warehouse_code": local.WarehouseCode}, map[string]any{"recommended_action": "manual_review"}))
		}
		if !sameTrimmed(line.ItemCode, local.ItemCode) && state.HasExecution {
			conflicts = append(conflicts, conflictFromDoc(doc, "PRODUCT_MAPPING_CHANGED", &lineNo, "ERP product mapping changed after outbound execution started", map[string]any{"erp_item_code": line.ItemCode, "avolex_item_code": local.ItemCode}, map[string]any{"recommended_action": "manual_review"}))
		}
		if !sameTrimmed(line.UOM, local.UOM) && state.HasExecution {
			conflicts = append(conflicts, conflictFromDoc(doc, "UOM_CHANGED", &lineNo, "ERP UOM changed after outbound execution started", map[string]any{"erp_uom": line.UOM, "avolex_uom": local.UOM}, map[string]any{"recommended_action": "manual_review"}))
		}
		if state.ShippedQty > line.Quantity {
			conflicts = append(conflicts, conflictFromDoc(doc, "DELIVERED_QUANTITY_EXCEEDS_SOURCE_QUANTITY", &lineNo, "Avolex delivered quantity exceeds ERP DO source quantity", map[string]any{"erp_quantity": line.Quantity, "delivered_quantity": state.ShippedQty}, map[string]any{"recommended_action": "create_adjustment_or_supervisor_waiver"}))
		}
	}
	for lineNo, local := range localLines {
		if _, ok := expectedByLine[lineNo]; !ok && state.HasExecution {
			conflicts = append(conflicts, conflictFromDoc(doc, "EXTERNAL_LINE_REMOVED", &lineNo, "ERP DO line was removed after Avolex execution data existed", map[string]any{"avolex_quantity": local.Quantity, "allocated_quantity": state.AllocatedQty, "picked_quantity": state.PickedQty}, map[string]any{"recommended_action": "manual_review"}))
		}
	}
	if isCancelledExternalStatus(status) && state.PickedQty > 0 {
		conflicts = append(conflicts, conflictFromDoc(doc, "ERP_DO_CANCELLED_AFTER_PICKING_STARTED", nil, "ERP DO was cancelled after picking had started", map[string]any{"erp_status": status, "picked_quantity": state.PickedQty}, map[string]any{"recommended_action": "cancel_remaining_or_compensate"}))
	}
	if status != "" && !statusCompatibleWithLocal(status, state.LocalStatus) {
		conflicts = append(conflicts, conflictFromDoc(doc, "AVOLEX_AND_ERP_STATUSES_DIVERGE", nil, "ERP DO status diverges from Avolex outbound status", map[string]any{"erp_status": status, "avolex_status": state.LocalStatus}, map[string]any{"recommended_action": "manual_review"}))
	}
	return conflicts
}

type localLineSnapshot struct {
	LineNo        int
	Quantity      float64
	ItemCode      string
	WarehouseCode string
	UOM           string
}

type localExecutionState struct {
	LocalStatus  string
	ReceivedQty  float64
	AllocatedQty float64
	PickedQty    float64
	ShippedQty   float64
	HasExecution bool
}

func conflictFromDoc(doc domain.ImportedDocument, conflictType string, lineNo *int, reason string, before map[string]any, after map[string]any) domain.ERPConflict {
	linePart := "header"
	if lineNo != nil {
		linePart = fmt.Sprintf("line:%d", *lineNo)
	}
	localID := ""
	if doc.LocalObjectID != nil {
		localID = doc.LocalObjectID.String()
	}
	dedupe := strings.ToLower(strings.Join([]string{string(doc.AdapterType), conflictType, doc.ExternalObjectType, doc.ExternalDocNo, linePart, localID}, "|"))
	return domain.ERPConflict{
		ID:                 uuid.New(),
		TenantID:           doc.TenantID,
		WarehouseID:        doc.WarehouseID,
		AdapterType:        doc.AdapterType,
		ConflictType:       conflictType,
		Status:             domain.ConflictStatusOpen,
		Severity:           "HIGH",
		DedupeKey:          dedupe,
		ExternalObjectType: doc.ExternalObjectType,
		ExternalDocNo:      doc.ExternalDocNo,
		ExternalLineNo:     lineNo,
		SourceDocumentNo:   doc.SourceDocumentNo,
		TargetDocumentNo:   doc.TargetDocumentNo,
		LocalObjectType:    doc.LocalObjectType,
		LocalObjectID:      doc.LocalObjectID,
		AvolexEntityType:   doc.AvolexEntityType,
		AvolexEntityID:     doc.AvolexEntityID,
		Reason:             reason,
		BeforeSnapshot: mustRepoJSON(mergeConflictSnapshot(before, map[string]any{
			"imported_document_id": doc.ID,
			"idempotency_key":      doc.IdempotencyKey,
			"correlation_id":       doc.CorrelationID,
			"sync_status":          doc.Status,
		}), map[string]any{}),
		AfterSnapshot: mustRepoJSON(after, map[string]any{}),
	}
}

func purchaseOrderLinesFromPayload(raw []byte) []adapter.DocumentLine {
	var po adapter.PurchaseOrder
	if err := json.Unmarshal(raw, &po); err == nil && len(po.Lines) > 0 {
		return normalizeLineNumbers(po.Lines)
	}
	var wrapper struct {
		PurchaseOrder adapter.PurchaseOrder `json:"purchase_order"`
	}
	_ = json.Unmarshal(raw, &wrapper)
	return normalizeLineNumbers(wrapper.PurchaseOrder.Lines)
}

func deliveryOrderLinesFromPayload(raw []byte) []adapter.DocumentLine {
	var delivery adapter.DeliveryOrder
	if err := json.Unmarshal(raw, &delivery); err == nil && len(delivery.Lines) > 0 {
		return normalizeLineNumbers(delivery.Lines)
	}
	var wrapper struct {
		DeliveryOrder adapter.DeliveryOrder `json:"delivery_order"`
	}
	_ = json.Unmarshal(raw, &wrapper)
	return normalizeLineNumbers(wrapper.DeliveryOrder.Lines)
}

func goodsReceiptPostedQuantity(raw []byte) float64 {
	var receipt adapter.GoodsReceipt
	if err := json.Unmarshal(raw, &receipt); err == nil && len(receipt.Lines) > 0 {
		return sumDocumentLines(receipt.Lines)
	}
	var wrapper struct {
		Request adapter.GoodsReceipt `json:"request"`
	}
	_ = json.Unmarshal(raw, &wrapper)
	return sumDocumentLines(wrapper.Request.Lines)
}

func podPostedQuantity(raw []byte) float64 {
	var pod adapter.ProofOfDelivery
	if err := json.Unmarshal(raw, &pod); err == nil && len(pod.DeliveredLines) > 0 {
		return sumDocumentLines(pod.DeliveredLines)
	}
	var wrapper struct {
		Request adapter.ProofOfDelivery `json:"request"`
	}
	_ = json.Unmarshal(raw, &wrapper)
	return sumDocumentLines(wrapper.Request.DeliveredLines)
}

func normalizeLineNumbers(lines []adapter.DocumentLine) []adapter.DocumentLine {
	for i := range lines {
		if lines[i].LineNo == 0 {
			lines[i].LineNo = i + 1
		}
		if lines[i].ExternalLineNo == 0 {
			lines[i].ExternalLineNo = lines[i].LineNo
		}
	}
	return lines
}

func sumDocumentLines(lines []adapter.DocumentLine) float64 {
	total := 0.0
	for _, line := range lines {
		total += line.Quantity
	}
	return total
}

func (r *repository) inboundLineQuantities(ctx context.Context, tenantID, inboundID uuid.UUID) map[int]float64 {
	type row struct {
		LineNo         int
		ExternalLineNo int
		Qty            float64
	}
	var rows []row
	_ = r.q(ctx).Raw(`
SELECT line_no,
       COALESCE(NULLIF(extension_data->>'external_line_no', '')::int, line_no) AS external_line_no,
       expected_qty::float8 AS qty
FROM wms.wms_inbound_details
WHERE tenant_id = ? AND inbound_header_id = ?
`, tenantID, inboundID).Scan(&rows).Error
	out := map[int]float64{}
	for _, row := range rows {
		key := row.ExternalLineNo
		if key == 0 {
			key = row.LineNo
		}
		out[key] += row.Qty
	}
	return out
}

func (r *repository) inboundLineSnapshots(ctx context.Context, tenantID, inboundID uuid.UUID) map[int]localLineSnapshot {
	type row struct {
		LineNo         int
		ExternalLineNo int
		Qty            float64
		ItemCode       string
		WarehouseCode  string
		UOM            string
	}
	var rows []row
	_ = r.q(ctx).Raw(`
SELECT d.line_no,
       COALESCE(NULLIF(d.extension_data->>'external_line_no', '')::int, d.line_no) AS external_line_no,
       d.expected_qty::float8 AS qty,
       COALESCE(d.extension_data->>'item_code', p.sku_code, '') AS item_code,
       COALESCE(d.extension_data->>'warehouse_code', w.warehouse_code, '') AS warehouse_code,
       COALESCE(d.extension_data->>'uom', p.uom, '') AS uom
FROM wms.wms_inbound_details d
JOIN wms.wms_inbound_headers h ON h.id = d.inbound_header_id AND h.tenant_id = d.tenant_id
LEFT JOIN master.ms_products p ON p.id = d.product_id AND p.tenant_id = d.tenant_id
LEFT JOIN shared.shared_warehouses w ON w.id = h.warehouse_id AND w.tenant_id = h.tenant_id
WHERE d.tenant_id = ? AND d.inbound_header_id = ?
`, tenantID, inboundID).Scan(&rows).Error
	out := map[int]localLineSnapshot{}
	for _, row := range rows {
		key := row.ExternalLineNo
		if key == 0 {
			key = row.LineNo
		}
		out[key] = localLineSnapshot{LineNo: key, Quantity: row.Qty, ItemCode: row.ItemCode, WarehouseCode: row.WarehouseCode, UOM: row.UOM}
	}
	return out
}

func (r *repository) inboundExecutionState(ctx context.Context, tenantID, inboundID uuid.UUID) localExecutionState {
	var state localExecutionState
	_ = r.q(ctx).Raw(`
SELECT COALESCE(h.inbound_status::text, '') AS local_status,
       COALESCE(SUM(rd.received_qty - COALESCE(rd.damaged_qty, 0) - COALESCE(rd.rejected_qty, 0)), 0)::float8 AS received_qty
FROM wms.wms_inbound_headers h
LEFT JOIN wms.wms_receiving rcv ON rcv.tenant_id = h.tenant_id AND rcv.inbound_header_id = h.id
LEFT JOIN wms.wms_receiving_details rd ON rd.tenant_id = rcv.tenant_id AND rd.receiving_id = rcv.id
WHERE h.tenant_id = ? AND h.id = ?
GROUP BY h.inbound_status
`, tenantID, inboundID).Scan(&state).Error
	state.HasExecution = state.ReceivedQty > 0
	return state
}

func (r *repository) outboundLineQuantities(ctx context.Context, tenantID, outboundID uuid.UUID) map[int]float64 {
	type row struct {
		LineNo         int
		ExternalLineNo int
		Qty            float64
	}
	var rows []row
	_ = r.q(ctx).Raw(`
SELECT line_no,
       COALESCE(NULLIF(extension_data->>'external_line_no', '')::int, line_no) AS external_line_no,
       ordered_qty::float8 AS qty
FROM wms.wms_outbound_details
WHERE tenant_id = ? AND outbound_header_id = ?
`, tenantID, outboundID).Scan(&rows).Error
	out := map[int]float64{}
	for _, row := range rows {
		key := row.ExternalLineNo
		if key == 0 {
			key = row.LineNo
		}
		out[key] += row.Qty
	}
	return out
}

func (r *repository) outboundLineSnapshots(ctx context.Context, tenantID, outboundID uuid.UUID) map[int]localLineSnapshot {
	type row struct {
		LineNo         int
		ExternalLineNo int
		Qty            float64
		ItemCode       string
		WarehouseCode  string
		UOM            string
	}
	var rows []row
	_ = r.q(ctx).Raw(`
SELECT d.line_no,
       COALESCE(NULLIF(d.extension_data->>'external_line_no', '')::int, d.line_no) AS external_line_no,
       d.ordered_qty::float8 AS qty,
       COALESCE(d.extension_data->>'item_code', sod.product_snapshot->>'sku_code', p.sku_code, '') AS item_code,
       COALESCE(d.extension_data->>'warehouse_code', w.warehouse_code, '') AS warehouse_code,
       COALESCE(d.extension_data->>'uom', sod.product_snapshot->>'uom', p.uom, '') AS uom
FROM wms.wms_outbound_details d
JOIN wms.wms_outbound_headers h ON h.id = d.outbound_header_id AND h.tenant_id = d.tenant_id
LEFT JOIN oms.sales_order_details sod ON sod.id = d.sales_order_detail_id AND sod.tenant_id = d.tenant_id
LEFT JOIN master.ms_products p ON p.id = d.product_id AND p.tenant_id = d.tenant_id
LEFT JOIN shared.shared_warehouses w ON w.id = h.warehouse_id AND w.tenant_id = h.tenant_id
WHERE d.tenant_id = ? AND d.outbound_header_id = ?
`, tenantID, outboundID).Scan(&rows).Error
	out := map[int]localLineSnapshot{}
	for _, row := range rows {
		key := row.ExternalLineNo
		if key == 0 {
			key = row.LineNo
		}
		out[key] = localLineSnapshot{LineNo: key, Quantity: row.Qty, ItemCode: row.ItemCode, WarehouseCode: row.WarehouseCode, UOM: row.UOM}
	}
	return out
}

func (r *repository) outboundExecutionState(ctx context.Context, tenantID, outboundID uuid.UUID) localExecutionState {
	var state localExecutionState
	_ = r.q(ctx).Raw(`
SELECT COALESCE(h.outbound_status::text, '') AS local_status,
       COALESCE(SUM(d.allocated_qty), 0)::float8 AS allocated_qty,
       COALESCE(SUM(d.picked_qty), 0)::float8 AS picked_qty,
       COALESCE(SUM(sd.shipped_qty), 0)::float8 AS shipped_qty
FROM wms.wms_outbound_headers h
LEFT JOIN wms.wms_outbound_details d ON d.tenant_id = h.tenant_id AND d.outbound_header_id = h.id
LEFT JOIN wms.wms_shipment_details sd ON sd.tenant_id = h.tenant_id AND sd.outbound_detail_id = d.id
WHERE h.tenant_id = ? AND h.id = ?
GROUP BY h.outbound_status
`, tenantID, outboundID).Scan(&state).Error
	state.HasExecution = state.AllocatedQty > 0 || state.PickedQty > 0 || state.ShippedQty > 0
	return state
}

func (r *repository) receivedQuantity(ctx context.Context, tenantID, receivingID uuid.UUID) float64 {
	var qty float64
	_ = r.q(ctx).Raw(`
SELECT COALESCE(SUM(received_qty - COALESCE(damaged_qty, 0) - COALESCE(rejected_qty, 0)), 0)::float8
FROM wms.wms_receiving_details
WHERE tenant_id = ? AND receiving_id = ?
`, tenantID, receivingID).Scan(&qty).Error
	return qty
}

func (r *repository) shippedQuantity(ctx context.Context, tenantID, shipmentID uuid.UUID) float64 {
	var qty float64
	_ = r.q(ctx).Raw(`
SELECT COALESCE(SUM(shipped_qty), 0)::float8
FROM wms.wms_shipment_details
WHERE tenant_id = ? AND shipment_id = ?
`, tenantID, shipmentID).Scan(&qty).Error
	return qty
}

func quantitiesEqual(a, b float64) bool {
	delta := a - b
	if delta < 0 {
		delta = -delta
	}
	return delta < 0.0001
}

func floatPtr(v float64) *float64 {
	return &v
}

func normalizedExternalLine(line adapter.DocumentLine) int {
	if line.ExternalLineNo != 0 {
		return line.ExternalLineNo
	}
	if line.LineNo != 0 {
		return line.LineNo
	}
	return line.BaseLine
}

func externalStatusFromPayload(raw []byte) string {
	var envelope map[string]any
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return ""
	}
	for _, key := range []string{"external_status", "status", "doc_status", "DocumentStatus", "Cancelled", "cancelled"} {
		if value, ok := envelope[key]; ok {
			switch v := value.(type) {
			case string:
				return strings.ToUpper(strings.TrimSpace(v))
			case bool:
				if v {
					return "CANCELLED"
				}
			}
		}
	}
	for _, wrapperKey := range []string{"purchase_order", "delivery_order"} {
		if nested, ok := envelope[wrapperKey].(map[string]any); ok {
			if rawNested, err := json.Marshal(nested); err == nil {
				if status := externalStatusFromPayload(rawNested); status != "" {
					return status
				}
			}
		}
	}
	return ""
}

func isCancelledExternalStatus(status string) bool {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "CANCELLED", "CANCELED", "VOID", "CLOSED_CANCELLED", "Y":
		return true
	default:
		return false
	}
}

func statusCompatibleWithLocal(externalStatus, localStatus string) bool {
	externalStatus = strings.ToUpper(strings.TrimSpace(externalStatus))
	localStatus = strings.ToUpper(strings.TrimSpace(localStatus))
	if externalStatus == "" || localStatus == "" {
		return true
	}
	if isCancelledExternalStatus(externalStatus) {
		return strings.Contains(localStatus, "CANCEL")
	}
	if strings.Contains(externalStatus, "CLOSE") || externalStatus == "COMPLETED" {
		return strings.Contains(localStatus, "COMPLETE") || strings.Contains(localStatus, "CLOSE") || strings.Contains(localStatus, "SHIP") || strings.Contains(localStatus, "RECEIV")
	}
	return true
}

func sameTrimmed(a, b string) bool {
	a = strings.ToUpper(strings.TrimSpace(a))
	b = strings.ToUpper(strings.TrimSpace(b))
	if a == "" || b == "" {
		return true
	}
	return a == b
}

func mergeConflictSnapshot(primary map[string]any, extras map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range primary {
		out[k] = v
	}
	for k, v := range extras {
		out[k] = v
	}
	return out
}

func defaultSyncSetting(tenantID uuid.UUID, erpType domain.ERPType, objectType string, warehouseID *uuid.UUID) domain.SyncSetting {
	return domain.SyncSetting{
		ID:                      uuid.New(),
		TenantID:                tenantID,
		WarehouseID:             warehouseID,
		AdapterType:             erpType,
		ObjectType:              objectType,
		SyncBatchSize:           100,
		SyncOverlapMinutes:      10,
		SyncTimeoutSeconds:      60,
		SyncMaxPages:            10,
		SyncObjectEnabled:       true,
		CancellationSyncPolicy:  "MARK_CANCELLED",
		ManualFullResyncAllowed: true,
	}
}

func (r *repository) ImportPurchaseOrder(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, po adapter.PurchaseOrder) (*domain.ImportedDocument, bool, error) {
	payload := mustRepoJSON(po, map[string]any{})
	docNo := firstString(po.DocNo, po.DocEntry)
	if docNo == "" {
		return nil, false, apperr.ErrValidation("ERP purchase order is missing DocNum")
	}
	doc := &domain.ImportedDocument{
		TenantID:           tenantID,
		AdapterType:        erpType,
		ExternalObjectType: "purchase_order",
		ExternalDocEntry:   po.DocEntry,
		ExternalDocNo:      docNo,
		ExternalDocNum:     docNo,
		SourceDocumentNo:   docNo,
		Direction:          "inbound",
		CorrelationID:      firstString(po.CorrelationID, po.IdempotencyKey),
		Status:             "ERPPurchaseOrderPulled",
		LocalObjectType:    "inbound_planning",
		AvolexEntityType:   "inbound_planning",
		Payload:            payload,
	}
	prepareImportedDocument(doc)

	imported := false
	err := r.q(ctx).Transaction(func(tx *gorm.DB) error {
		existing, err := r.findImportedDocumentByExternal(ctx, tx, tenantID, erpType, "purchase_order", doc.ExternalDocNo, "inbound")
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if existing != nil && existing.LocalObjectID != nil && existing.Status != "FAILED_MAPPING" {
			doc.ID = existing.ID
			doc.LocalObjectID = existing.LocalObjectID
			doc.WarehouseID = existing.WarehouseID
			doc.TargetDocumentNo = firstString(existing.TargetDocumentNo, existing.ExternalDocNo)
			doc.Status = "ERPPurchaseOrderImported"
			return tx.WithContext(ctx).Model(&domain.ImportedDocument{}).
				Where("tenant_id = ? AND id = ?", tenantID, existing.ID).
				Updates(map[string]any{"payload": payload, "status": doc.Status, "source_document_no": doc.SourceDocumentNo, "correlation_id": doc.CorrelationID, "updated_at": gorm.Expr("NOW()")}).Error
		}

		resolved, mapErr := r.resolvePurchaseOrderMapping(ctx, tx, tenantID, po)
		if mapErr != nil {
			failedField := mappingField(mapErr)
			doc.Status = "FAILED_MAPPING"
			doc.FailedField = failedField
			doc.ErrorCode = classifyERPError(mapErr)
			doc.Payload = mustRepoJSON(map[string]any{
				"purchase_order": po,
				"failed_field":   failedField,
				"error_code":     doc.ErrorCode,
				"error":          mapErr.Error(),
			}, map[string]any{})
			if existing != nil {
				doc.ID = existing.ID
				return tx.WithContext(ctx).Model(&domain.ImportedDocument{}).
					Where("tenant_id = ? AND id = ?", tenantID, existing.ID).
					Updates(map[string]any{"status": doc.Status, "payload": doc.Payload, "failed_field": doc.FailedField, "error_code": doc.ErrorCode, "updated_at": gorm.Expr("NOW()")}).Error
			}
			return tx.WithContext(ctx).Create(doc).Error
		}

		poID := uuid.New()
		inboundID := uuid.New()
		poNo := externalDocumentNo("PO-ERP", doc.ExternalDocNo)
		inboundNo := externalDocumentNo("IBD-ERP", doc.ExternalDocNo)
		ext := mustRepoJSON(map[string]any{
			"source":             "ERP",
			"adapter_type":       erpType,
			"external_doc_entry": po.DocEntry,
			"external_doc_no":    po.DocNo,
			"raw":                po.Raw,
		}, map[string]any{})
		expectedDate := po.ExpectedDate
		var expectedAt *time.Time
		if !expectedDate.IsZero() {
			expectedAt = &expectedDate
		}

		order := &omsdomain.PurchaseOrder{
			ID:                  poID,
			TenantID:            tenantID,
			WarehouseID:         &resolved.warehouseID,
			PONo:                poNo,
			SupplierID:          resolved.supplierID,
			SupplierCode:        po.SupplierCode,
			POStatus:            omsdomain.POStatusApproved,
			OrderDate:           time.Now().UTC(),
			ExpectedArrivalDate: expectedAt,
			SourceDocumentType:  "ERP_PURCHASE_ORDER",
			SourceDocumentNo:    doc.ExternalDocNo,
			ApprovalStatus:      omsdomain.ApprovalStatusApproved,
			ExtensionData:       ext,
		}
		inbound := &wmsdomain.InboundHeader{
			ID:              inboundID,
			TenantID:        tenantID,
			WarehouseID:     resolved.warehouseID,
			InboundNo:       inboundNo,
			InboundType:     wmsdomain.InboundTypePurchaseOrder,
			InboundStatus:   wmsdomain.InboundStatusOpen,
			SupplierID:      &resolved.supplierID,
			PurchaseOrderID: &poID,
			ArrivalDate:     expectedAt,
			ExtensionData:   ext,
		}
		for _, line := range resolved.lines {
			lineExt := mustRepoJSON(map[string]any{
				"external_line_no": line.externalLineNo,
				"base_line":        line.baseLine,
				"item_code":        line.itemCode,
				"uom":              line.uom,
			}, map[string]any{})
			order.Details = append(order.Details, omsdomain.PurchaseOrderDetail{
				ID:              uuid.New(),
				TenantID:        tenantID,
				PurchaseOrderID: poID,
				LineNo:          line.lineNo,
				ProductID:       line.productID,
				OrderedQty:      line.quantity,
				LineStatus:      omsdomain.LineStatusOpen,
				ExtensionData:   lineExt,
			})
			inbound.Details = append(inbound.Details, wmsdomain.InboundDetail{
				ID:              uuid.New(),
				TenantID:        tenantID,
				InboundHeaderID: inboundID,
				LineNo:          line.lineNo,
				ProductID:       line.productID,
				ExpectedQty:     line.quantity,
				ExtensionData:   lineExt,
			})
		}
		if err := tx.WithContext(ctx).Create(order).Error; err != nil {
			return err
		}
		if err := tx.WithContext(ctx).Create(inbound).Error; err != nil {
			return err
		}

		doc.Status = "ERPPurchaseOrderImported"
		doc.WarehouseID = &resolved.warehouseID
		doc.LocalObjectID = &inboundID
		doc.AvolexEntityID = &inboundID
		doc.TargetDocumentNo = inboundNo
		prepareImportedDocument(doc)
		if existing != nil {
			doc.ID = existing.ID
			if err := tx.WithContext(ctx).Model(&domain.ImportedDocument{}).
				Where("tenant_id = ? AND id = ?", tenantID, existing.ID).
				Updates(map[string]any{
					"status": doc.Status, "warehouse_id": resolved.warehouseID,
					"source_document_no": doc.SourceDocumentNo, "target_document_no": doc.TargetDocumentNo,
					"correlation_id": doc.CorrelationID, "local_object_type": doc.LocalObjectType,
					"local_object_id": inboundID, "avolex_entity_type": doc.AvolexEntityType,
					"avolex_entity_id": inboundID, "idempotency_key": doc.IdempotencyKey,
					"failed_field": "", "error_code": "", "payload": payload, "updated_at": gorm.Expr("NOW()"),
				}).Error; err != nil {
				return err
			}
		} else if err := tx.WithContext(ctx).Create(doc).Error; err != nil {
			return err
		}
		imported = true

		return tx.WithContext(ctx).Create(&integrationdomain.IntegrationOutbox{
			ID:            uuid.New(),
			TenantID:      tenantID,
			AggregateType: "InboundHeader",
			AggregateID:   inboundID,
			EventType:     "AvolexInboundCreatedFromERPPO",
			EventPayload: mustRepoJSON(map[string]any{
				"tenant_id":         tenantID,
				"inbound_header_id": inboundID,
				"inbound_no":        inboundNo,
				"purchase_order_id": poID,
				"erp_doc_no":        po.DocNo,
				"erp_doc_entry":     po.DocEntry,
				"target_doc_no":     inboundNo,
				"correlation_id":    doc.CorrelationID,
				"idempotency_key":   doc.IdempotencyKey,
			}, map[string]any{}),
		}).Error
	})
	if err != nil {
		return nil, false, err
	}
	if doc.ID == uuid.Nil {
		current, err := r.findImportedDocumentByExternal(ctx, r.q(ctx), tenantID, erpType, "purchase_order", doc.ExternalDocNo, "inbound")
		if err != nil {
			return nil, false, err
		}
		doc = current
	}
	return doc, imported, nil
}

func (r *repository) ImportDeliveryOrder(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, delivery adapter.DeliveryOrder) (*domain.ImportedDocument, bool, error) {
	payload := mustRepoJSON(delivery, map[string]any{})
	doc := &domain.ImportedDocument{
		TenantID:           tenantID,
		AdapterType:        erpType,
		ExternalObjectType: "delivery_order",
		ExternalDocEntry:   delivery.DocEntry,
		ExternalDocNo:      delivery.DocNo,
		ExternalDocNum:     delivery.DocNo,
		SourceDocumentNo:   delivery.DocNo,
		Direction:          "inbound",
		CorrelationID:      firstString(delivery.CorrelationID, delivery.IdempotencyKey),
		Status:             "ERPDeliveryOrderPulled",
		LocalObjectType:    "outbound_request",
		AvolexEntityType:   "outbound_request",
		Payload:            payload,
	}
	if strings.TrimSpace(delivery.DocNo) == "" {
		doc.ExternalDocNo = delivery.DocEntry
		doc.ExternalDocNum = delivery.DocEntry
		doc.SourceDocumentNo = delivery.DocEntry
	}
	if doc.ExternalDocNo == "" {
		return nil, false, apperr.ErrValidation("ERP delivery order is missing DocNum")
	}
	prepareImportedDocument(doc)

	var imported bool
	err := r.q(ctx).Transaction(func(tx *gorm.DB) error {
		existing, err := r.findImportedDocumentByExternal(ctx, tx, tenantID, erpType, "delivery_order", doc.ExternalDocNo, "inbound")
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if existing != nil && existing.LocalObjectID != nil && existing.Status != "FAILED_MAPPING" {
			doc.ID = existing.ID
			doc.LocalObjectID = existing.LocalObjectID
			doc.WarehouseID = existing.WarehouseID
			doc.TargetDocumentNo = firstString(existing.TargetDocumentNo, existing.ExternalDocNo)
			doc.Status = "ERPDeliveryOrderImported"
			return tx.WithContext(ctx).Model(&domain.ImportedDocument{}).
				Where("tenant_id = ? AND id = ?", tenantID, existing.ID).
				Updates(map[string]any{"payload": payload, "status": doc.Status, "source_document_no": doc.SourceDocumentNo, "correlation_id": doc.CorrelationID, "updated_at": gorm.Expr("NOW()")}).Error
		}

		resolved, mapErr := r.resolveDeliveryOrderMapping(ctx, tx, tenantID, delivery)
		if mapErr != nil {
			failedField := mappingField(mapErr)
			doc.Status = "FAILED_MAPPING"
			doc.FailedField = failedField
			doc.ErrorCode = classifyERPError(mapErr)
			doc.Payload = mustRepoJSON(map[string]any{
				"delivery_order": delivery,
				"failed_field":   failedField,
				"error_code":     doc.ErrorCode,
				"error":          mapErr.Error(),
			}, map[string]any{})
			if existing != nil {
				doc.ID = existing.ID
				return tx.WithContext(ctx).Model(&domain.ImportedDocument{}).
					Where("tenant_id = ? AND id = ?", tenantID, existing.ID).
					Updates(map[string]any{"status": doc.Status, "payload": doc.Payload, "failed_field": doc.FailedField, "error_code": doc.ErrorCode, "updated_at": gorm.Expr("NOW()")}).Error
			}
			return tx.WithContext(ctx).Create(doc).Error
		}

		salesOrderID := uuid.New()
		outboundID := uuid.New()
		orderNo := externalDocumentNo("SO-ERP", doc.ExternalDocNo)
		outboundNo := externalDocumentNo("OBD-ERP", doc.ExternalDocNo)
		ext := mustRepoJSON(map[string]any{
			"source":             "ERP",
			"adapter_type":       erpType,
			"external_doc_entry": delivery.DocEntry,
			"external_doc_no":    delivery.DocNo,
			"raw":                delivery.Raw,
		}, map[string]any{})

		orderType := omsdomain.OrderTypeSales
		var requestedShipDate *time.Time
		if !delivery.DeliveryDate.IsZero() {
			requestedShipDate = &delivery.DeliveryDate
		}
		order := &omsdomain.SalesOrder{
			ID:                 salesOrderID,
			TenantID:           tenantID,
			WarehouseID:        &resolved.warehouseID,
			OrderNo:            orderNo,
			CustomerID:         resolved.customerID,
			CustomerCode:       delivery.CustomerCode,
			OrderStatus:        omsdomain.OrderStatusApproved,
			OrderDate:          time.Now().UTC(),
			RequestedShipDate:  requestedShipDate,
			PriorityLevel:      omsdomain.PriorityNormal,
			ApprovalStatus:     omsdomain.ApprovalStatusApproved,
			OrderType:          &orderType,
			SourceDocumentType: "ERP_DELIVERY_ORDER",
			SourceDocumentNo:   doc.ExternalDocNo,
			ExtensionData:      ext,
		}
		for _, line := range resolved.lines {
			snapshot := mustRepoJSON(map[string]any{"sku_code": line.itemCode, "uom": line.uom}, map[string]any{})
			order.Details = append(order.Details, omsdomain.SalesOrderDetail{
				ID:              line.salesOrderDetailID,
				TenantID:        tenantID,
				SalesOrderID:    salesOrderID,
				LineNo:          line.lineNo,
				ProductID:       line.productID,
				OrderedQty:      line.quantity,
				LineStatus:      omsdomain.LineStatusOpen,
				ProductSnapshot: snapshot,
				ExtensionData:   mustRepoJSON(map[string]any{"external_line_no": line.externalLineNo, "base_line": line.baseLine}, map[string]any{}),
			})
		}
		if err := tx.WithContext(ctx).Create(order).Error; err != nil {
			return err
		}

		refNo := doc.ExternalDocNo
		header := &wmsdomain.OutboundHeader{
			ID:             outboundID,
			TenantID:       tenantID,
			WarehouseID:    resolved.warehouseID,
			OutboundNo:     outboundNo,
			OutboundType:   wmsdomain.OutboundTypeSalesOrder,
			OutboundStatus: wmsdomain.OutboundStatusConfirmed,
			Priority:       3,
			CustomerID:     &resolved.customerID,
			SalesOrderID:   &salesOrderID,
			ApprovalStatus: wmsdomain.OutboundApprovalApproved,
			ReferenceNo:    &refNo,
			ShipmentDate:   order.RequestedShipDate,
			ExtensionData:  ext,
		}
		for _, line := range resolved.lines {
			sodID := line.salesOrderDetailID
			header.Details = append(header.Details, wmsdomain.OutboundDetail{
				ID:                 uuid.New(),
				TenantID:           tenantID,
				OutboundHeaderID:   outboundID,
				LineNo:             line.lineNo,
				ProductID:          line.productID,
				SalesOrderDetailID: &sodID,
				OrderedQty:         line.quantity,
				LineStatus:         wmsdomain.OutboundLineOpen,
				ExtensionData:      mustRepoJSON(map[string]any{"external_line_no": line.externalLineNo, "base_line": line.baseLine}, map[string]any{}),
			})
		}
		if err := tx.WithContext(ctx).Create(header).Error; err != nil {
			return err
		}

		doc.Status = "AvolexOutboundCreatedFromERPDO"
		doc.WarehouseID = &resolved.warehouseID
		doc.LocalObjectID = &outboundID
		doc.AvolexEntityID = &outboundID
		doc.TargetDocumentNo = outboundNo
		prepareImportedDocument(doc)
		imported = existing == nil || existing.LocalObjectID == nil
		if existing != nil {
			doc.ID = existing.ID
			if err := tx.WithContext(ctx).Model(&domain.ImportedDocument{}).
				Where("tenant_id = ? AND id = ?", tenantID, existing.ID).
				Updates(map[string]any{
					"status": doc.Status, "warehouse_id": resolved.warehouseID,
					"source_document_no": doc.SourceDocumentNo, "target_document_no": doc.TargetDocumentNo,
					"correlation_id": doc.CorrelationID, "local_object_type": doc.LocalObjectType,
					"local_object_id": outboundID, "avolex_entity_type": doc.AvolexEntityType,
					"avolex_entity_id": outboundID, "idempotency_key": doc.IdempotencyKey,
					"failed_field": "", "error_code": "", "payload": payload, "updated_at": gorm.Expr("NOW()"),
				}).Error; err != nil {
				return err
			}
		} else if err := tx.WithContext(ctx).Create(doc).Error; err != nil {
			return err
		}

		return tx.WithContext(ctx).Create(&integrationdomain.IntegrationOutbox{
			ID:            uuid.New(),
			TenantID:      tenantID,
			AggregateType: "OutboundHeader",
			AggregateID:   outboundID,
			EventType:     "AvolexOutboundCreatedFromERPDO",
			EventPayload: mustRepoJSON(map[string]any{
				"tenant_id":          tenantID,
				"outbound_header_id": outboundID,
				"outbound_no":        outboundNo,
				"sales_order_id":     salesOrderID,
				"erp_doc_no":         delivery.DocNo,
				"erp_doc_entry":      delivery.DocEntry,
				"target_doc_no":      outboundNo,
				"correlation_id":     doc.CorrelationID,
				"idempotency_key":    doc.IdempotencyKey,
			}, map[string]any{}),
		}).Error
	})
	if err != nil {
		return nil, false, err
	}
	if doc.ID == uuid.Nil {
		current, err := r.findImportedDocumentByExternal(ctx, r.q(ctx), tenantID, erpType, "delivery_order", doc.ExternalDocNo, "inbound")
		if err != nil {
			return nil, false, err
		}
		doc = current
	}
	return doc, imported, nil
}

func (r *repository) BuildGoodsReceiptFromReceiving(ctx context.Context, tenantID, receivingID uuid.UUID) (*adapter.GoodsReceipt, uuid.UUID, error) {
	var receiving wmsdomain.Receiving
	if err := r.q(ctx).
		Preload("Details").
		Preload("InboundHeader").
		Preload("InboundHeader.Details").
		Where("tenant_id = ? AND id = ?", tenantID, receivingID).
		First(&receiving).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, uuid.Nil, apperr.ErrNotFound("receiving document")
		}
		return nil, uuid.Nil, err
	}
	if !receiving.IsCompleted() {
		return nil, uuid.Nil, apperr.ErrConflict("goods receipt can only be posted after receiving is completed")
	}
	if receiving.InboundHeader == nil {
		return nil, uuid.Nil, apperr.ErrConflict("receiving inbound reference is missing")
	}

	poNo, poDocEntry, poLineByProduct, err := r.purchaseOrderReference(ctx, tenantID, receiving.InboundHeader.PurchaseOrderID)
	if err != nil {
		return nil, uuid.Nil, err
	}
	warehouseCode, err := r.warehouseCode(ctx, tenantID, receiving.WarehouseID)
	if err != nil {
		return nil, uuid.Nil, err
	}
	productInfo, err := r.productInfo(ctx, tenantID, receiving.Details)
	if err != nil {
		return nil, uuid.Nil, err
	}

	linesByProduct := map[uuid.UUID]*adapter.DocumentLine{}
	for _, detail := range receiving.Details {
		acceptedQty := detail.ReceivedQty - detail.DamagedQty - detail.RejectedQty
		if acceptedQty <= 0 {
			continue
		}
		info := productInfo[detail.ProductID]
		line := linesByProduct[detail.ProductID]
		if line == nil {
			poLineNo := poLineByProduct[detail.ProductID]
			lineNo := poLineNo
			if lineNo == 0 {
				lineNo = len(linesByProduct) + 1
			}
			line = &adapter.DocumentLine{
				LineNo:         lineNo,
				ExternalLineNo: poLineNo,
				BaseLine:       poLineNo,
				ItemCode:       info.skuCode,
				WarehouseCode:  warehouseCode,
				UOM:            info.uom,
			}
			linesByProduct[detail.ProductID] = line
		}
		line.Quantity += acceptedQty
		if detail.BatchNo != "" {
			line.BatchNumbers = append(line.BatchNumbers, detail.BatchNo)
		}
		if detail.SerialNo != "" {
			line.SerialNumbers = append(line.SerialNumbers, detail.SerialNo)
		}
	}
	lines := make([]adapter.DocumentLine, 0, len(linesByProduct))
	for _, line := range linesByProduct {
		lines = append(lines, *line)
	}
	if len(lines) == 0 {
		return nil, uuid.Nil, apperr.ErrBadRequest("no accepted receiving quantity is available for ERP goods receipt")
	}
	postingDate := time.Now().UTC()
	if receiving.ReceivedAt != nil {
		postingDate = *receiving.ReceivedAt
	}
	return &adapter.GoodsReceipt{
		ExternalDocEntry: poDocEntry,
		ExternalDocNo:    poNo,
		ReceiptNo:        receiving.ReceivingNo,
		WarehouseID:      receiving.WarehouseID.String(),
		WarehouseCode:    warehouseCode,
		CorrelationID:    receiving.ID.String(),
		PostingDate:      postingDate,
		Lines:            lines,
		Reference:        receiving.ID.String(),
	}, receiving.WarehouseID, nil
}

func (r *repository) BuildProofOfDeliveryFromShipment(ctx context.Context, tenantID, shipmentID uuid.UUID) (*adapter.ProofOfDelivery, uuid.UUID, error) {
	var shipment wmsdomain.WmsShipment
	if err := r.q(ctx).
		Preload("Details").
		Where("tenant_id = ? AND id = ?", tenantID, shipmentID).
		First(&shipment).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, uuid.Nil, apperr.ErrNotFound("shipment")
		}
		return nil, uuid.Nil, err
	}
	if shipment.DeliveredAt == nil && shipment.DeliveryFailedAt == nil {
		return nil, uuid.Nil, apperr.ErrConflict("POD can only be posted after delivery confirmation or delivery failure")
	}

	var outbound wmsdomain.OutboundHeader
	if err := r.q(ctx).
		Preload("Details").
		Where("tenant_id = ? AND id = ?", tenantID, shipment.OutboundHeaderID).
		First(&outbound).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, uuid.Nil, apperr.ErrNotFound("outbound")
		}
		return nil, uuid.Nil, err
	}
	if outbound.WarehouseID != shipment.WarehouseID {
		return nil, uuid.Nil, apperr.ErrConflict("shipment warehouse does not match outbound warehouse")
	}

	externalDocNo, externalDocEntry := deliveryOrderReference(outbound.ExtensionData, outbound.ReferenceNo)
	if externalDocNo == "" && outbound.SalesOrderID != nil {
		soNo, soEntry, err := r.salesOrderDeliveryReference(ctx, tenantID, *outbound.SalesOrderID)
		if err != nil {
			return nil, uuid.Nil, err
		}
		externalDocNo = soNo
		externalDocEntry = soEntry
	}
	if externalDocNo == "" {
		return nil, uuid.Nil, apperr.ErrConflict("ERP delivery order reference is missing for shipment")
	}

	warehouseCode, err := r.warehouseCode(ctx, tenantID, shipment.WarehouseID)
	if err != nil {
		return nil, uuid.Nil, err
	}
	productInfo, err := r.productInfoForShipment(ctx, tenantID, outbound.Details)
	if err != nil {
		return nil, uuid.Nil, err
	}
	outboundDetailByID := map[uuid.UUID]wmsdomain.OutboundDetail{}
	for _, detail := range outbound.Details {
		outboundDetailByID[detail.ID] = detail
	}

	lines := make([]adapter.DocumentLine, 0, len(shipment.Details))
	for i, detail := range shipment.Details {
		if detail.ShippedQty <= 0 {
			continue
		}
		outboundDetail, ok := outboundDetailByID[detail.OutboundDetailID]
		if !ok {
			return nil, uuid.Nil, apperr.ErrConflict("shipment line does not map to outbound detail")
		}
		info := productInfo[outboundDetail.ProductID]
		lineNo, baseLine := outboundLineReference(outboundDetail.ExtensionData, outboundDetail.LineNo)
		if lineNo == 0 {
			lineNo = i + 1
		}
		line := adapter.DocumentLine{
			LineNo:         lineNo,
			ExternalLineNo: lineNo,
			BaseLine:       baseLine,
			ItemCode:       info.skuCode,
			WarehouseCode:  warehouseCode,
			Quantity:       detail.ShippedQty,
			UOM:            info.uom,
		}
		if outboundDetail.BatchNo != "" {
			line.BatchNumbers = []string{outboundDetail.BatchNo}
		}
		if outboundDetail.SerialNo != "" {
			line.SerialNumbers = []string{outboundDetail.SerialNo}
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		return nil, uuid.Nil, apperr.ErrBadRequest("no delivered shipment quantity is available for ERP POD")
	}

	deliveredAt := time.Now().UTC()
	status := "DELIVERED"
	var exceptions []string
	if shipment.DeliveredAt != nil {
		deliveredAt = *shipment.DeliveredAt
	}
	if shipment.DeliveryFailedAt != nil {
		deliveredAt = *shipment.DeliveryFailedAt
		status = "FAILED_DELIVERY"
		if shipment.DeliveryFailureReason != "" {
			exceptions = append(exceptions, shipment.DeliveryFailureReason)
		}
	}
	podNo := shipment.PODReference
	if podNo == "" {
		podNo = "POD-" + shipment.ShipmentNo
	}
	return &adapter.ProofOfDelivery{
		ExternalDocEntry:  externalDocEntry,
		ExternalDocNo:     externalDocNo,
		PODNo:             podNo,
		ShipmentNo:        shipment.ShipmentNo,
		WarehouseID:       shipment.WarehouseID.String(),
		WarehouseCode:     warehouseCode,
		CorrelationID:     shipment.ID.String(),
		DeliveredAt:       deliveredAt,
		RecipientName:     shipment.ReceiverName,
		Status:            status,
		DeliveryNotes:     shipment.DeliveryNotes,
		AttachmentRef:     shipment.PODReference,
		Exceptions:        exceptions,
		DeliveredLines:    lines,
		AvolexShipmentRef: shipment.ID.String(),
	}, shipment.WarehouseID, nil
}

type resolvedDeliveryOrder struct {
	customerID  uuid.UUID
	warehouseID uuid.UUID
	lines       []resolvedDeliveryOrderLine
}

type resolvedPurchaseOrder struct {
	supplierID  uuid.UUID
	warehouseID uuid.UUID
	lines       []resolvedPurchaseOrderLine
}

type resolvedPurchaseOrderLine struct {
	lineNo         int
	externalLineNo int
	baseLine       int
	productID      uuid.UUID
	itemCode       string
	uom            string
	quantity       float64
}

type resolvedDeliveryOrderLine struct {
	lineNo             int
	externalLineNo     int
	baseLine           int
	productID          uuid.UUID
	salesOrderDetailID uuid.UUID
	itemCode           string
	uom                string
	quantity           float64
}

func (r *repository) resolvePurchaseOrderMapping(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, po adapter.PurchaseOrder) (*resolvedPurchaseOrder, error) {
	if strings.TrimSpace(po.SupplierCode) == "" {
		return nil, apperr.ErrValidation("FAILED_MAPPING: supplier_code is required")
	}
	var supplier struct{ ID uuid.UUID }
	if err := tx.WithContext(ctx).Table("master.ms_suppliers").
		Select("id").
		Where("tenant_id = ? AND supplier_code = ? AND is_active = TRUE", tenantID, strings.TrimSpace(po.SupplierCode)).
		First(&supplier).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrValidation("FAILED_MAPPING: supplier_code " + po.SupplierCode + " is not mapped")
		}
		return nil, err
	}
	if len(po.Lines) == 0 {
		return nil, apperr.ErrValidation("FAILED_VALIDATION: purchase order has no lines")
	}

	warehouseCode := strings.TrimSpace(po.Lines[0].WarehouseCode)
	if warehouseCode == "" {
		return nil, apperr.ErrValidation("FAILED_MAPPING: warehouse_code is required")
	}
	var warehouse struct{ ID uuid.UUID }
	if err := tx.WithContext(ctx).Table("shared.shared_warehouses").
		Select("id").
		Where("tenant_id = ? AND warehouse_code = ? AND is_active = TRUE", tenantID, warehouseCode).
		First(&warehouse).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrValidation("FAILED_MAPPING: warehouse_code " + warehouseCode + " is not mapped")
		}
		return nil, err
	}

	resolved := &resolvedPurchaseOrder{supplierID: supplier.ID, warehouseID: warehouse.ID}
	for i, line := range po.Lines {
		if line.Quantity <= 0 {
			return nil, apperr.ErrValidation(fmt.Sprintf("FAILED_VALIDATION: line %d quantity must be greater than zero", line.LineNo))
		}
		if strings.TrimSpace(line.ItemCode) == "" {
			return nil, apperr.ErrValidation(fmt.Sprintf("FAILED_MAPPING: line %d item_code is required", line.LineNo))
		}
		if strings.TrimSpace(line.WarehouseCode) != "" && strings.TrimSpace(line.WarehouseCode) != warehouseCode {
			return nil, apperr.ErrValidation(fmt.Sprintf("FAILED_MAPPING: line %d uses a different warehouse_code", line.LineNo))
		}
		var product struct {
			ID      uuid.UUID
			SKUCode string
			UOM     string
		}
		if err := tx.WithContext(ctx).Table("master.ms_products").
			Select("id, sku_code, uom").
			Where("tenant_id = ? AND sku_code = ? AND is_active = TRUE", tenantID, strings.TrimSpace(line.ItemCode)).
			First(&product).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, apperr.ErrValidation(fmt.Sprintf("FAILED_MAPPING: line %d item_code %s is not mapped", line.LineNo, line.ItemCode))
			}
			return nil, err
		}
		lineNo := line.LineNo
		if lineNo == 0 {
			lineNo = i + 1
		}
		resolved.lines = append(resolved.lines, resolvedPurchaseOrderLine{
			lineNo:         lineNo,
			externalLineNo: line.LineNo,
			baseLine:       line.BaseLine,
			productID:      product.ID,
			itemCode:       product.SKUCode,
			uom:            firstString(line.UOM, product.UOM),
			quantity:       line.Quantity,
		})
	}
	return resolved, nil
}

func (r *repository) resolveDeliveryOrderMapping(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, delivery adapter.DeliveryOrder) (*resolvedDeliveryOrder, error) {
	if strings.TrimSpace(delivery.CustomerCode) == "" {
		return nil, apperr.ErrValidation("FAILED_MAPPING: customer_code is required")
	}
	var customer struct{ ID uuid.UUID }
	if err := tx.WithContext(ctx).Table("master.ms_customers").
		Select("id").
		Where("tenant_id = ? AND customer_code = ? AND is_active = TRUE", tenantID, strings.TrimSpace(delivery.CustomerCode)).
		First(&customer).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrValidation("FAILED_MAPPING: customer_code " + delivery.CustomerCode + " is not mapped")
		}
		return nil, err
	}
	if len(delivery.Lines) == 0 {
		return nil, apperr.ErrValidation("FAILED_VALIDATION: delivery order has no lines")
	}

	warehouseCode := strings.TrimSpace(delivery.Lines[0].WarehouseCode)
	if warehouseCode == "" {
		return nil, apperr.ErrValidation("FAILED_MAPPING: warehouse_code is required")
	}
	var warehouse struct{ ID uuid.UUID }
	if err := tx.WithContext(ctx).Table("shared.shared_warehouses").
		Select("id").
		Where("tenant_id = ? AND warehouse_code = ? AND is_active = TRUE", tenantID, warehouseCode).
		First(&warehouse).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrValidation("FAILED_MAPPING: warehouse_code " + warehouseCode + " is not mapped")
		}
		return nil, err
	}

	resolved := &resolvedDeliveryOrder{customerID: customer.ID, warehouseID: warehouse.ID}
	for i, line := range delivery.Lines {
		if line.Quantity <= 0 {
			return nil, apperr.ErrValidation(fmt.Sprintf("FAILED_VALIDATION: line %d quantity must be greater than zero", line.LineNo))
		}
		if strings.TrimSpace(line.ItemCode) == "" {
			return nil, apperr.ErrValidation(fmt.Sprintf("FAILED_MAPPING: line %d item_code is required", line.LineNo))
		}
		if strings.TrimSpace(line.WarehouseCode) != "" && strings.TrimSpace(line.WarehouseCode) != warehouseCode {
			return nil, apperr.ErrValidation(fmt.Sprintf("FAILED_MAPPING: line %d uses a different warehouse_code", line.LineNo))
		}
		var product struct {
			ID      uuid.UUID
			SKUCode string
			UOM     string
		}
		if err := tx.WithContext(ctx).Table("master.ms_products").
			Select("id, sku_code, uom").
			Where("tenant_id = ? AND sku_code = ? AND is_active = TRUE", tenantID, strings.TrimSpace(line.ItemCode)).
			First(&product).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, apperr.ErrValidation(fmt.Sprintf("FAILED_MAPPING: line %d item_code %s is not mapped", line.LineNo, line.ItemCode))
			}
			return nil, err
		}
		lineNo := line.LineNo
		if lineNo == 0 {
			lineNo = i + 1
		}
		resolved.lines = append(resolved.lines, resolvedDeliveryOrderLine{
			lineNo:             lineNo,
			externalLineNo:     line.LineNo,
			baseLine:           line.BaseLine,
			productID:          product.ID,
			salesOrderDetailID: uuid.New(),
			itemCode:           product.SKUCode,
			uom:                firstString(line.UOM, product.UOM),
			quantity:           line.Quantity,
		})
	}
	return resolved, nil
}

func (r *repository) findImportedDocumentByExternal(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, erpType domain.ERPType, objectType, docNo, direction string) (*domain.ImportedDocument, error) {
	var row domain.ImportedDocument
	err := tx.WithContext(ctx).
		Where("tenant_id = ? AND adapter_type = ? AND external_object_type = ? AND direction = ? AND (external_doc_no = ? OR external_doc_num = ?)", tenantID, erpType, objectType, direction, docNo, docNo).
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func prepareImportedDocument(doc *domain.ImportedDocument) {
	if doc == nil {
		return
	}
	if strings.TrimSpace(doc.ExternalDocNo) == "" {
		doc.ExternalDocNo = strings.TrimSpace(firstString(doc.ExternalDocNum, doc.ExternalDocEntry))
	}
	if strings.TrimSpace(doc.ExternalDocNum) == "" {
		doc.ExternalDocNum = doc.ExternalDocNo
	}
	if strings.TrimSpace(doc.SourceDocumentNo) == "" {
		doc.SourceDocumentNo = firstString(doc.ExternalDocNum, doc.ExternalDocNo, doc.ExternalDocEntry)
	}
	if strings.TrimSpace(doc.TargetDocumentNo) == "" {
		targetID := ""
		if doc.LocalObjectID != nil {
			targetID = doc.LocalObjectID.String()
		} else if doc.AvolexEntityID != nil {
			targetID = doc.AvolexEntityID.String()
		}
		doc.TargetDocumentNo = targetID
	}
	if strings.TrimSpace(doc.AvolexEntityType) == "" {
		doc.AvolexEntityType = doc.LocalObjectType
	}
	if doc.AvolexEntityID == nil && doc.LocalObjectID != nil {
		doc.AvolexEntityID = doc.LocalObjectID
	}
	if strings.TrimSpace(doc.IdempotencyKey) != "" {
		return
	}
	line := "HEADER"
	if doc.ExternalLineNum != nil {
		line = fmt.Sprint(*doc.ExternalLineNum)
	}
	localID := "-"
	if doc.LocalObjectID != nil {
		localID = doc.LocalObjectID.String()
	} else if doc.AvolexEntityID != nil {
		localID = doc.AvolexEntityID.String()
	}
	doc.IdempotencyKey = strings.Join([]string{
		doc.TenantID.String(),
		string(doc.AdapterType),
		doc.ExternalObjectType,
		firstString(doc.ExternalDocEntry, "-"),
		firstString(doc.ExternalDocNum, doc.ExternalDocNo, "-"),
		line,
		firstString(doc.LocalObjectType, doc.AvolexEntityType, "-"),
		localID,
		doc.Direction,
	}, "|")
	if strings.TrimSpace(doc.CorrelationID) == "" {
		doc.CorrelationID = doc.IdempotencyKey
	}
}

func jobIdempotencyKey(job *domain.Job) string {
	refID := "-"
	if job.ReferenceID != nil {
		refID = job.ReferenceID.String()
	}
	return strings.Join([]string{
		job.TenantID.String(),
		string(job.ERPType),
		firstString(job.ObjectType, "-"),
		firstString(job.Operation, "-"),
		firstString(job.ReferenceType, "-"),
		refID,
	}, "|")
}

func dlqReason(status domain.JobStatus, errMsg string) string {
	if status != domain.JobStatusDLQ {
		return ""
	}
	return errMsg
}

func classifyERPError(err error) string {
	msg := strings.ToUpper(err.Error())
	for _, code := range []string{"FAILED_MAPPING", "FAILED_VALIDATION", "AUTH_FAILED", "CONNECTION_FAILED", "DUPLICATE_DOCUMENT", "ERP_REJECTED", "TIMEOUT", "PARTIAL_SUCCESS"} {
		if strings.Contains(msg, code) {
			return code
		}
	}
	if strings.Contains(msg, "MAPPING") || strings.Contains(msg, "NOT MAPPED") {
		return "FAILED_MAPPING"
	}
	if strings.Contains(msg, "VALIDATION") || strings.Contains(msg, "REQUIRED") {
		return "FAILED_VALIDATION"
	}
	if strings.Contains(msg, "AUTH") {
		return "AUTH_FAILED"
	}
	if strings.Contains(msg, "TIMEOUT") {
		return "TIMEOUT"
	}
	if strings.Contains(msg, "DUPLICATE") {
		return "DUPLICATE_DOCUMENT"
	}
	return "ERP_REJECTED"
}

func (r *repository) raiseERPAlert(ctx context.Context, tx *gorm.DB, log *domain.ErrorLog) error {
	alertType, severity, ok := erpAlertForError(log.ErrorType)
	if !ok {
		return nil
	}
	payload := defaultJSON(log.ErrorPayload)
	dedupeKey := fmt.Sprintf("%s:%s:%s", alertType, log.ERPType, log.ErrorMessage)
	entityID := log.ID.String()
	if log.JobID != nil {
		entityID = log.JobID.String()
	}
	return tx.WithContext(ctx).Exec(`
INSERT INTO projection.alerts (
	id, tenant_id, warehouse_id, alert_type, severity,
	entity_type, entity_id, dedupe_key, title, description, metadata,
	status, created_at, updated_at, last_triggered_at, occurrence_count
) VALUES (
	gen_random_uuid(), ?, NULL, ?, ?,
	'ERPIntegration', ?, ?, ?, ?, ?::jsonb,
	'OPEN', NOW(), NOW(), NOW(), 1
)
ON CONFLICT (tenant_id, COALESCE(warehouse_id, '00000000-0000-0000-0000-000000000000'::uuid), dedupe_key)
WHERE status IN ('OPEN', 'ACKNOWLEDGED')
DO UPDATE SET
	severity = EXCLUDED.severity,
	title = EXCLUDED.title,
	description = EXCLUDED.description,
	metadata = EXCLUDED.metadata,
	updated_at = NOW(),
	last_triggered_at = NOW(),
	occurrence_count = projection.alerts.occurrence_count + 1
`,
		log.TenantID,
		alertType,
		severity,
		entityID,
		dedupeKey,
		erpAlertTitle(alertType),
		firstString(log.ErrorMessage, string(alertType)),
		string(payload),
	).Error
}

func erpAlertForError(errorType string) (string, string, bool) {
	switch strings.ToUpper(strings.TrimSpace(errorType)) {
	case "ERP_PO_IMPORT_FAILED":
		return "ERP_PO_IMPORT_FAILED", "HIGH", true
	case "ERP_DO_IMPORT_FAILED":
		return "ERP_DO_IMPORT_FAILED", "HIGH", true
	case "ERP_GR_POST_FAILED":
		return "ERP_GR_POST_FAILED", "HIGH", true
	case "ERP_POD_POST_FAILED":
		return "ERP_POD_POST_FAILED", "HIGH", true
	case "ERP_MAPPING_FAILED":
		return "ERP_MAPPING_FAILED", "HIGH", true
	case "ERP_DUPLICATE_BLOCKED":
		return "ERP_DUPLICATE_BLOCKED", "WARNING", true
	case "ERP_RETRY_LIMIT_EXCEEDED":
		return "ERP_RETRY_LIMIT_EXCEEDED", "CRITICAL", true
	case "ERP_UNKNOWN_RESULT":
		return "ERP_UNKNOWN_RESULT", "CRITICAL", true
	default:
		return "", "", false
	}
}

func erpAlertTitle(alertType string) string {
	switch alertType {
	case "ERP_PO_IMPORT_FAILED":
		return "ERP purchase order import failed"
	case "ERP_DO_IMPORT_FAILED":
		return "ERP delivery order import failed"
	case "ERP_GR_POST_FAILED":
		return "ERP goods receipt posting failed"
	case "ERP_POD_POST_FAILED":
		return "ERP POD posting failed"
	case "ERP_MAPPING_FAILED":
		return "ERP mapping failed"
	case "ERP_DUPLICATE_BLOCKED":
		return "ERP duplicate document blocked"
	case "ERP_RETRY_LIMIT_EXCEEDED":
		return "ERP retry limit exceeded"
	case "ERP_UNKNOWN_RESULT":
		return "ERP posting result unknown"
	default:
		return "ERP sync alert"
	}
}

func isUnknownResultFailure(value string) bool {
	return strings.Contains(strings.ToUpper(strings.TrimSpace(value)), "UNKNOWN_RESULT")
}

func defaultJSON(raw []byte) []byte {
	if len(raw) == 0 {
		return []byte("{}")
	}
	return raw
}

func mustRepoJSON(v any, fallback any) []byte {
	out, err := json.Marshal(v)
	if err != nil || len(out) == 0 || string(out) == "null" {
		out, _ = json.Marshal(fallback)
	}
	return out
}

func externalDocumentNo(prefix, docNo string) string {
	clean := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			return r
		case r == '-', r == '_':
			return r
		default:
			return '-'
		}
	}, strings.TrimSpace(docNo))
	if clean == "" {
		clean = uuid.NewString()[:8]
	}
	maxDocLen := 50 - len(prefix) - 1
	if len(clean) > maxDocLen {
		clean = clean[len(clean)-maxDocLen:]
	}
	return prefix + "-" + clean
}

func firstString(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func mappingField(err error) string {
	msg := err.Error()
	for _, field := range []string{"supplier_code", "customer_code", "warehouse_code", "item_code", "quantity"} {
		if strings.Contains(msg, field) {
			return field
		}
	}
	return "document"
}

type productProjection struct {
	skuCode string
	uom     string
}

func (r *repository) purchaseOrderReference(ctx context.Context, tenantID uuid.UUID, poID *uuid.UUID) (string, string, map[uuid.UUID]int, error) {
	if poID == nil {
		return "", "", nil, apperr.ErrConflict("receiving is not linked to a purchase order")
	}
	type poHeader struct {
		PONo             string
		SourceDocumentNo string
		ExtensionData    []byte
	}
	var header poHeader
	if err := r.q(ctx).Table("oms.oms_purchase_orders").
		Select("po_no, source_document_no, extension_data").
		Where("tenant_id = ? AND id = ?", tenantID, *poID).
		First(&header).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", "", nil, apperr.ErrNotFound("purchase order")
		}
		return "", "", nil, err
	}
	type poLine struct {
		ProductID uuid.UUID
		LineNo    int
	}
	var lines []poLine
	if err := r.q(ctx).Table("oms.oms_purchase_order_details").
		Select("product_id, line_no").
		Where("tenant_id = ? AND purchase_order_id = ?", tenantID, *poID).
		Find(&lines).Error; err != nil {
		return "", "", nil, err
	}
	lineByProduct := map[uuid.UUID]int{}
	for _, line := range lines {
		lineByProduct[line.ProductID] = line.LineNo
	}
	docNo := header.SourceDocumentNo
	if docNo == "" {
		docNo = header.PONo
	}
	docEntry := ""
	if len(header.ExtensionData) > 0 {
		var ext map[string]any
		if err := json.Unmarshal(header.ExtensionData, &ext); err == nil {
			docEntry = fmt.Sprint(firstNonEmpty(ext["external_doc_entry"], ext["doc_entry"], ext["base_entry"]))
		}
	}
	return docNo, docEntry, lineByProduct, nil
}

func (r *repository) warehouseCode(ctx context.Context, tenantID, warehouseID uuid.UUID) (string, error) {
	var row struct{ WarehouseCode string }
	err := r.q(ctx).Table("shared.shared_warehouses").
		Select("warehouse_code").
		Where("tenant_id = ? AND id = ?", tenantID, warehouseID).
		First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", apperr.ErrNotFound("warehouse")
	}
	return row.WarehouseCode, err
}

func (r *repository) productInfo(ctx context.Context, tenantID uuid.UUID, details []wmsdomain.ReceivingDetail) (map[uuid.UUID]productProjection, error) {
	ids := make([]uuid.UUID, 0, len(details))
	seen := map[uuid.UUID]bool{}
	for _, detail := range details {
		if !seen[detail.ProductID] {
			ids = append(ids, detail.ProductID)
			seen[detail.ProductID] = true
		}
	}
	var rows []struct {
		ID      uuid.UUID
		SKUCode string
		UOM     string
	}
	if err := r.q(ctx).Table("master.ms_products").
		Select("id, sku_code, uom").
		Where("tenant_id = ? AND id IN ?", tenantID, ids).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	out := map[uuid.UUID]productProjection{}
	for _, row := range rows {
		out[row.ID] = productProjection{skuCode: row.SKUCode, uom: row.UOM}
	}
	for _, id := range ids {
		if out[id].skuCode == "" {
			return nil, apperr.ErrConflict("ERP mapping failed: product SKU is missing")
		}
	}
	return out, nil
}

func (r *repository) productInfoForShipment(ctx context.Context, tenantID uuid.UUID, details []wmsdomain.OutboundDetail) (map[uuid.UUID]productProjection, error) {
	ids := make([]uuid.UUID, 0, len(details))
	seen := map[uuid.UUID]bool{}
	for _, detail := range details {
		if !seen[detail.ProductID] {
			ids = append(ids, detail.ProductID)
			seen[detail.ProductID] = true
		}
	}
	var rows []struct {
		ID      uuid.UUID
		SKUCode string
		UOM     string
	}
	if err := r.q(ctx).Table("master.ms_products").
		Select("id, sku_code, uom").
		Where("tenant_id = ? AND id IN ?", tenantID, ids).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	out := map[uuid.UUID]productProjection{}
	for _, row := range rows {
		out[row.ID] = productProjection{skuCode: row.SKUCode, uom: row.UOM}
	}
	for _, id := range ids {
		if out[id].skuCode == "" {
			return nil, apperr.ErrConflict("ERP mapping failed: product SKU is missing")
		}
	}
	return out, nil
}

func (r *repository) salesOrderDeliveryReference(ctx context.Context, tenantID, salesOrderID uuid.UUID) (string, string, error) {
	var row struct {
		OrderNo          string
		SourceDocumentNo string
		ExtensionData    []byte
	}
	if err := r.q(ctx).Table("oms.oms_sales_orders").
		Select("order_no, source_document_no, extension_data").
		Where("tenant_id = ? AND id = ?", tenantID, salesOrderID).
		First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", "", apperr.ErrNotFound("sales order")
		}
		return "", "", err
	}
	docNo, docEntry := deliveryOrderReference(row.ExtensionData, &row.SourceDocumentNo)
	if docNo == "" {
		docNo = row.OrderNo
	}
	return docNo, docEntry, nil
}

func deliveryOrderReference(extension []byte, referenceNo *string) (string, string) {
	docNo := ""
	if referenceNo != nil {
		docNo = strings.TrimSpace(*referenceNo)
	}
	docEntry := ""
	if len(extension) > 0 {
		var ext map[string]any
		if err := json.Unmarshal(extension, &ext); err == nil {
			docNo = strings.TrimSpace(fmt.Sprint(firstNonEmpty(ext["external_doc_no"], ext["doc_no"], ext["doc_num"], docNo)))
			docEntry = strings.TrimSpace(fmt.Sprint(firstNonEmpty(ext["external_doc_entry"], ext["doc_entry"], ext["base_entry"])))
		}
	}
	return docNo, docEntry
}

func outboundLineReference(extension []byte, fallbackLineNo int) (int, int) {
	lineNo := fallbackLineNo
	baseLine := 0
	if len(extension) == 0 {
		return lineNo, baseLine
	}
	var ext map[string]any
	if err := json.Unmarshal(extension, &ext); err != nil {
		return lineNo, baseLine
	}
	lineNo = intFromAny(firstNonEmpty(ext["external_line_no"], ext["line_no"], lineNo))
	baseLine = intFromAny(firstNonEmpty(ext["base_line"], ext["BaseLine"]))
	return lineNo, baseLine
}

func intFromAny(value any) int {
	switch v := value.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case json.Number:
		i, _ := v.Int64()
		return int(i)
	case string:
		var out int
		_, _ = fmt.Sscan(v, &out)
		return out
	default:
		return 0
	}
}

func firstNonEmpty(values ...any) any {
	for _, value := range values {
		if fmt.Sprint(value) != "" && fmt.Sprint(value) != "<nil>" {
			return value
		}
	}
	return ""
}
