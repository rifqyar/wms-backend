package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/task/domain"
)

type LaborRepository interface {
	// Worker Profiles
	SaveWorkerProfile(ctx context.Context, profile *domain.WorkerProfile) error
	FindWorkerProfile(ctx context.Context, userID uuid.UUID) (*domain.WorkerProfile, error)
	UpdateWorkerProfile(ctx context.Context, profile *domain.WorkerProfile) error
	ListAvailableWorkers(ctx context.Context, tenantID, warehouseID uuid.UUID, zoneID *uuid.UUID, requiredTaskType *domain.TaskType) ([]*domain.WorkerProfile, error)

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
