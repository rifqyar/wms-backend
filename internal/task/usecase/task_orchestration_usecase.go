package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	"github.com/rifqyar/wms-backend/internal/task/domain"
	"github.com/rifqyar/wms-backend/internal/task/repository"
	wms_domain "github.com/rifqyar/wms-backend/internal/wms/domain"
	wms_repo "github.com/rifqyar/wms-backend/internal/wms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

const maxTaskRetries = 3

// OutboxSaver is a minimal interface for outbox event emission.
type OutboxSaver interface {
	Save(ctx context.Context, record *int_domain.IntegrationOutbox) error
}

// BaseTaskOrchestration holds shared dependencies for all task usecases.
type BaseTaskOrchestration struct {
	TaskRepo     repository.TaskRepository
	PickingRepo  wms_repo.PickingRepository
	OutboundRepo wms_repo.OutboundRepository
	OutboxRepo   OutboxSaver
	Uow          transaction.UnitOfWork
	Log          *zap.Logger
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

type pickingTaskPayload struct {
	PickingID       string  `json:"picking_id"`
	PickingDetailID string  `json:"picking_detail_id"`
	OrderedQty      float64 `json:"ordered_qty"`
}

func (b *BaseTaskOrchestration) syncPickingTaskStarted(ctx context.Context, task *domain.Task, userID uuid.UUID) error {
	if task.TaskType != domain.TaskTypePicking || b.PickingRepo == nil {
		return nil
	}
	var payload pickingTaskPayload
	if err := json.Unmarshal(task.ExtensionData, &payload); err != nil || payload.PickingID == "" {
		return nil
	}
	pickingID, err := uuid.Parse(payload.PickingID)
	if err != nil {
		return nil
	}
	picking, err := b.PickingRepo.FindByID(ctx, pickingID)
	if err != nil {
		return fmt.Errorf("find picking for task start: %w", err)
	}
	if picking.PickingStatus != wms_domain.PickingStatusPending && picking.PickingStatus != wms_domain.PickingStatusInProgress {
		return nil
	}
	now := time.Now().UTC()
	picking.PickingStatus = wms_domain.PickingStatusInProgress
	if picking.AssignedTo == nil {
		picking.AssignedTo = &userID
	}
	if picking.StartedAt == nil {
		picking.StartedAt = &now
	}
	if err := b.PickingRepo.Update(ctx, picking); err != nil {
		return fmt.Errorf("sync picking start from task: %w", err)
	}
	_ = b.emitOutboxEvent(ctx, task.TenantID, picking.ID, "Picking", "PickingStarted", map[string]any{
		"picking_id": picking.ID.String(),
		"task_id":    task.ID.String(),
		"started_by": userID.String(),
	})
	return nil
}

func resolvedPickLine(status wms_domain.PickingLineStatus) bool {
	return status == wms_domain.PickingLinePicked ||
		status == wms_domain.PickingLineShortPick ||
		status == wms_domain.PickingLineFailed ||
		status == wms_domain.PickingLineSkipped ||
		status == wms_domain.PickingLineCancelled
}

func fullyResolvedPickLine(detail *wms_domain.PickingDetail) bool {
	if detail.LineStatus == wms_domain.PickingLineShortPick && detail.ConfirmedQty < detail.PickedQty {
		return false
	}
	return resolvedPickLine(detail.LineStatus)
}

func aggregateTaskPicking(picking *wms_domain.Picking) (wms_domain.PickingStatus, float64, float64, bool) {
	var totalPicked float64
	var totalShort float64
	allResolved := len(picking.Details) > 0
	hasShort := false
	hasActive := false
	for _, d := range picking.Details {
		totalPicked += d.ConfirmedQty
		totalShort += d.ShortQty
		if d.LineStatus == wms_domain.PickingLineShortPick || d.ShortQty > 0 {
			hasShort = true
		}
		if !fullyResolvedPickLine(&d) {
			allResolved = false
		}
		if d.LineStatus != wms_domain.PickingLinePending || d.ConfirmedQty > 0 || d.ShortQty > 0 {
			hasActive = true
		}
	}
	switch {
	case allResolved && hasShort:
		return wms_domain.PickingStatusPartiallyPicked, totalPicked, totalShort, true
	case allResolved:
		return wms_domain.PickingStatusCompleted, totalPicked, totalShort, true
	case hasActive || picking.StartedAt != nil:
		return wms_domain.PickingStatusInProgress, totalPicked, totalShort, false
	default:
		return wms_domain.PickingStatusPending, totalPicked, totalShort, false
	}
}

func outboundStatusFromTaskPicking(status wms_domain.PickingStatus) wms_domain.OutboundStatus {
	if status == wms_domain.PickingStatusPartiallyPicked {
		return wms_domain.OutboundStatusPartiallyPicked
	}
	if status == wms_domain.PickingStatusCompleted {
		return wms_domain.OutboundStatusPicked
	}
	return wms_domain.OutboundStatusPicking
}

func (b *BaseTaskOrchestration) syncPickingTaskCompleted(ctx context.Context, task *domain.Task, userID uuid.UUID) error {
	if task.TaskType != domain.TaskTypePicking || b.PickingRepo == nil {
		return nil
	}
	var payload pickingTaskPayload
	if err := json.Unmarshal(task.ExtensionData, &payload); err != nil || payload.PickingID == "" || payload.PickingDetailID == "" {
		return nil
	}
	pickingID, err := uuid.Parse(payload.PickingID)
	if err != nil {
		return nil
	}
	detailID, err := uuid.Parse(payload.PickingDetailID)
	if err != nil {
		return nil
	}
	picking, err := b.PickingRepo.FindByID(ctx, pickingID)
	if err != nil {
		return fmt.Errorf("find picking for task completion: %w", err)
	}

	now := time.Now().UTC()
	if picking.StartedAt == nil {
		picking.StartedAt = &now
	}
	if picking.AssignedTo == nil {
		picking.AssignedTo = &userID
	}

	var syncedDetail *wms_domain.PickingDetail
	for i := range picking.Details {
		if picking.Details[i].ID == detailID {
			syncedDetail = &picking.Details[i]
			break
		}
	}
	if syncedDetail == nil {
		return nil
	}

	if syncedDetail.LineStatus == wms_domain.PickingLineShortPick && syncedDetail.ConfirmedQty < syncedDetail.PickedQty {
		return apperr.ErrConflict("pick line still has short quantity; confirm the remaining pick before completing the task")
	}

	if !resolvedPickLine(syncedDetail.LineStatus) {
		syncedDetail.ConfirmedQty = syncedDetail.PickedQty
		syncedDetail.ShortQty = 0
		syncedDetail.PickedBy = &userID
		syncedDetail.PickedAt = &now
		syncedDetail.ConfirmedAt = &now
		syncedDetail.LineStatus = wms_domain.PickingLinePicked
		_ = b.emitOutboxEvent(ctx, task.TenantID, syncedDetail.ID, "PickingDetail", "PickLineConfirmed", map[string]any{
			"picking_id":    picking.ID.String(),
			"detail_id":     syncedDetail.ID.String(),
			"confirmed_qty": syncedDetail.ConfirmedQty,
			"task_id":       task.ID.String(),
			"source":        "task_completion",
		})
	}

	status, totalPicked, totalShort, allResolved := aggregateTaskPicking(picking)
	picking.PickingStatus = status
	picking.PickedQty = totalPicked
	picking.ShortQty = totalShort
	if allResolved {
		picking.PickedBy = &userID
		picking.PickedAt = &now
		if picking.CompletedAt == nil {
			picking.CompletedAt = &now
		}
	}
	if err := b.PickingRepo.Update(ctx, picking); err != nil {
		return fmt.Errorf("sync picking completion from task: %w", err)
	}
	if allResolved && b.OutboundRepo != nil {
		return b.syncOutboundFromPicking(ctx, picking, status)
	}
	return nil
}

func (b *BaseTaskOrchestration) syncOutboundFromPicking(ctx context.Context, picking *wms_domain.Picking, status wms_domain.PickingStatus) error {
	confirmedByOutboundDetail := make(map[uuid.UUID]float64, len(picking.Details))
	shortByOutboundDetail := make(map[uuid.UUID]float64, len(picking.Details))
	for _, d := range picking.Details {
		confirmedByOutboundDetail[d.OutboundDetailID] = d.ConfirmedQty
		shortByOutboundDetail[d.OutboundDetailID] = d.ShortQty
	}
	updatedHeaders := make(map[uuid.UUID]bool)
	for outboundDetailID := range confirmedByOutboundDetail {
		header, err := b.OutboundRepo.FindHeaderByDetailID(ctx, picking.TenantID, outboundDetailID)
		if err != nil {
			b.Log.Warn("outbound header not found on task picking sync", zap.Error(err), zap.String("outbound_detail_id", outboundDetailID.String()))
			continue
		}
		if updatedHeaders[header.ID] {
			continue
		}
		for _, d := range header.Details {
			confirmedQty, ok := confirmedByOutboundDetail[d.ID]
			if !ok {
				continue
			}
			shortQty := shortByOutboundDetail[d.ID]
			d.PickedQty = confirmedQty
			if shortQty > 0 {
				d.LineStatus = wms_domain.OutboundLinePartial
			} else {
				d.LineStatus = wms_domain.OutboundLinePicked
			}
			if err := b.OutboundRepo.UpdateDetail(ctx, &d); err != nil {
				return fmt.Errorf("update outbound detail from picking task: %w", err)
			}
		}
		header.OutboundStatus = outboundStatusFromTaskPicking(status)
		if err := b.OutboundRepo.UpdateHeader(ctx, header); err != nil {
			return fmt.Errorf("update outbound header from picking task: %w", err)
		}
		updatedHeaders[header.ID] = true
	}
	eventType := "PickingCompleted"
	if status == wms_domain.PickingStatusPartiallyPicked {
		eventType = "PickingPartiallyCompleted"
	}
	_ = b.emitOutboxEvent(ctx, picking.TenantID, picking.ID, "Picking", eventType, map[string]any{
		"picking_id":   picking.ID.String(),
		"picking_no":   picking.PickingNo,
		"total_picked": picking.PickedQty,
		"total_short":  picking.ShortQty,
	})
	return nil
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

		if err := uc.emitOutboxEvent(txCtx, input.TenantID, task.ID, "Task", "TaskAssigned", map[string]any{
			"task_id": task.ID, "user_id": input.UserID, "task_type": task.TaskType,
		}); err != nil {
			return err
		}
		return uc.emitOutboxEvent(txCtx, input.TenantID, task.ID, "Task", "TaskClaimed", map[string]any{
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
		if err := uc.syncPickingTaskStarted(txCtx, task, input.UserID); err != nil {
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
		if err := uc.syncPickingTaskCompleted(txCtx, task, input.UserID); err != nil {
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
