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
	oms_domain "github.com/rifqyar/wms-backend/internal/oms/domain"
	task_domain "github.com/rifqyar/wms-backend/internal/task/domain"
	task_repo "github.com/rifqyar/wms-backend/internal/task/repository"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// DemandQueryService represents the boundary interface to the OMS module.
type DemandQueryService interface {
	FindUrgentDemand(ctx context.Context, tenantID, productID uuid.UUID) (*oms_domain.SalesOrderDetail, error)
}

// ---- Common Dependencies ----
type BaseCrossDockUseCase struct {
	InboundRepo   repository.InboundRepository
	CrossDockRepo repository.CrossDockRepository
	MovementRepo  inv_repo.MovementRepository
	TaskRepo      task_repo.TaskRepository
	OutboxRepo    OutboxSaver
	DemandService DemandQueryService
	Uow           transaction.UnitOfWork
	Log           *zap.Logger
}

func (uc *BaseCrossDockUseCase) emitOutboxEvent(ctx context.Context, tenantID, aggregateID uuid.UUID, aggregateType, eventType string, payloadData map[string]any) error {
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
// EvaluateCrossDockUseCase (POST /api/v1/wms/inbounds/:id/crossdock/evaluate)
// ==============================================================================

type EvaluateCrossDockInput struct {
	TenantID        uuid.UUID
	WarehouseID     uuid.UUID
	InboundHeaderID uuid.UUID
}

type EvaluateCrossDockOutput struct {
	CrossDockTaskIDs []uuid.UUID `json:"crossdock_task_ids"`
}

type EvaluateCrossDockUseCase struct {
	BaseCrossDockUseCase
}

func NewEvaluateCrossDockUseCase(base BaseCrossDockUseCase) *EvaluateCrossDockUseCase {
	return &EvaluateCrossDockUseCase{base}
}

func (uc *EvaluateCrossDockUseCase) Execute(ctx context.Context, input EvaluateCrossDockInput) (*EvaluateCrossDockOutput, error) {
	var output EvaluateCrossDockOutput
	output.CrossDockTaskIDs = make([]uuid.UUID, 0)

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		inbound, err := uc.InboundRepo.FindByID(txCtx, input.TenantID, input.WarehouseID, input.InboundHeaderID)
		if err != nil {
			return err
		}

		if inbound.InboundStatus != domain.InboundStatusReceiving && inbound.InboundStatus != domain.InboundStatusQC {
			return apperr.ErrConflict("Inbound status is not valid for cross-dock evaluation")
		}

		docType := int16(1) // Inbound

		for i := range inbound.Details {
			detail := &inbound.Details[i]
			availableForCrossDock := detail.ReceivedQty - detail.CrossDockQty

			if availableForCrossDock <= 0 {
				continue // Nothing to evaluate for this line
			}

			// Query OMS for urgent demand
			demandLine, err := uc.DemandService.FindUrgentDemand(txCtx, input.TenantID, detail.ProductID)
			if err != nil {
				uc.Log.Error("failed to find demand", zap.Error(err))
				continue
			}

			if demandLine == nil {
				continue // No demand found
			}

			// Calculate how much we can fulfill
			unfulfilledDemand := demandLine.OrderedQty - (demandLine.ShippedQty + demandLine.AllocatedQty)
			divertedQty := availableForCrossDock
			if divertedQty > unfulfilledDemand {
				divertedQty = unfulfilledDemand
			}

			if divertedQty <= 0 {
				continue
			}

			// Create CrossDock Execution tracking
			exec := &domain.CrossDockExecution{
				ID:                 uuid.New(),
				TenantID:           input.TenantID,
				WarehouseID:        input.WarehouseID,
				InboundDetailID:    detail.ID,
				SalesOrderDetailID: demandLine.ID,
				ProductID:          detail.ProductID,
				CrossDockQty:       divertedQty,
				CrossDockStatus:    domain.CrossDockStatusPending,
				CreatedAt:          time.Now().UTC(),
			}

			if err := uc.CrossDockRepo.Save(txCtx, exec); err != nil {
				return err
			}

			// Update Inbound Detail to lock this quantity from standard putaway
			detail.CrossDockQty += divertedQty
			if err := uc.InboundRepo.UpdateDetail(txCtx, detail); err != nil {
				return err
			}

			// Generate Cross-Dock Task
			task := &task_domain.Task{
				ID:                 uuid.New(),
				TenantID:           input.TenantID,
				WarehouseID:        input.WarehouseID,
				TaskType:           task_domain.TaskTypeCrossDock,
				TaskStatus:         task_domain.TaskStatusPending,
				SourceDocumentType: &docType,
				SourceDocumentID:   &inbound.ID,
				PriorityLevel:      1, // Always high priority
			}

			task.ExtensionData = []byte(fmt.Sprintf(
				`{"crossdock_execution_id": "%s", "product_id": "%s", "qty": %f, "sales_order_detail_id": "%s"}`,
				exec.ID, detail.ProductID, divertedQty, demandLine.ID,
			))

			if err := uc.TaskRepo.Save(txCtx, task); err != nil {
				return err
			}

			output.CrossDockTaskIDs = append(output.CrossDockTaskIDs, task.ID)

			// Emit Evaluated Event
			_ = uc.emitOutboxEvent(txCtx, input.TenantID, exec.ID, "CrossDockExecution", "CrossDockEvaluated", map[string]any{
				"execution_id":          exec.ID,
				"warehouse_id":          input.WarehouseID,
				"product_id":            detail.ProductID,
				"diverted_qty":          divertedQty,
				"sales_order_detail_id": demandLine.ID,
				"inbound_detail_id":     detail.ID,
				"task_id":               task.ID,
			})
		}

		return nil
	})

	return &output, err
}

// ==============================================================================
// ExecuteCrossDockUseCase (POST /api/v1/wms/crossdock/tasks/:id/execute)
// ==============================================================================

type ExecuteCrossDockInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	TaskID      uuid.UUID
	UserID      uuid.UUID
}

type ExecuteCrossDockUseCase struct {
	BaseCrossDockUseCase
}

func NewExecuteCrossDockUseCase(base BaseCrossDockUseCase) *ExecuteCrossDockUseCase {
	return &ExecuteCrossDockUseCase{base}
}

func (uc *ExecuteCrossDockUseCase) Execute(ctx context.Context, input ExecuteCrossDockInput) error {
	return uc.Uow.Do(ctx, func(txCtx context.Context) error {
		// 1. Validate Task
		task, err := uc.TaskRepo.FindByID(txCtx, input.TaskID)
		if err != nil {
			return err
		}

		if task.TenantID != input.TenantID || task.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("task does not belong to this warehouse")
		}

		if task.TaskType != task_domain.TaskTypeCrossDock {
			return apperr.ErrConflict("task is not a cross-dock task")
		}

		if task.TaskStatus != task_domain.TaskStatusInProgress {
			return apperr.ErrConflict("task must be IN_PROGRESS to execute")
		}

		if task.AssignedUserID == nil || *task.AssignedUserID != input.UserID {
			return apperr.ErrForbidden("task is not assigned to this user")
		}

		// Parse extension data to get execution ID
		var extData struct {
			CrossDockExecutionID string  `json:"crossdock_execution_id"`
			ProductID            string  `json:"product_id"`
			Qty                  float64 `json:"qty"`
		}
		if err := json.Unmarshal(task.ExtensionData, &extData); err != nil {
			return apperr.ErrInternal("failed to parse task extension data")
		}

		execID, err := uuid.Parse(extData.CrossDockExecutionID)
		if err != nil {
			return err
		}

		// 2. Fetch Execution Tracking
		exec, err := uc.CrossDockRepo.FindByID(txCtx, execID)
		if err != nil {
			return err
		}

		if exec.CrossDockStatus != domain.CrossDockStatusPending {
			return apperr.ErrConflict("cross-dock execution is already processed")
		}

		// 3. Move Inventory (Dock -> Outbound Staging)
		// Usually we'd look up the exact staging bin. For simplicity we use a hardcoded virtual staging bin ID 
		// or expect it from the task's TargetBinID.
		targetBinID := uuid.Nil
		if task.TargetBinID != nil {
			targetBinID = *task.TargetBinID
		} else {
			// Fallback Outbound Staging Virtual Bin UUID (deterministic for demo)
			targetBinID = uuid.NewMD5(uuid.NameSpaceOID, []byte("virtual-outbound-staging-"+input.WarehouseID.String()))
		}
		
		now := time.Now().UTC()
		
		// 1. Deduct from Source (Receiving Dock)
		movOut := inv_domain.NewInventoryMovement(
			input.TenantID, input.WarehouseID, exec.ProductID, exec.ID,
			fmt.Sprintf("MOV-CD-OUT-%d", now.UnixNano()),
			inv_domain.MovementTypeTransfer, inv_domain.ReferenceTypeCrossDock,
			task.SourceBinID, uuid.Nil, inv_domain.InventoryStatusAvailable, "", "", -exec.CrossDockQty, "PCS", now, &input.UserID,
		)
		if err := uc.MovementRepo.Append(txCtx, movOut); err != nil {
			return err
		}

		// 2. Add to Target (Outbound Staging)
		movIn := inv_domain.NewInventoryMovement(
			input.TenantID, input.WarehouseID, exec.ProductID, exec.ID,
			fmt.Sprintf("MOV-CD-IN-%d", now.UnixNano()),
			inv_domain.MovementTypeTransfer, inv_domain.ReferenceTypeCrossDock,
			nil, targetBinID, inv_domain.InventoryStatusAvailable, "", "", exec.CrossDockQty, "PCS", now, &input.UserID,
		)
		if err := uc.MovementRepo.Append(txCtx, movIn); err != nil {
			return err
		}

		// 4. Update Execution Record
		exec.CrossDockStatus = domain.CrossDockStatusExecuted
		exec.ExecutedAt = &now
		if err := uc.CrossDockRepo.Update(txCtx, exec); err != nil {
			return err
		}

		// 5. Complete Task
		task.Complete()
		if err := uc.TaskRepo.Update(txCtx, task); err != nil {
			return err
		}
		
		// Record Task History
		status := int16(task.TaskStatus)
		if err := uc.TaskRepo.SaveHistory(txCtx, &task_domain.TaskHistory{
			ID:        uuid.New(),
			TaskID:    task.ID,
			NewStatus: &status,
			Remarks:   "Cross-dock executed",
			ChangedBy: &input.UserID,
			ChangedAt: now,
		}); err != nil {
			return err
		}

		// 6. Emit Executed Event
		return uc.emitOutboxEvent(txCtx, input.TenantID, exec.ID, "CrossDockExecution", "CrossDockExecuted", map[string]any{
			"execution_id":          exec.ID,
			"warehouse_id":          input.WarehouseID,
			"product_id":            exec.ProductID,
			"diverted_qty":          exec.CrossDockQty,
			"sales_order_detail_id": exec.SalesOrderDetailID,
			"target_bin_id":         targetBinID,
		})
	})
}
