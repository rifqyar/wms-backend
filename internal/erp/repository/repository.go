package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/erp/domain"
	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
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

	ListJobs(ctx context.Context, tenantID uuid.UUID, statuses []domain.JobStatus, limit int) ([]domain.Job, error)
	RetryJob(ctx context.Context, tenantID, jobID uuid.UUID) error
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
	ListImportedDocuments(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ImportedDocument, error)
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

func (r *repository) RetryJob(ctx context.Context, tenantID, jobID uuid.UUID) error {
	res := r.q(ctx).Model(&domain.Job{}).
		Where("tenant_id = ? AND id = ? AND job_status IN ?", tenantID, jobID, []domain.JobStatus{domain.JobStatusFailed, domain.JobStatusRetry}).
		Updates(map[string]any{
			"job_status":    domain.JobStatusQueued,
			"retry_count":   0,
			"next_retry_at": nil,
			"last_error":    "",
			"updated_at":    gorm.Expr("NOW()"),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apperr.ErrNotFound("erp retry job")
	}
	return nil
}

func (r *repository) CountFailedJobs(ctx context.Context, tenantID uuid.UUID) (int64, error) {
	var count int64
	err := r.q(ctx).Model(&domain.Job{}).Where("tenant_id = ? AND job_status = ?", tenantID, domain.JobStatusFailed).Count(&count).Error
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
	return rows, err
}

func (r *repository) ListPayloadLogs(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.PayloadLog, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var rows []domain.PayloadLog
	err := r.q(ctx).Where("tenant_id = ?", tenantID).Order("created_at DESC").Limit(limit).Find(&rows).Error
	return rows, err
}

func (r *repository) SaveSyncLog(ctx context.Context, log *domain.SyncLog) error {
	return r.q(ctx).Create(log).Error
}

func (r *repository) SaveErrorLog(ctx context.Context, log *domain.ErrorLog) error {
	return r.q(ctx).Create(log).Error
}

func (r *repository) QueueErrorRetry(ctx context.Context, tenantID, errorID uuid.UUID) error {
	var errLog domain.ErrorLog
	if err := r.q(ctx).Where("tenant_id = ? AND id = ?", tenantID, errorID).First(&errLog).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperr.ErrNotFound("erp error")
		}
		return err
	}
	job := &domain.Job{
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
	return r.q(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.WithContext(ctx).Create(job).Error; err != nil {
			return err
		}
		return tx.WithContext(ctx).Model(&domain.ErrorLog{}).
			Where("tenant_id = ? AND id = ?", tenantID, errorID).
			Updates(map[string]any{"job_id": job.ID, "resolved": false}).Error
	})
}

func (r *repository) SavePayloadLog(ctx context.Context, log *domain.PayloadLog) error {
	return r.q(ctx).Create(log).Error
}

func (r *repository) UpsertImportedDocument(ctx context.Context, doc *domain.ImportedDocument) (bool, error) {
	res := r.q(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "tenant_id"},
			{Name: "adapter_type"},
			{Name: "external_object_type"},
			{Name: "external_doc_no"},
			{Name: "direction"},
		},
		DoNothing: true,
	}).Create(doc)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *repository) ListImportedDocuments(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ImportedDocument, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var rows []domain.ImportedDocument
	err := r.q(ctx).Where("tenant_id = ?", tenantID).Order("created_at DESC").Limit(limit).Find(&rows).Error
	return rows, err
}
