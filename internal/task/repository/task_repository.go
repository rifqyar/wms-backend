package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/task/domain"
)

type TaskRepository interface {
	Save(ctx context.Context, task *domain.Task) error
	Update(ctx context.Context, task *domain.Task) error
	UpdateStatus(ctx context.Context, taskID uuid.UUID, status domain.TaskStatus) error
	FindBySourceDocument(ctx context.Context, tenantID, sourceID uuid.UUID, docType int16) ([]*domain.Task, error)
	FindByID(ctx context.Context, taskID uuid.UUID) (*domain.Task, error)
	FindQueuedTasks(ctx context.Context, tenantID, warehouseID uuid.UUID, taskType *domain.TaskType) ([]domain.Task, error)
	FindNextInterleaved(ctx context.Context, tenantID, warehouseID uuid.UUID, excludeType domain.TaskType) (*domain.Task, error)
	SaveAssignment(ctx context.Context, assignment *domain.TaskAssignment) error
	SaveHistory(ctx context.Context, history *domain.TaskHistory) error
	FindTimedOutTasks(ctx context.Context, timeoutDuration time.Duration) ([]domain.Task, error)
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

func (r *taskRepository) Update(ctx context.Context, task *domain.Task) error {
	return r.db(ctx).WithContext(ctx).Save(task).Error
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

// FindQueuedTasks returns priority-sorted pending/assigned tasks for a warehouse.
// Ordered by priority_level DESC (highest first), then created_at ASC (FIFO within same priority).
func (r *taskRepository) FindQueuedTasks(ctx context.Context, tenantID, warehouseID uuid.UUID, taskType *domain.TaskType) ([]domain.Task, error) {
	var tasks []domain.Task
	q := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID).
		Where("task_status IN ?", []domain.TaskStatus{domain.TaskStatusPending, domain.TaskStatusAssigned, domain.TaskStatusInProgress}).
		Where("task_type <> ? OR jsonb_exists(extension_data, 'putaway_detail_id')", domain.TaskTypePutaway).
		Order("dynamic_priority DESC, priority_level DESC, created_at ASC")

	if taskType != nil {
		q = q.Where("task_type = ?", *taskType)
	}

	err := q.Find(&tasks).Error
	return tasks, err
}

// FindNextInterleaved finds the highest priority pending task of a DIFFERENT type
// than the one just completed. This supports task interleaving for forklift efficiency.
func (r *taskRepository) FindNextInterleaved(ctx context.Context, tenantID, warehouseID uuid.UUID, excludeType domain.TaskType) (*domain.Task, error) {
	var task domain.Task
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID).
		Where("task_status = ?", domain.TaskStatusPending).
		Where("task_type != ?", excludeType).
		Order("dynamic_priority DESC, priority_level DESC, created_at ASC").
		First(&task).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &task, nil
}

func (r *taskRepository) SaveAssignment(ctx context.Context, assignment *domain.TaskAssignment) error {
	return r.db(ctx).WithContext(ctx).Create(assignment).Error
}

func (r *taskRepository) SaveHistory(ctx context.Context, history *domain.TaskHistory) error {
	return r.db(ctx).WithContext(ctx).Create(history).Error
}

// FindTimedOutTasks returns tasks that are assigned or in progress and have exceeded the timeout.
func (r *taskRepository) FindTimedOutTasks(ctx context.Context, timeoutDuration time.Duration) ([]domain.Task, error) {
	var tasks []domain.Task
	cutoff := time.Now().UTC().Add(-timeoutDuration)

	// A task is timed out if:
	// 1. Status is Assigned and there is an assignment older than cutoff.
	// 2. Status is InProgress and started_at is older than cutoff.
	err := r.db(ctx).WithContext(ctx).
		Where("task_status = ? AND started_at < ?", domain.TaskStatusInProgress, cutoff).
		Or("task_status = ? AND id IN (SELECT task_id FROM task.task_assignments WHERE assigned_at < ? AND completed_at IS NULL)", domain.TaskStatusAssigned, cutoff).
		Find(&tasks).Error

	return tasks, err
}
