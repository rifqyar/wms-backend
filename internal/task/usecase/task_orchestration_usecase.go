package usecase

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	"github.com/rifqyar/wms-backend/internal/task/domain"
	"github.com/rifqyar/wms-backend/internal/task/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

const maxTaskRetries = 3

// OutboxSaver is a minimal interface for outbox event emission.
type OutboxSaver interface {
	Save(ctx context.Context, record *int_domain.IntegrationOutbox) error
}

// BaseTaskOrchestration holds shared dependencies for all task usecases.
type BaseTaskOrchestration struct {
	TaskRepo   repository.TaskRepository
	OutboxRepo OutboxSaver
	Uow        transaction.UnitOfWork
	Log        *zap.Logger
}

func (b *BaseTaskOrchestration) emitOutboxEvent(ctx context.Context, tenantID, aggregateID uuid.UUID, aggregateType, eventType string, payloadData map[string]any) error {
	payload, _ := json.Marshal(payloadData)
	outbox := &int_domain.IntegrationOutbox{
		ID:            uuid.New(),
		TenantID:      tenantID,
		AggregateType: aggregateType,
		AggregateID:   aggregateID,
		EventType:     eventType,
		EventPayload:  payload,
		PublishStatus: int_domain.PublishStatusPending,
	}
	return b.OutboxRepo.Save(ctx, outbox)
}

func (b *BaseTaskOrchestration) recordHistory(ctx context.Context, taskID uuid.UUID, oldStatus, newStatus domain.TaskStatus, remarks string, changedBy *uuid.UUID) error {
	oldS := int16(oldStatus)
	newS := int16(newStatus)
	return b.TaskRepo.SaveHistory(ctx, &domain.TaskHistory{
		ID:        uuid.New(),
		TaskID:    taskID,
		OldStatus: &oldS,
		NewStatus: &newS,
		Remarks:   remarks,
		ChangedBy: changedBy,
		ChangedAt: time.Now().UTC(),
	})
}

// ==============================================================================
// GetTaskQueue (GET /api/v1/tasks/queue)
// ==============================================================================

type GetTaskQueueUseCase struct {
	BaseTaskOrchestration
}

func NewGetTaskQueueUseCase(base BaseTaskOrchestration) *GetTaskQueueUseCase {
	return &GetTaskQueueUseCase{base}
}

func (uc *GetTaskQueueUseCase) Execute(ctx context.Context, tenantID, warehouseID uuid.UUID, taskType *domain.TaskType) ([]domain.Task, error) {
	return uc.TaskRepo.FindQueuedTasks(ctx, tenantID, warehouseID, taskType)
}

// ==============================================================================
// AssignTask (POST /api/v1/tasks/:id/assign)
// ==============================================================================

type AssignTaskInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	TaskID      uuid.UUID
	UserID      uuid.UUID
}

type AssignTaskUseCase struct {
	BaseTaskOrchestration
}

func NewAssignTaskUseCase(base BaseTaskOrchestration) *AssignTaskUseCase {
	return &AssignTaskUseCase{base}
}

func (uc *AssignTaskUseCase) Execute(ctx context.Context, input AssignTaskInput) error {
	return uc.Uow.Do(ctx, func(txCtx context.Context) error {
		task, err := uc.TaskRepo.FindByID(txCtx, input.TaskID)
		if err != nil {
			return err
		}

		// Warehouse isolation: task must belong to the same tenant & warehouse
		if task.TenantID != input.TenantID || task.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("task does not belong to this warehouse")
		}

		if task.TaskStatus != domain.TaskStatusPending {
			return apperr.ErrConflict("task must be in Pending status to assign")
		}

		oldStatus := task.TaskStatus
		task.Assign(input.UserID)

		if err := uc.TaskRepo.Update(txCtx, task); err != nil {
			return err
		}

		// Create assignment record
		if err := uc.TaskRepo.SaveAssignment(txCtx, &domain.TaskAssignment{
			ID:             uuid.New(),
			TaskID:         task.ID,
			AssignedUserID: input.UserID,
			AssignedAt:     time.Now().UTC(),
		}); err != nil {
			return err
		}

		// Record history
		_ = uc.recordHistory(txCtx, task.ID, oldStatus, task.TaskStatus, "task assigned", &input.UserID)

		return uc.emitOutboxEvent(txCtx, input.TenantID, task.ID, "Task", "TaskAssigned", map[string]any{
			"task_id": task.ID, "user_id": input.UserID, "task_type": task.TaskType,
		})
	})
}

// ==============================================================================
// StartTask (POST /api/v1/tasks/:id/start)
// ==============================================================================

type StartTaskInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	TaskID      uuid.UUID
	UserID      uuid.UUID
}

type StartTaskUseCase struct {
	BaseTaskOrchestration
}

func NewStartTaskUseCase(base BaseTaskOrchestration) *StartTaskUseCase {
	return &StartTaskUseCase{base}
}

func (uc *StartTaskUseCase) Execute(ctx context.Context, input StartTaskInput) error {
	return uc.Uow.Do(ctx, func(txCtx context.Context) error {
		task, err := uc.TaskRepo.FindByID(txCtx, input.TaskID)
		if err != nil {
			return err
		}

		if task.TenantID != input.TenantID || task.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("task does not belong to this warehouse")
		}

		// Ownership validation: only the assigned user can start
		if task.AssignedUserID == nil || *task.AssignedUserID != input.UserID {
			return apperr.ErrForbidden("task is not assigned to this user")
		}

		if task.TaskStatus != domain.TaskStatusAssigned {
			return apperr.ErrConflict("task must be in Assigned status to start")
		}

		oldStatus := task.TaskStatus
		task.Start()

		if err := uc.TaskRepo.Update(txCtx, task); err != nil {
			return err
		}

		_ = uc.recordHistory(txCtx, task.ID, oldStatus, task.TaskStatus, "task started", &input.UserID)

		return uc.emitOutboxEvent(txCtx, input.TenantID, task.ID, "Task", "TaskStarted", map[string]any{
			"task_id": task.ID, "user_id": input.UserID,
		})
	})
}

// ==============================================================================
// CompleteTask (POST /api/v1/tasks/:id/complete)
// ==============================================================================

type CompleteTaskInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	TaskID      uuid.UUID
	UserID      uuid.UUID
}

type CompleteTaskOutput struct {
	NextTask *domain.Task `json:"next_task,omitempty"`
}

type CompleteTaskUseCase struct {
	BaseTaskOrchestration
}

func NewCompleteTaskUseCase(base BaseTaskOrchestration) *CompleteTaskUseCase {
	return &CompleteTaskUseCase{base}
}

func (uc *CompleteTaskUseCase) Execute(ctx context.Context, input CompleteTaskInput) (*CompleteTaskOutput, error) {
	var out CompleteTaskOutput
	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		task, err := uc.TaskRepo.FindByID(txCtx, input.TaskID)
		if err != nil {
			return err
		}

		if task.TenantID != input.TenantID || task.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("task does not belong to this warehouse")
		}

		if task.AssignedUserID == nil || *task.AssignedUserID != input.UserID {
			return apperr.ErrForbidden("task is not assigned to this user")
		}

		if task.TaskStatus != domain.TaskStatusInProgress {
			return apperr.ErrConflict("task must be in InProgress status to complete")
		}

		oldStatus := task.TaskStatus
		task.Complete()

		if err := uc.TaskRepo.Update(txCtx, task); err != nil {
			return err
		}

		_ = uc.recordHistory(txCtx, task.ID, oldStatus, task.TaskStatus, "task completed", &input.UserID)

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, task.ID, "Task", "TaskCompleted", map[string]any{
			"task_id": task.ID, "user_id": input.UserID, "task_type": task.TaskType,
		})

		// Interleaving: suggest next task of a different type
		nextTask, err := uc.TaskRepo.FindNextInterleaved(txCtx, input.TenantID, input.WarehouseID, task.TaskType)
		if err != nil {
			uc.Log.Warn("interleaving lookup failed", zap.Error(err))
		}
		out.NextTask = nextTask

		return nil
	})

	return &out, err
}

// ==============================================================================
// FailTask (POST /api/v1/tasks/:id/fail)
// ==============================================================================

type FailTaskInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	TaskID      uuid.UUID
	UserID      uuid.UUID
	Reason      string
}

type FailTaskUseCase struct {
	BaseTaskOrchestration
}

func NewFailTaskUseCase(base BaseTaskOrchestration) *FailTaskUseCase {
	return &FailTaskUseCase{base}
}

func (uc *FailTaskUseCase) Execute(ctx context.Context, input FailTaskInput) error {
	return uc.Uow.Do(ctx, func(txCtx context.Context) error {
		task, err := uc.TaskRepo.FindByID(txCtx, input.TaskID)
		if err != nil {
			return err
		}

		if task.TenantID != input.TenantID || task.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("task does not belong to this warehouse")
		}

		if task.TaskStatus != domain.TaskStatusInProgress && task.TaskStatus != domain.TaskStatusAssigned {
			return apperr.ErrConflict("task must be in Assigned or InProgress status to fail")
		}

		oldStatus := task.TaskStatus
		permanentlyFailed := task.Fail(maxTaskRetries)

		if err := uc.TaskRepo.Update(txCtx, task); err != nil {
			return err
		}

		remarks := input.Reason
		if !permanentlyFailed {
			remarks = "retrying: " + input.Reason
		}
		_ = uc.recordHistory(txCtx, task.ID, oldStatus, task.TaskStatus, remarks, &input.UserID)

		eventType := "TaskRetried"
		if permanentlyFailed {
			eventType = "TaskFailed"
		}

		return uc.emitOutboxEvent(txCtx, input.TenantID, task.ID, "Task", eventType, map[string]any{
			"task_id":     task.ID,
			"user_id":     input.UserID,
			"reason":      input.Reason,
			"retry_count": task.RetryCount,
			"permanent":   permanentlyFailed,
		})
	})
}
