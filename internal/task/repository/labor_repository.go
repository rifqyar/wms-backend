package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/task/domain"
)

type LaborRepository interface {
	// Worker Profiles
	SaveWorkerProfile(ctx context.Context, profile *domain.WorkerProfile) error
	FindWorkerProfile(ctx context.Context, userID uuid.UUID) (*domain.WorkerProfile, error)
	UpdateWorkerProfile(ctx context.Context, profile *domain.WorkerProfile) error
	ListAvailableWorkers(ctx context.Context, tenantID, warehouseID uuid.UUID, zoneID *uuid.UUID, requiredTaskType *domain.TaskType) ([]*domain.WorkerProfile, error)
	UpsertLaborStandard(ctx context.Context, standard *domain.LaborStandard) error
	ListLaborStandards(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]domain.LaborStandard, error)
	FindActiveLaborStandard(ctx context.Context, tenantID, warehouseID uuid.UUID, taskType domain.TaskType) (*domain.LaborStandard, error)

	// Workload Forecasts
	SaveWorkloadForecast(ctx context.Context, forecast *domain.WorkloadForecast) error
	FindWorkloadForecast(ctx context.Context, tenantID, warehouseID, zoneID uuid.UUID, date string) (*domain.WorkloadForecast, error)
}

type laborRepository struct {
	defaultDB *gorm.DB
}

func NewLaborRepository(db *gorm.DB) LaborRepository {
	return &laborRepository{defaultDB: db}
}

func (r *laborRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

// ---- Worker Profiles ----

func (r *laborRepository) SaveWorkerProfile(ctx context.Context, profile *domain.WorkerProfile) error {
	return r.db(ctx).WithContext(ctx).Create(profile).Error
}

func (r *laborRepository) FindWorkerProfile(ctx context.Context, userID uuid.UUID) (*domain.WorkerProfile, error) {
	var p domain.WorkerProfile
	err := r.db(ctx).WithContext(ctx).Where("user_id = ?", userID).First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *laborRepository) UpdateWorkerProfile(ctx context.Context, profile *domain.WorkerProfile) error {
	return r.db(ctx).WithContext(ctx).Save(profile).Error
}

func (r *laborRepository) ListAvailableWorkers(ctx context.Context, tenantID, warehouseID uuid.UUID, zoneID *uuid.UUID, requiredTaskType *domain.TaskType) ([]*domain.WorkerProfile, error) {
	var workers []*domain.WorkerProfile

	q := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND is_active = true", tenantID, warehouseID).
		Where("active_tasks < max_concurrent_tasks")

	if zoneID != nil {
		q = q.Where("(zone_id = ? OR zone_id IS NULL)", *zoneID)
	}

	if requiredTaskType != nil {
		bit := 1 << (*requiredTaskType - 1)
		// Check if the skills bitmap contains the required bit
		q = q.Where("(skills_bitmap & ?) != 0", bit)
	}

	// Order by lowest active tasks, then lowest fatigue level
	err := q.Order("active_tasks ASC, fatigue_level ASC").Find(&workers).Error
	return workers, err
}

func (r *laborRepository) UpsertLaborStandard(ctx context.Context, standard *domain.LaborStandard) error {
	return r.db(ctx).WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "tenant_id"}, {Name: "warehouse_id"}, {Name: "task_type"}, {Name: "effective_from"},
		},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"standard_seconds": standard.StandardSeconds,
			"travel_seconds":   standard.TravelSeconds,
			"is_active":        standard.IsActive,
			"created_by":       standard.CreatedBy,
			"updated_at":       standard.UpdatedAt,
		}),
	}).Create(standard).Error
}

func (r *laborRepository) ListLaborStandards(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]domain.LaborStandard, error) {
	var rows []domain.LaborStandard
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID).
		Order("task_type ASC, effective_from DESC").
		Find(&rows).Error
	return rows, err
}

func (r *laborRepository) FindActiveLaborStandard(ctx context.Context, tenantID, warehouseID uuid.UUID, taskType domain.TaskType) (*domain.LaborStandard, error) {
	var standard domain.LaborStandard
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND task_type = ? AND is_active = true AND effective_from <= CURRENT_DATE", tenantID, warehouseID, taskType).
		Order("effective_from DESC").
		First(&standard).Error
	if err != nil {
		return nil, err
	}
	return &standard, nil
}

// ---- Workload Forecasts ----

func (r *laborRepository) SaveWorkloadForecast(ctx context.Context, forecast *domain.WorkloadForecast) error {
	return r.db(ctx).WithContext(ctx).Create(forecast).Error
}

func (r *laborRepository) FindWorkloadForecast(ctx context.Context, tenantID, warehouseID, zoneID uuid.UUID, date string) (*domain.WorkloadForecast, error) {
	var f domain.WorkloadForecast
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND zone_id = ? AND forecast_date = ?", tenantID, warehouseID, zoneID, date).
		First(&f).Error
	if err != nil {
		return nil, err
	}
	return &f, nil
}
