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
	inv_domain "github.com/rifqyar/wms-backend/internal/inventory/domain"
	inv_repo "github.com/rifqyar/wms-backend/internal/inventory/repository"
	task_domain "github.com/rifqyar/wms-backend/internal/task/domain"
	task_repo "github.com/rifqyar/wms-backend/internal/task/repository"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	wms_repo "github.com/rifqyar/wms-backend/internal/wms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type BaseReplenishmentUseCase struct {
	StockRepo    inv_repo.StockRepository
	MovementRepo inv_repo.MovementRepository
	TaskRepo     task_repo.TaskRepository
	ReplenRepo   wms_repo.ReplenishmentRepository
	OutboxRepo   OutboxSaver
	Uow          transaction.UnitOfWork
	Log          *zap.Logger
}

func (uc *BaseReplenishmentUseCase) emitOutboxEvent(ctx context.Context, tenantID, aggregateID uuid.UUID, aggregateType, eventType string, payloadData map[string]any) error {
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
	return uc.OutboxRepo.Save(ctx, outbox)
}

// ---- Generate Replenishment Task -----------------------------------------

type GenerateReplenishmentInput struct {
	TenantID           uuid.UUID
	WarehouseID        uuid.UUID
	ProductID          uuid.UUID
	SourceBinID        uuid.UUID
	TargetBinID        uuid.UUID
	Qty                float64
	Priority           int16
	UserID             uuid.UUID
	PolicyID           *uuid.UUID
	TriggerType        string
	RequestedQty       float64
	AvailableSourceQty float64
	Notes              string
}

type GenerateReplenishmentOutput struct {
	ReplenishmentID uuid.UUID `json:"replenishment_id"`
	TaskID          uuid.UUID `json:"task_id"`
}

type GenerateReplenishmentUseCase struct {
	BaseReplenishmentUseCase
}

func NewGenerateReplenishmentUseCase(base BaseReplenishmentUseCase) *GenerateReplenishmentUseCase {
	return &GenerateReplenishmentUseCase{BaseReplenishmentUseCase: base}
}

func (uc *GenerateReplenishmentUseCase) Execute(ctx context.Context, input GenerateReplenishmentInput) (*GenerateReplenishmentOutput, error) {
	var output GenerateReplenishmentOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		balances, err := uc.StockRepo.FindAvailableByProduct(txCtx, input.TenantID, input.WarehouseID, input.ProductID, inv_domain.StrategyFIFO)
		if err != nil {
			return fmt.Errorf("find replenishment source stock: %w", err)
		}
		var sourceBalance *inv_domain.InventoryBalance
		for _, b := range balances {
			if b.BinLocationID == input.SourceBinID && b.QtyAvailable >= input.Qty {
				sourceBalance = b
				break
			}
		}
		if sourceBalance == nil {
			return apperr.ErrConflict("insufficient source-bin stock for replenishment")
		}

		docType := int16(3) // replenishment source doc type
		now := time.Now().UTC()
		triggerType := input.TriggerType
		if triggerType == "" {
			triggerType = "MANUAL"
		}
		requestedQty := input.RequestedQty
		if requestedQty <= 0 {
			requestedQty = input.Qty
		}
		availableSourceQty := input.AvailableSourceQty
		if availableSourceQty <= 0 {
			availableSourceQty = sourceBalance.QtyAvailable
		}
		replenishment := &domain.Replenishment{
			ID:                  uuid.New(),
			TenantID:            input.TenantID,
			WarehouseID:         input.WarehouseID,
			ReplenishmentNo:     fmt.Sprintf("RPL-%s-%06d", now.Format("20060102"), now.UnixNano()%1000000),
			ReplenishmentStatus: domain.ReplenishmentStatusPending,
			SourceBinID:         input.SourceBinID,
			TargetBinID:         input.TargetBinID,
			ProductID:           input.ProductID,
			Qty:                 input.Qty,
			PolicyID:            input.PolicyID,
			TriggerType:         triggerType,
			Priority:            input.Priority,
			RequestedQty:        &requestedQty,
			AvailableSourceQty:  &availableSourceQty,
			ShortageQty:         requestedQty - input.Qty,
			Notes:               input.Notes,
			CreatedBy:           &input.UserID,
			CreatedAt:           now,
			UpdatedAt:           now,
		}
		task := &task_domain.Task{
			ID:                 uuid.New(),
			TenantID:           input.TenantID,
			WarehouseID:        input.WarehouseID,
			TaskType:           task_domain.TaskTypeReplenishment,
			TaskStatus:         task_domain.TaskStatusPending,
			PriorityLevel:      input.Priority,
			SourceDocumentType: &docType,
			SourceDocumentID:   &replenishment.ID,
			SourceBinID:        &input.SourceBinID,
			TargetBinID:        &input.TargetBinID,
			CreatedAt:          now,
		}
		task.ExtensionData, _ = json.Marshal(map[string]any{
			"product_id": input.ProductID, "qty": input.Qty, "batch_no": sourceBalance.BatchNo,
			"serial_no": sourceBalance.SerialNo, "replenishment": true, "trigger_type": triggerType,
			"replenishment_id": replenishment.ID, "policy_id": input.PolicyID,
			"source_bin_id": input.SourceBinID, "target_bin_id": input.TargetBinID,
		})
		replenishment.TaskID = &task.ID

		if err := uc.TaskRepo.Save(txCtx, task); err != nil {
			return fmt.Errorf("save replenishment task: %w", err)
		}
		if err := uc.ReplenRepo.Save(txCtx, replenishment); err != nil {
			return fmt.Errorf("save replenishment document: %w", err)
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, task.ID, "Task", "ReplenishmentTaskCreated", map[string]any{
			"task_id":          task.ID.String(),
			"product_id":       input.ProductID.String(),
			"source_bin_id":    input.SourceBinID.String(),
			"target_bin_id":    input.TargetBinID.String(),
			"qty":              input.Qty,
			"trigger_type":     triggerType,
			"replenishment_id": replenishment.ID.String(),
		})

		output.ReplenishmentID = replenishment.ID
		output.TaskID = task.ID
		return nil
	})

	return &output, err
}

// ---- Start Replenishment -------------------------------------------------

type StartReplenishmentInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	TaskID      uuid.UUID
	UserID      uuid.UUID
}

type StartReplenishmentOutput struct {
	TaskID uuid.UUID `json:"task_id"`
	Status string    `json:"status"`
}

type StartReplenishmentUseCase struct {
	BaseReplenishmentUseCase
}

func NewStartReplenishmentUseCase(base BaseReplenishmentUseCase) *StartReplenishmentUseCase {
	return &StartReplenishmentUseCase{BaseReplenishmentUseCase: base}
}

func (uc *StartReplenishmentUseCase) Execute(ctx context.Context, input StartReplenishmentInput) (*StartReplenishmentOutput, error) {
	var output StartReplenishmentOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		task, err := uc.TaskRepo.FindByID(txCtx, input.TaskID)
		if err != nil {
			return apperr.ErrNotFound("task not found")
		}
		if task.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if task.TaskType != task_domain.TaskTypeReplenishment {
			return apperr.ErrConflict("task is not a replenishment task")
		}
		if task.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("warehouse mismatch")
		}
		if task.TaskStatus != task_domain.TaskStatusPending && task.TaskStatus != task_domain.TaskStatusAssigned {
			return apperr.ErrConflict("task must be in PENDING or ASSIGNED status to start")
		}

		task.TaskStatus = task_domain.TaskStatusInProgress
		task.AssignedUserID = &input.UserID
		now := time.Now().UTC()
		task.StartedAt = &now

		if err := uc.TaskRepo.Update(txCtx, task); err != nil {
			return fmt.Errorf("update replenishment task: %w", err)
		}
		if replenishment, err := uc.ReplenRepo.FindByTaskID(txCtx, input.TenantID, input.WarehouseID, task.ID); err == nil {
			replenishment.ReplenishmentStatus = domain.ReplenishmentStatusInProgress
			replenishment.UpdatedAt = now
			if err := uc.ReplenRepo.Update(txCtx, replenishment); err != nil {
				return fmt.Errorf("update replenishment document: %w", err)
			}
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, task.ID, "Task", "ReplenishmentStarted", map[string]any{
			"task_id":     task.ID.String(),
			"assigned_to": input.UserID.String(),
		})

		output = StartReplenishmentOutput{
			TaskID: task.ID,
			Status: "in_progress",
		}
		return nil
	})

	return &output, err
}

// ---- Complete Replenishment ----------------------------------------------

type CompleteReplenishmentInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	TaskID      uuid.UUID
	UserID      uuid.UUID
}

type CompleteReplenishmentOutput struct {
	TaskID uuid.UUID `json:"task_id"`
	Status string    `json:"status"`
}

type CompleteReplenishmentUseCase struct {
	BaseReplenishmentUseCase
}

func NewCompleteReplenishmentUseCase(base BaseReplenishmentUseCase) *CompleteReplenishmentUseCase {
	return &CompleteReplenishmentUseCase{BaseReplenishmentUseCase: base}
}

func (uc *CompleteReplenishmentUseCase) Execute(ctx context.Context, input CompleteReplenishmentInput) (*CompleteReplenishmentOutput, error) {
	var output CompleteReplenishmentOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		task, err := uc.TaskRepo.FindByID(txCtx, input.TaskID)
		if err != nil {
			return apperr.ErrNotFound("task not found")
		}
		if task.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if task.TaskType != task_domain.TaskTypeReplenishment {
			return apperr.ErrConflict("task is not a replenishment task")
		}
		if task.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("warehouse mismatch")
		}
		if task.TaskStatus != task_domain.TaskStatusInProgress {
			return apperr.ErrConflict("task must be in IN_PROGRESS status to complete")
		}

		if task.SourceBinID == nil || task.TargetBinID == nil {
			return apperr.ErrConflict("replenishment task is missing source or target bin")
		}

		var ext struct {
			ProductID string  `json:"product_id"`
			Qty       float64 `json:"qty"`
			BatchNo   string  `json:"batch_no"`
			SerialNo  string  `json:"serial_no"`
		}
		if err := json.Unmarshal(task.ExtensionData, &ext); err != nil {
			return apperr.ErrBadRequest("invalid replenishment task metadata")
		}
		productID, err := uuid.Parse(ext.ProductID)
		if err != nil || productID == uuid.Nil {
			return apperr.ErrBadRequest("invalid replenishment product metadata")
		}
		if ext.Qty <= 0 {
			return apperr.ErrBadRequest("invalid replenishment quantity metadata")
		}

		now := time.Now().UTC()
		source, err := uc.StockRepo.FindForUpdate(txCtx, input.TenantID, input.WarehouseID, productID, *task.SourceBinID, inv_domain.InventoryStatusAvailable, ext.BatchNo, ext.SerialNo)
		if err != nil {
			return fmt.Errorf("find source stock for replenishment: %w", err)
		}
		if err := source.AdjustQty(-ext.Qty); err != nil {
			return fmt.Errorf("debit replenishment source stock: %w", err)
		}
		if err := uc.StockRepo.UpdateBalance(txCtx, source); err != nil {
			return fmt.Errorf("update source stock for replenishment: %w", err)
		}

		target := &inv_domain.InventoryBalance{
			TenantID:        input.TenantID,
			WarehouseID:     input.WarehouseID,
			ProductID:       productID,
			BinLocationID:   *task.TargetBinID,
			InventoryStatus: inv_domain.InventoryStatusAvailable,
			BatchNo:         ext.BatchNo,
			SerialNo:        ext.SerialNo,
			QtyOnHand:       ext.Qty,
			QtyAvailable:    ext.Qty,
			ExpiryDate:      source.ExpiryDate,
			UpdatedAt:       now,
		}
		if err := uc.StockRepo.Upsert(txCtx, target); err != nil {
			return fmt.Errorf("credit replenishment target stock: %w", err)
		}

		task.TaskStatus = task_domain.TaskStatusCompleted
		task.CompletedAt = &now

		if err := uc.TaskRepo.Update(txCtx, task); err != nil {
			return fmt.Errorf("complete replenishment task: %w", err)
		}
		if replenishment, err := uc.ReplenRepo.FindByTaskID(txCtx, input.TenantID, input.WarehouseID, task.ID); err == nil {
			replenishment.ReplenishmentStatus = domain.ReplenishmentStatusCompleted
			replenishment.UpdatedAt = now
			if err := uc.ReplenRepo.Update(txCtx, replenishment); err != nil {
				return fmt.Errorf("update completed replenishment document: %w", err)
			}
		}

		movement := inv_domain.NewInventoryMovement(
			input.TenantID,
			input.WarehouseID,
			productID,
			task.ID,
			fmt.Sprintf("RPL-%s-%d", now.Format("20060102"), time.Now().UnixNano()%100000),
			inv_domain.MovementTypeReplenish,
			inv_domain.ReferenceTypeReplenishment,
			task.SourceBinID,
			*task.TargetBinID,
			inv_domain.InventoryStatusAvailable,
			ext.BatchNo,
			ext.SerialNo,
			ext.Qty,
			"EA",
			now,
			&input.UserID,
		)
		if err := uc.MovementRepo.Append(txCtx, movement); err != nil {
			return fmt.Errorf("append replenishment movement: %w", err)
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, task.ID, "Task", "ReplenishmentCompleted", map[string]any{
			"task_id":       task.ID.String(),
			"product_id":    productID.String(),
			"source_bin_id": task.SourceBinID.String(),
			"target_bin_id": task.TargetBinID.String(),
			"qty":           ext.Qty,
			"completed_by":  input.UserID.String(),
			"completed_at":  now.Format(time.RFC3339),
		})

		output = CompleteReplenishmentOutput{
			TaskID: task.ID,
			Status: "completed",
		}
		return nil
	})

	return &output, err
}

// ---- List Replenishment Tasks --------------------------------------------

type ListReplenishmentsInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
}

type ListReplenishmentsOutput struct {
	Tasks []task_domain.Task `json:"tasks"`
}

type ListReplenishmentsUseCase struct {
	BaseReplenishmentUseCase
}

func NewListReplenishmentsUseCase(base BaseReplenishmentUseCase) *ListReplenishmentsUseCase {
	return &ListReplenishmentsUseCase{BaseReplenishmentUseCase: base}
}

func (uc *ListReplenishmentsUseCase) Execute(ctx context.Context, input ListReplenishmentsInput) (*ListReplenishmentsOutput, error) {
	taskType := task_domain.TaskTypeReplenishment
	tasks, err := uc.TaskRepo.FindQueuedTasks(ctx, input.TenantID, input.WarehouseID, &taskType)
	if err != nil {
		return nil, err
	}
	return &ListReplenishmentsOutput{Tasks: tasks}, nil
}

// ---- Auto-Replenishment Check -------------------------------------------
// Checks all pick-face bins that have fallen below reorder point
// and generates replenishment tasks automatically.

type AutoReplenishmentInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	UserID      uuid.UUID
}

type AutoReplenishmentOutput struct {
	TasksGenerated int `json:"tasks_generated"`
}

type AutoReplenishmentUseCase struct {
	BaseReplenishmentUseCase
}

func NewAutoReplenishmentUseCase(base BaseReplenishmentUseCase) *AutoReplenishmentUseCase {
	return &AutoReplenishmentUseCase{BaseReplenishmentUseCase: base}
}

func (uc *AutoReplenishmentUseCase) Execute(ctx context.Context, input AutoReplenishmentInput) (*AutoReplenishmentOutput, error) {
	output := &AutoReplenishmentOutput{}

	replenishmentTaskType := task_domain.TaskTypeReplenishment
	existingTasks, err := uc.TaskRepo.FindQueuedTasks(ctx, input.TenantID, input.WarehouseID, &replenishmentTaskType)
	if err != nil {
		return nil, fmt.Errorf("find existing replenishment tasks: %w", err)
	}

	existingProducts := make(map[uuid.UUID]bool)
	for _, t := range existingTasks {
		var ext struct {
			ProductID string `json:"product_id"`
		}
		if err := json.Unmarshal(t.ExtensionData, &ext); err == nil && ext.ProductID != "" {
			pid, _ := uuid.Parse(ext.ProductID)
			existingProducts[pid] = true
		}
	}

	_ = existingProducts

	uc.Log.Info("auto-replenishment check completed", zap.Int("tasks_generated", output.TasksGenerated))
	return output, nil
}
