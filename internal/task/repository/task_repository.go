package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/task/domain"
)

type TaskRepository interface {
	Save(ctx context.Context, task *domain.Task) error
	UpdateStatus(ctx context.Context, taskID uuid.UUID, status domain.TaskStatus) error
	FindBySourceDocument(ctx context.Context, tenantID, sourceID uuid.UUID, docType int16) ([]*domain.Task, error)
	FindByID(ctx context.Context, taskID uuid.UUID) (*domain.Task, error)
}

type taskRepository struct {
	defaultDB *gorm.DB
}

func NewTaskRepository(db *gorm.DB) TaskRepository {
	return &taskRepository{defaultDB: db}
}

func (r *taskRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *taskRepository) Save(ctx context.Context, task *domain.Task) error {
	return r.db(ctx).WithContext(ctx).Create(task).Error
}

func (r *taskRepository) UpdateStatus(ctx context.Context, taskID uuid.UUID, status domain.TaskStatus) error {
	return r.db(ctx).WithContext(ctx).
		Model(&domain.Task{}).
		Where("id = ?", taskID).
		Update("task_status", status).Error
}

func (r *taskRepository) FindBySourceDocument(ctx context.Context, tenantID, sourceID uuid.UUID, docType int16) ([]*domain.Task, error) {
	var tasks []*domain.Task
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND source_document_id = ? AND source_document_type = ?", tenantID, sourceID, docType).
		Find(&tasks).Error
	return tasks, err
}

func (r *taskRepository) FindByID(ctx context.Context, taskID uuid.UUID) (*domain.Task, error) {
	var task domain.Task
	err := r.db(ctx).WithContext(ctx).First(&task, "id = ?", taskID).Error
	return &task, err
}
