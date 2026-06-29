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
	ListERPTypes(ctx context.Context) ([]domain.ERPType, error)
	GetFeatureFlag(ctx context.Context, tenantID uuid.UUID) (*domain.ERPFeatureFlag, error)
	UpsertFeatureFlag(ctx context.Context, flag *domain.ERPFeatureFlag) error

	ListConnections(ctx context.Context, tenantID uuid.UUID) ([]domain.ERPConnection, error)
	GetConnection(ctx context.Context, tenantID, id uuid.UUID) (*domain.ERPConnection, error)
	SaveConnection(ctx context.Context, connection *domain.ERPConnection) error
	UpdateConnection(ctx context.Context, connection *domain.ERPConnection) error
	UpdateConnectionStatus(ctx context.Context, tenantID, id uuid.UUID, status, reason string, success bool) error

	ListMappings(ctx context.Context, tenantID uuid.UUID) ([]domain.ERPObjectMapping, error)
	UpsertMapping(ctx context.Context, mapping *domain.ERPObjectMapping) error

	ListSchedulers(ctx context.Context, tenantID uuid.UUID) ([]domain.ERPScheduler, error)
	UpsertScheduler(ctx context.Context, scheduler *domain.ERPScheduler) error

	ListSyncLogs(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ERPSyncLog, error)
	ListErrorLogs(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ERPErrorLog, error)
	ListPayloadLogs(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ERPPayloadLog, error)
	ListRetryQueue(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ERPJobQueue, error)
	RetryJob(ctx context.Context, tenantID, jobID uuid.UUID) error
	Health(ctx context.Context, tenantID uuid.UUID) (*domain.ERPHealth, error)
	EnabledTenantIDs(ctx context.Context) ([]uuid.UUID, error)
	RecordSyncLog(ctx context.Context, log *domain.ERPSyncLog) error
}

type repository struct {
	defaultDB *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{defaultDB: db}
}

func (r *repository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB).WithContext(ctx)
}

func (r *repository) ListERPTypes(ctx context.Context) ([]domain.ERPType, error) {
	var rows []domain.ERPType
	err := r.db(ctx).Where("is_active = TRUE").Order("type_name ASC").Find(&rows).Error
	return rows, err
}

func (r *repository) GetFeatureFlag(ctx context.Context, tenantID uuid.UUID) (*domain.ERPFeatureFlag, error) {
	var flag domain.ERPFeatureFlag
	err := r.db(ctx).Where("tenant_id = ?", tenantID).First(&flag).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &domain.ERPFeatureFlag{TenantID: tenantID, Enabled: false}, nil
	}
	return &flag, err
}

func (r *repository) UpsertFeatureFlag(ctx context.Context, flag *domain.ERPFeatureFlag) error {
	return r.db(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "tenant_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"enabled", "erp_type", "enabled_by", "disabled_by", "enabled_at", "disabled_at", "updated_at",
		}),
	}).Create(flag).Error
}

func (r *repository) ListConnections(ctx context.Context, tenantID uuid.UUID) ([]domain.ERPConnection, error) {
	var rows []domain.ERPConnection
	err := r.db(ctx).Where("tenant_id = ?", tenantID).Order("created_at DESC").Find(&rows).Error
	return rows, err
}

func (r *repository) GetConnection(ctx context.Context, tenantID, id uuid.UUID) (*domain.ERPConnection, error) {
	var row domain.ERPConnection
	err := r.db(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("erp connection")
	}
	return &row, err
}

func (r *repository) SaveConnection(ctx context.Context, connection *domain.ERPConnection) error {
	return r.db(ctx).Create(connection).Error
}

func (r *repository) UpdateConnection(ctx context.Context, connection *domain.ERPConnection) error {
	result := r.db(ctx).Save(connection)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound("erp connection")
	}
	return nil
}

func (r *repository) UpdateConnectionStatus(ctx context.Context, tenantID, id uuid.UUID, status, reason string, success bool) error {
	updates := map[string]any{"connection_status": status, "last_failure_reason": reason, "updated_at": gorm.Expr("NOW()")}
	if success {
		updates["last_success"] = gorm.Expr("NOW()")
		updates["last_failure_reason"] = ""
	} else {
		updates["last_failure"] = gorm.Expr("NOW()")
	}
	result := r.db(ctx).Model(&domain.ERPConnection{}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound("erp connection")
	}
	return nil
}

func (r *repository) ListMappings(ctx context.Context, tenantID uuid.UUID) ([]domain.ERPObjectMapping, error) {
	var rows []domain.ERPObjectMapping
	err := r.db(ctx).Where("tenant_id = ?", tenantID).Order("object_type ASC").Find(&rows).Error
	return rows, err
}

func (r *repository) UpsertMapping(ctx context.Context, mapping *domain.ERPObjectMapping) error {
	return r.db(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "tenant_id"}, {Name: "erp_type"}, {Name: "object_type"}, {Name: "local_object"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"connection_id", "erp_object", "field_mapping", "transform_rules", "enabled", "updated_by", "updated_at",
		}),
	}).Create(mapping).Error
}

func (r *repository) ListSchedulers(ctx context.Context, tenantID uuid.UUID) ([]domain.ERPScheduler, error) {
	var rows []domain.ERPScheduler
	err := r.db(ctx).Where("tenant_id = ?", tenantID).Order("job_code ASC").Find(&rows).Error
	return rows, err
}

func (r *repository) UpsertScheduler(ctx context.Context, scheduler *domain.ERPScheduler) error {
	return r.db(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "tenant_id"}, {Name: "job_code"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"connection_id", "object_type", "sync_mode", "cron_expression", "enabled", "next_run_at", "status", "updated_by", "updated_at",
		}),
	}).Create(scheduler).Error
}

func (r *repository) ListSyncLogs(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ERPSyncLog, error) {
	var rows []domain.ERPSyncLog
	err := limited(r.db(ctx), limit).Where("tenant_id = ?", tenantID).Order("started_at DESC").Find(&rows).Error
	return rows, err
}

func (r *repository) ListErrorLogs(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ERPErrorLog, error) {
	var rows []domain.ERPErrorLog
	err := limited(r.db(ctx), limit).Where("tenant_id = ?", tenantID).Order("created_at DESC").Find(&rows).Error
	return rows, err
}

func (r *repository) ListPayloadLogs(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ERPPayloadLog, error) {
	var rows []domain.ERPPayloadLog
	err := limited(r.db(ctx), limit).Where("tenant_id = ?", tenantID).Order("created_at DESC").Find(&rows).Error
	return rows, err
}

func (r *repository) ListRetryQueue(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ERPJobQueue, error) {
	var rows []domain.ERPJobQueue
	err := limited(r.db(ctx), limit).
		Where("tenant_id = ? AND status IN ?", tenantID, []string{"PENDING", "FAILED", "RETRY"}).
		Order("priority ASC, created_at ASC").
		Find(&rows).Error
	return rows, err
}

func (r *repository) RetryJob(ctx context.Context, tenantID, jobID uuid.UUID) error {
	result := r.db(ctx).Model(&domain.ERPJobQueue{}).
		Where("tenant_id = ? AND id = ?", tenantID, jobID).
		Updates(map[string]any{
			"status":        "PENDING",
			"next_retry_at": nil,
			"error_message": "",
			"updated_at":    gorm.Expr("NOW()"),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound("erp retry job")
	}
	return nil
}

func (r *repository) Health(ctx context.Context, tenantID uuid.UUID) (*domain.ERPHealth, error) {
	flag, err := r.GetFeatureFlag(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	health := &domain.ERPHealth{
		TenantID:         tenantID,
		FeatureEnabled:   flag.Enabled,
		ERPType:          flag.ERPType,
		ConnectionStatus: domain.ConnectionFeatureFlagDisabled,
		HealthStatus:     "DISABLED",
		SchedulerStatus:  "STOPPED",
	}
	var conn domain.ERPConnection
	err = r.db(ctx).Where("tenant_id = ? AND enabled = TRUE", tenantID).Order("updated_at DESC").First(&conn).Error
	if err == nil {
		health.ConnectionID = &conn.ID
		health.ConnectionStatus = conn.ConnectionStatus
		health.LastSuccess = conn.LastSuccess
		health.LastFailure = conn.LastFailure
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	_ = r.db(ctx).Model(&domain.ERPJobQueue{}).Where("tenant_id = ? AND status = ?", tenantID, "FAILED").Count(&health.FailedJobs).Error
	_ = r.db(ctx).Model(&domain.ERPJobQueue{}).Where("tenant_id = ? AND status IN ?", tenantID, []string{"PENDING", "RETRY"}).Count(&health.RetryQueue).Error
	if flag.Enabled {
		health.HealthStatus = "HEALTHY"
		if health.ConnectionStatus != domain.ConnectionConnected {
			health.HealthStatus = "DEGRADED"
		}
		health.SchedulerStatus = "IDLE"
		var activeSchedulers int64
		_ = r.db(ctx).Model(&domain.ERPScheduler{}).Where("tenant_id = ? AND enabled = TRUE", tenantID).Count(&activeSchedulers).Error
		if activeSchedulers > 0 {
			health.SchedulerStatus = "ACTIVE"
		}
	}
	return health, nil
}

func (r *repository) EnabledTenantIDs(ctx context.Context) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	err := r.db(ctx).Model(&domain.ERPFeatureFlag{}).Where("enabled = TRUE").Pluck("tenant_id", &ids).Error
	return ids, err
}

func (r *repository) RecordSyncLog(ctx context.Context, log *domain.ERPSyncLog) error {
	return r.db(ctx).Create(log).Error
}

func limited(db *gorm.DB, limit int) *gorm.DB {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	return db.Limit(limit)
}
