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
	"github.com/rifqyar/wms-backend/internal/wms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type BasePutawayUseCase struct {
	InboundRepo   repository.InboundRepository
	ReceivingRepo repository.ReceivingRepository
	PutawayRepo   repository.PutawayRepository
	MovementRepo  inv_repo.MovementRepository
	TaskRepo      task_repo.TaskRepository
	ProductLookup ProductLookup
	OutboxRepo    OutboxSaver
	RuleEngine    PutawayRuleEngine
	Uow           transaction.UnitOfWork
	Log           *zap.Logger
}

func (uc *BasePutawayUseCase) emitOutboxEvent(ctx context.Context, tenantID, aggregateID uuid.UUID, aggregateType, eventType string, payloadData map[string]any) error {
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

// ==============================================================================
// Generate Putaway (POST /api/v1/wms/inbounds/:id/putaway/generate)
// ==============================================================================

type GeneratePutawayInput struct {
	TenantID        uuid.UUID
	WarehouseID     uuid.UUID
	InboundHeaderID uuid.UUID
	CreatedBy       *uuid.UUID
}

type GeneratePutawayOutput struct {
	PutawayID uuid.UUID
	PutawayNo string
}

type GeneratePutawayUseCase struct {
	BasePutawayUseCase
}

func NewGeneratePutawayUseCase(base BasePutawayUseCase) *GeneratePutawayUseCase {
	return &GeneratePutawayUseCase{base}
}

func isPutawayExecutionTask(t *task_domain.Task) bool {
	if t == nil || t.TaskType != task_domain.TaskTypePutaway {
		return false
	}
	var ext struct {
		PutawayDetailID uuid.UUID `json:"putaway_detail_id"`
	}
	return json.Unmarshal(t.ExtensionData, &ext) == nil && ext.PutawayDetailID != uuid.Nil
}

func isClosedTaskStatus(status task_domain.TaskStatus) bool {
	return status == task_domain.TaskStatusCancelled || status == task_domain.TaskStatusFailed
}

func (uc *GeneratePutawayUseCase) Execute(ctx context.Context, input GeneratePutawayInput) (*GeneratePutawayOutput, error) {
	var out *GeneratePutawayOutput
	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		inbound, err := uc.InboundRepo.FindByID(txCtx, input.TenantID, input.WarehouseID, input.InboundHeaderID)
		if err != nil {
			return err
		}

		if inbound.InboundStatus != domain.InboundStatusReceiving && inbound.InboundStatus != domain.InboundStatusQC && inbound.InboundStatus != domain.InboundStatusPutaway {
			return apperr.ErrConflict("Inbound status is not valid for putaway: " + inbound.InboundStatus.String())
		}

		docType := int16(1) // Inbound
		existingTasks, err := uc.TaskRepo.FindBySourceDocument(txCtx, input.TenantID, input.InboundHeaderID, docType)
		if err != nil {
			return err
		}
		for _, existingTask := range existingTasks {
			if isPutawayExecutionTask(existingTask) && !isClosedTaskStatus(existingTask.TaskStatus) {
				return apperr.ErrConflict("Putaway has already been generated for this inbound")
			}
		}

		// Find completed receiving doc for this inbound
		rcv, err := uc.ReceivingRepo.FindByInboundID(txCtx, input.TenantID, input.WarehouseID, input.InboundHeaderID)
		if err != nil {
			return apperr.ErrConflict("No receiving document found for this inbound")
		}

		now := time.Now().UTC()
		count, err := uc.PutawayRepo.CountByTenantAndDate(txCtx, input.TenantID, now)
		if err != nil {
			return apperr.ErrInternal("failed to generate putaway number").WithCause(err)
		}

		ptwNo := domain.NewPutawayNo(count + 1)
		ptw := &domain.Putaway{
			ID:            uuid.New(),
			TenantID:      input.TenantID,
			WarehouseID:   input.WarehouseID,
			PutawayNo:     ptwNo,
			PutawayStatus: domain.PutawayStatusPending,
			CreatedBy:     input.CreatedBy,
			CreatedAt:     now,
			Details:       make([]domain.PutawayDetail, 0),
		}

		type aggregatedPutawayLine struct {
			ProductID       uuid.UUID
			InboundDetailID uuid.UUID
			SourceBinID     uuid.UUID
			BatchNo         string
			SerialNo        string
			TotalQty        float64
		}
		aggMap := make(map[uuid.UUID]*aggregatedPutawayLine)
		for _, d := range rcv.Details {
			key := d.InboundDetailID
			acceptedQty := d.ReceivedQty - d.DamagedQty - d.RejectedQty
			if acceptedQty <= 0 {
				continue
			}
			if existing, ok := aggMap[key]; ok {
				existing.TotalQty += acceptedQty
			} else {
				sourceBin := uuid.Nil
				if d.SourceBinID != nil {
					sourceBin = *d.SourceBinID
				}
				aggMap[key] = &aggregatedPutawayLine{
					ProductID:       d.ProductID,
					InboundDetailID: d.InboundDetailID,
					SourceBinID:     sourceBin,
					BatchNo:         d.BatchNo,
					SerialNo:        d.SerialNo,
					TotalQty:        acceptedQty,
				}
			}
		}

		// Map Inbound Details by ID to access CrossDockQty
		inboundDetailMap := make(map[uuid.UUID]*domain.InboundDetail)
		for i := range inbound.Details {
			inboundDetailMap[inbound.Details[i].ID] = &inbound.Details[i]
		}

		for _, agg := range aggMap {
			putawayQty := agg.TotalQty
			if id, ok := inboundDetailMap[agg.InboundDetailID]; ok {
				if id.CrossDockQty > 0 {
					putawayQty -= id.CrossDockQty
					if putawayQty < 0 {
						id.CrossDockQty = -putawayQty
						putawayQty = 0
					} else {
						id.CrossDockQty = 0
					}
				}
			}

			if putawayQty > 0 {
				targetBin, err := uc.RuleEngine.SuggestBin(txCtx, input.TenantID, input.WarehouseID, agg.ProductID, putawayQty, nil)
				if err != nil {
					targetBin = nil
				}

				var targetBinID uuid.UUID
				if targetBin != nil {
					targetBinID = targetBin.ID
				}

				ptwDetail := domain.PutawayDetail{
					ID:            uuid.New(),
					TenantID:      input.TenantID,
					PutawayID:     ptw.ID,
					ProductID:     agg.ProductID,
					SourceBinID:   agg.SourceBinID,
					TargetBinID:   targetBinID,
					Qty:           putawayQty,
					BatchNo:       agg.BatchNo,
					SerialNo:      agg.SerialNo,
					PutawayStatus: domain.PutawayStatusPending,
				}
				ptw.Details = append(ptw.Details, ptwDetail)

				task := &task_domain.Task{
					ID:                 uuid.New(),
					TenantID:           input.TenantID,
					WarehouseID:        input.WarehouseID,
					TaskType:           task_domain.TaskTypePutaway,
					TaskStatus:         task_domain.TaskStatusPending,
					SourceDocumentType: &docType,
					SourceDocumentID:   &inbound.ID,
					SourceBinID:        &agg.SourceBinID,
				}
				if targetBin != nil {
					task.TargetBinID = &targetBin.ID
				}
				task.ExtensionData = []byte(fmt.Sprintf(`{"putaway_detail_id": "%s", "product_id": "%s", "qty": %f}`, ptwDetail.ID, agg.ProductID, putawayQty))

				if err := uc.TaskRepo.Save(txCtx, task); err != nil {
					return err
				}
			}
		}

		if len(ptw.Details) == 0 {
			return apperr.ErrConflict("No received quantities to putaway (may be fully cross-docked).")
		}

		if err := uc.PutawayRepo.Save(txCtx, ptw); err != nil {
			return err
		}

		// Ensure Inbound is marked as Putaway
		if inbound.InboundStatus != domain.InboundStatusPutaway {
			if err := uc.InboundRepo.UpdateStatus(txCtx, input.TenantID, input.WarehouseID, inbound.ID, domain.InboundStatusPutaway); err != nil {
				return err
			}
		}

		// Emit Event
		_ = uc.emitOutboxEvent(txCtx, input.TenantID, ptw.ID, "Putaway", "PutawayGenerated", map[string]any{
			"putaway_id": ptw.ID, "putaway_no": ptw.PutawayNo, "inbound_id": inbound.ID,
		})

		out = &GeneratePutawayOutput{PutawayID: ptw.ID, PutawayNo: ptwNo}
		return nil
	})

	return out, err
}

// ==============================================================================
// Start Putaway (POST /api/v1/wms/putaway/tasks/:id/start)
// ==============================================================================

type StartPutawayInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	TaskID      uuid.UUID
	UserID      uuid.UUID
}

type StartPutawayUseCase struct {
	BasePutawayUseCase
}

func NewStartPutawayUseCase(base BasePutawayUseCase) *StartPutawayUseCase {
	return &StartPutawayUseCase{base}
}

func (uc *StartPutawayUseCase) Execute(ctx context.Context, input StartPutawayInput) error {
	return uc.Uow.Do(ctx, func(txCtx context.Context) error {
		task, err := uc.TaskRepo.FindByID(txCtx, input.TaskID)
		if err != nil {
			return err
		}

		if task.TenantID != input.TenantID || task.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("task does not belong to this warehouse")
		}
		if !isPutawayExecutionTask(task) {
			return apperr.ErrConflict("Task is not a putaway execution task")
		}

		if task.TaskStatus == task_domain.TaskStatusInProgress {
			if task.AssignedUserID != nil && *task.AssignedUserID == input.UserID {
				return nil
			}
			return apperr.ErrConflict("Task is already in progress")
		}
		if task.TaskStatus != task_domain.TaskStatusPending && task.TaskStatus != task_domain.TaskStatusAssigned {
			return apperr.ErrConflict("Task must be pending or assigned before putaway start")
		}
		if task.TaskStatus == task_domain.TaskStatusAssigned && (task.AssignedUserID == nil || *task.AssignedUserID != input.UserID) {
			return apperr.ErrForbidden("task is assigned to another user")
		}

		// Update Task
		oldStatus := task.TaskStatus
		task.AssignedUserID = &input.UserID
		task.Start()
		if err := uc.TaskRepo.Update(txCtx, task); err != nil {
			return err
		}
		if oldStatus == task_domain.TaskStatusPending {
			if err := uc.TaskRepo.SaveAssignment(txCtx, &task_domain.TaskAssignment{
				ID:             uuid.New(),
				TaskID:         task.ID,
				AssignedUserID: input.UserID,
				AssignedAt:     time.Now().UTC(),
			}); err != nil {
				return err
			}
		}

		// Emit Event
		return uc.emitOutboxEvent(txCtx, input.TenantID, task.ID, "Task", "PutawayStarted", map[string]any{
			"task_id": task.ID, "user_id": input.UserID,
		})
	})
}

// ==============================================================================
// Confirm Putaway (POST /api/v1/wms/putaway/tasks/:id/confirm)
// ==============================================================================

type ConfirmPutawayInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	TaskID      uuid.UUID
	TargetBinID uuid.UUID
	UserID      uuid.UUID
}

type ConfirmPutawayUseCase struct {
	BasePutawayUseCase
}

func NewConfirmPutawayUseCase(base BasePutawayUseCase) *ConfirmPutawayUseCase {
	return &ConfirmPutawayUseCase{base}
}

func (uc *ConfirmPutawayUseCase) Execute(ctx context.Context, input ConfirmPutawayInput) error {
	return uc.Uow.Do(ctx, func(txCtx context.Context) error {
		task, err := uc.TaskRepo.FindByID(txCtx, input.TaskID)
		if err != nil {
			return err
		}

		if task.TaskStatus != task_domain.TaskStatusInProgress {
			return apperr.ErrConflict("Task is not in progress")
		}
		if task.TenantID != input.TenantID || task.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("task does not belong to this warehouse")
		}
		if !isPutawayExecutionTask(task) {
			return apperr.ErrConflict("Task is not a putaway execution task")
		}
		if task.AssignedUserID == nil || *task.AssignedUserID != input.UserID {
			return apperr.ErrForbidden("task is not assigned to this user")
		}
		if task.SourceDocumentID == nil {
			return apperr.ErrConflict("Putaway task has no source inbound")
		}
		if task.SourceBinID == nil {
			return apperr.ErrConflict("Putaway task has no source bin")
		}

		// Parse Task Extension for Putaway Detail Info
		var ext struct {
			PutawayDetailID uuid.UUID `json:"putaway_detail_id"`
			ProductID       uuid.UUID `json:"product_id"`
			Qty             float64   `json:"qty"`
		}
		if err := json.Unmarshal(task.ExtensionData, &ext); err != nil {
			return err
		}
		if ext.PutawayDetailID == uuid.Nil || ext.ProductID == uuid.Nil || ext.Qty <= 0 {
			return apperr.ErrConflict("Putaway task payload is incomplete")
		}

		now := time.Now().UTC()
		uom := resolveProductUOM(txCtx, uc.ProductLookup, uc.Log, input.TenantID, ext.ProductID)

		// Generate Inventory Movements (CQRS Ledger instead of direct Upsert!)
		// 1. OUT from Dock Bin
		movOut := inv_domain.NewInventoryMovement(
			input.TenantID, input.WarehouseID, ext.ProductID, *task.SourceDocumentID,
			fmt.Sprintf("MOV-PTW-OUT-%d", now.UnixNano()),
			inv_domain.MovementTypeTransfer, inv_domain.ReferenceTypePutaway,
			task.SourceBinID, uuid.Nil, inv_domain.InventoryStatusAvailable, "", "", -ext.Qty, uom, now, &input.UserID,
		)
		if err := uc.MovementRepo.Append(txCtx, movOut); err != nil {
			return err
		}
		_ = uc.emitOutboxEvent(txCtx, input.TenantID, movOut.ID, "InventoryMovement", "InventoryMovementCreated", map[string]any{
			"tenant_id": input.TenantID, "warehouse_id": input.WarehouseID, "product_id": ext.ProductID,
			"bin_location_id": task.SourceBinID, "inventory_status": inv_domain.InventoryStatusAvailable, "qty": -ext.Qty,
		})

		// 2. IN to Target Bin (Scanner Validation applied here)
		movIn := inv_domain.NewInventoryMovement(
			input.TenantID, input.WarehouseID, ext.ProductID, *task.SourceDocumentID,
			fmt.Sprintf("MOV-PTW-IN-%d", now.UnixNano()),
			inv_domain.MovementTypeTransfer, inv_domain.ReferenceTypePutaway,
			nil, input.TargetBinID, inv_domain.InventoryStatusAvailable, "", "", ext.Qty, uom, now, &input.UserID,
		)
		if err := uc.MovementRepo.Append(txCtx, movIn); err != nil {
			return err
		}
		_ = uc.emitOutboxEvent(txCtx, input.TenantID, movIn.ID, "InventoryMovement", "InventoryMovementCreated", map[string]any{
			"tenant_id": input.TenantID, "warehouse_id": input.WarehouseID, "product_id": ext.ProductID,
			"bin_location_id": input.TargetBinID, "inventory_status": inv_domain.InventoryStatusAvailable, "qty": ext.Qty,
		})

		// Update Putaway Detail Status
		if err := uc.PutawayRepo.UpdateDetailStatus(txCtx, input.TenantID, ext.PutawayDetailID, domain.PutawayStatusCompleted); err != nil {
			return err
		}

		// Update Task Status
		task.TaskStatus = task_domain.TaskStatusCompleted
		task.TargetBinID = &input.TargetBinID // Override with actual scanned bin
		if err := uc.TaskRepo.Update(txCtx, task); err != nil {
			return err
		}

		// Update Inbound Status after all putaway execution tasks for this inbound are complete.
		docType := int16(1)
		sourceTasks, err := uc.TaskRepo.FindBySourceDocument(txCtx, input.TenantID, *task.SourceDocumentID, docType)
		if err != nil {
			return err
		}
		allPutawayDone := true
		for _, sourceTask := range sourceTasks {
			if isPutawayExecutionTask(sourceTask) && sourceTask.TaskStatus != task_domain.TaskStatusCompleted {
				allPutawayDone = false
				break
			}
		}
		if allPutawayDone {
			if err := uc.InboundRepo.UpdateStatus(txCtx, input.TenantID, input.WarehouseID, *task.SourceDocumentID, domain.InboundStatusCompleted); err != nil {
				return err
			}
			_ = uc.emitOutboxEvent(txCtx, input.TenantID, *task.SourceDocumentID, "Inbound", "InboundCompleted", map[string]any{
				"inbound_id": *task.SourceDocumentID,
			})
		}

		// Emit Completed Event
		return uc.emitOutboxEvent(txCtx, input.TenantID, task.ID, "Task", "PutawayCompleted", map[string]any{
			"task_id": task.ID, "user_id": input.UserID, "target_bin_id": input.TargetBinID,
		})
	})
}

// ==============================================================================
// List Putaway Tasks (GET /api/v1/wms/putaway/tasks)
// ==============================================================================

type ListPutawayTasksUseCase struct {
	BasePutawayUseCase
}

func NewListPutawayTasksUseCase(base BasePutawayUseCase) *ListPutawayTasksUseCase {
	return &ListPutawayTasksUseCase{base}
}

func (uc *ListPutawayTasksUseCase) Execute(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]task_domain.Task, error) {
	taskType := task_domain.TaskTypePutaway
	tasks, err := uc.TaskRepo.FindQueuedTasks(ctx, tenantID, warehouseID, &taskType)
	if err != nil {
		return nil, err
	}

	putawayTasks := make([]task_domain.Task, 0, len(tasks))
	for i := range tasks {
		if isPutawayExecutionTask(&tasks[i]) {
			putawayTasks = append(putawayTasks, tasks[i])
		}
	}
	return putawayTasks, nil
}
