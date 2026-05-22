package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
)

type VASRepository interface {
	SaveOrder(ctx context.Context, order *domain.VASOrder) error
	FindOrder(ctx context.Context, id uuid.UUID) (*domain.VASOrder, error)
	FindOrdersByOutboundID(ctx context.Context, tenantID, warehouseID, outboundID uuid.UUID) ([]*domain.VASOrder, error)
	ListOrders(ctx context.Context, tenantID, warehouseID uuid.UUID, limit, offset int, status *domain.VASStatus) ([]*domain.VASOrder, int64, error)
	UpdateOrder(ctx context.Context, order *domain.VASOrder) error
	FindTask(ctx context.Context, id uuid.UUID) (*domain.VASTask, error)
	FindTaskByTaskID(ctx context.Context, orchestrationTaskID uuid.UUID) (*domain.VASTask, error)
	UpdateTask(ctx context.Context, task *domain.VASTask) error
	SaveMaterialConsumption(ctx context.Context, material *domain.VASMaterial) error
}

type vasRepository struct {
	defaultDB *gorm.DB
}

func NewVASRepository(db *gorm.DB) VASRepository {
	return &vasRepository{defaultDB: db}
}

func (r *vasRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *vasRepository) SaveOrder(ctx context.Context, order *domain.VASOrder) error {
	return r.db(ctx).WithContext(ctx).Create(order).Error
}

func (r *vasRepository) FindOrder(ctx context.Context, id uuid.UUID) (*domain.VASOrder, error) {
	var order domain.VASOrder
	err := r.db(ctx).WithContext(ctx).
		Preload("Tasks").
		Preload("Tasks.Materials").
		Where("id = ?", id).
		First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *vasRepository) FindOrdersByOutboundID(ctx context.Context, tenantID, warehouseID, outboundID uuid.UUID) ([]*domain.VASOrder, error) {
	var rows []*domain.VASOrder
	err := r.db(ctx).WithContext(ctx).
		Preload("Tasks").
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID).
		Where("outbound_header_id = ? OR (reference_type = ? AND reference_id = ?)", outboundID, "OUTBOUND", outboundID).
		Order("created_at DESC").
		Find(&rows).Error
	return rows, err
}

func (r *vasRepository) ListOrders(ctx context.Context, tenantID, warehouseID uuid.UUID, limit, offset int, status *domain.VASStatus) ([]*domain.VASOrder, int64, error) {
	var (
		rows  []*domain.VASOrder
		total int64
	)
	q := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID)
	if status != nil {
		q = q.Where("status = ?", *status)
	}
	q.Model(&domain.VASOrder{}).Count(&total)
	err := q.Preload("Tasks").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&rows).Error
	return rows, total, err
}

func (r *vasRepository) UpdateOrder(ctx context.Context, order *domain.VASOrder) error {
	return r.db(ctx).WithContext(ctx).Save(order).Error
}

func (r *vasRepository) FindTask(ctx context.Context, id uuid.UUID) (*domain.VASTask, error) {
	var task domain.VASTask
	err := r.db(ctx).WithContext(ctx).
		Preload("Materials").
		Where("id = ?", id).
		First(&task).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *vasRepository) FindTaskByTaskID(ctx context.Context, orchestrationTaskID uuid.UUID) (*domain.VASTask, error) {
	var task domain.VASTask
	err := r.db(ctx).WithContext(ctx).
		Preload("Materials").
		Where("task_id = ?", orchestrationTaskID).
		First(&task).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *vasRepository) UpdateTask(ctx context.Context, task *domain.VASTask) error {
	return r.db(ctx).WithContext(ctx).Save(task).Error
}

func (r *vasRepository) SaveMaterialConsumption(ctx context.Context, material *domain.VASMaterial) error {
	return r.db(ctx).WithContext(ctx).Create(material).Error
}
