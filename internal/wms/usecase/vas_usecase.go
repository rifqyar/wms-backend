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

type BaseVASUseCase struct {
	VASRepo      repository.VASRepository
	OutboundRepo repository.OutboundRepository
	TaskRepo     task_repo.TaskRepository
	StockRepo    inv_repo.StockRepository
	MovementRepo inv_repo.MovementRepository
	OutboxRepo   OutboxSaver
	Uow          transaction.UnitOfWork
	Log          *zap.Logger
}

func (uc *BaseVASUseCase) emitOutboxEvent(ctx context.Context, tenantID, aggregateID uuid.UUID, aggregateType, eventType string, payloadData map[string]any) error {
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
// Create VAS Order (POST /api/v1/wms/vas/orders)
// ==============================================================================

type CreateVASTaskInput struct {
	ActivityType string    `json:"activity_type"`
	ProductID    uuid.UUID `json:"product_id"`
	Qty          float64   `json:"qty"`
}

type CreateVASOrderInput struct {
	TenantID      uuid.UUID
	WarehouseID   uuid.UUID
	ReferenceType string               `json:"reference_type"`
	ReferenceID   *uuid.UUID           `json:"reference_id"`
	Tasks         []CreateVASTaskInput `json:"tasks"`
	UserID        uuid.UUID
}

type CreateVASOrderOutput struct {
	VASOrderID uuid.UUID   `json:"vas_order_id"`
	VASNo      string      `json:"vas_no"`
	TaskIDs    []uuid.UUID `json:"task_ids"` // The orchestration task IDs
}

type CreateVASOrderUseCase struct {
	BaseVASUseCase
}

type ListVASOrdersInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	Limit       int
	Offset      int
	Status      *domain.VASStatus
}

type ListVASOrdersOutput struct {
	Orders []*domain.VASOrder
	Total  int64
}

type ListVASOrdersUseCase struct {
	BaseVASUseCase
}

func NewListVASOrdersUseCase(base BaseVASUseCase) *ListVASOrdersUseCase {
	return &ListVASOrdersUseCase{base}
}

func (uc *ListVASOrdersUseCase) Execute(ctx context.Context, input ListVASOrdersInput) (*ListVASOrdersOutput, error) {
	rows, total, err := uc.VASRepo.ListOrders(ctx, input.TenantID, input.WarehouseID, input.Limit, input.Offset, input.Status)
	if err != nil {
		return nil, err
	}
	return &ListVASOrdersOutput{Orders: rows, Total: total}, nil
}

func NewCreateVASOrderUseCase(base BaseVASUseCase) *CreateVASOrderUseCase {
	return &CreateVASOrderUseCase{base}
}

func (uc *CreateVASOrderUseCase) Execute(ctx context.Context, input CreateVASOrderInput) (*CreateVASOrderOutput, error) {
	var output CreateVASOrderOutput
	output.TaskIDs = make([]uuid.UUID, 0)

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		now := time.Now().UTC()

		vasOrder := &domain.VASOrder{
			ID:            uuid.New(),
			TenantID:      input.TenantID,
			WarehouseID:   input.WarehouseID,
			VASNo:         fmt.Sprintf("VAS-%s-%d", now.Format("20060102"), now.UnixNano()%100000),
			ReferenceType: &input.ReferenceType,
			ReferenceID:   input.ReferenceID,
			Status:        domain.VASStatusPending,
			CreatedBy:     &input.UserID,
			CreatedAt:     now,
			UpdatedAt:     now,
		}
		if input.ReferenceID != nil && input.ReferenceType == "OUTBOUND" {
			vasOrder.OutboundHeaderID = input.ReferenceID
		}

		if err := uc.VASRepo.SaveOrder(txCtx, vasOrder); err != nil {
			return err
		}

		for _, tInput := range input.Tasks {
			// Generate Orchestration Task
			docType := int16(11) // Assume 11 = VAS
			task := &task_domain.Task{
				ID:                 uuid.New(),
				TenantID:           input.TenantID,
				WarehouseID:        input.WarehouseID,
				TaskType:           task_domain.TaskTypeVAS,
				TaskStatus:         task_domain.TaskStatusPending,
				SourceDocumentType: &docType,
				SourceDocumentID:   &vasOrder.ID,
				PriorityLevel:      3, // Normal priority
			}

			// Generate VAS Task execution record
			vasTask := &domain.VASTask{
				ID:           uuid.New(),
				TenantID:     input.TenantID,
				VASOrderID:   vasOrder.ID,
				TaskID:       task.ID,
				ActivityType: tInput.ActivityType,
				ProductID:    tInput.ProductID,
				Qty:          tInput.Qty,
				Status:       domain.VASStatusPending,
				CreatedAt:    now,
				UpdatedAt:    now,
			}

			// Save both
			if err := uc.TaskRepo.Save(txCtx, task); err != nil {
				return err
			}
			if err := uc.VASRepo.UpdateTask(txCtx, vasTask); err != nil {
				return err
			}

			output.TaskIDs = append(output.TaskIDs, task.ID)
		}

		output.VASOrderID = vasOrder.ID
		output.VASNo = vasOrder.VASNo

		// Emit Event
		_ = uc.emitOutboxEvent(txCtx, input.TenantID, vasOrder.ID, "VASOrder", "VASRequested", map[string]any{
			"vas_order_id": vasOrder.ID,
			"vas_no":       vasOrder.VASNo,
		})
		_ = uc.emitOutboxEvent(txCtx, input.TenantID, vasOrder.ID, "VASOrder", "VASRequired", map[string]any{
			"vas_order_id":       vasOrder.ID.String(),
			"outbound_header_id": vasOrder.OutboundHeaderID,
			"required_tasks":     len(input.Tasks),
		})

		return nil
	})

	return &output, err
}

// ==============================================================================
// Start VAS Task (POST /api/v1/wms/vas/tasks/:id/start)
// ==============================================================================

type StartVASTaskInput struct {
	TenantID         uuid.UUID
	WarehouseID      uuid.UUID
	TaskID           uuid.UUID
	WorkstationBinID uuid.UUID
	UserID           uuid.UUID
}

type StartVASTaskUseCase struct {
	BaseVASUseCase
}

func NewStartVASTaskUseCase(base BaseVASUseCase) *StartVASTaskUseCase {
	return &StartVASTaskUseCase{base}
}

func (uc *StartVASTaskUseCase) Execute(ctx context.Context, input StartVASTaskInput) error {
	return uc.Uow.Do(ctx, func(txCtx context.Context) error {
		task, err := uc.TaskRepo.FindByID(txCtx, input.TaskID)
		if err != nil {
			return err
		}

		if task.TaskType != task_domain.TaskTypeVAS {
			return apperr.ErrConflict("Not a VAS task")
		}
		if task.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if task.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("warehouse mismatch")
		}
		if task.TaskStatus != task_domain.TaskStatusPending && task.TaskStatus != task_domain.TaskStatusAssigned {
			return apperr.ErrConflict("VAS task must be pending or assigned to start")
		}

		vasTask, err := uc.VASRepo.FindTaskByTaskID(txCtx, task.ID)
		if err != nil {
			return err
		}

		// Update Orchestration Task
		task.TaskStatus = task_domain.TaskStatusInProgress
		task.AssignedUserID = &input.UserID
		if err := uc.TaskRepo.Update(txCtx, task); err != nil {
			return err
		}

		// Update VAS Task
		vasTask.Status = domain.VASStatusInProgress
		vasTask.WorkstationBinID = &input.WorkstationBinID
		vasTask.UpdatedAt = time.Now().UTC()
		if err := uc.VASRepo.UpdateTask(txCtx, vasTask); err != nil {
			return err
		}

		return nil
	})
}

// ==============================================================================
// Complete VAS Task (POST /api/v1/wms/vas/tasks/:id/complete)
// ==============================================================================

type ConsumedMaterialInput struct {
	ProductID uuid.UUID `json:"product_id"`
	Qty       float64   `json:"qty"`
}

type CompleteVASTaskInput struct {
	TenantID          uuid.UUID
	WarehouseID       uuid.UUID
	TaskID            uuid.UUID
	ConsumedMaterials []ConsumedMaterialInput `json:"consumed_materials"`
	UserID            uuid.UUID
}

type CompleteVASTaskUseCase struct {
	BaseVASUseCase
}

func NewCompleteVASTaskUseCase(base BaseVASUseCase) *CompleteVASTaskUseCase {
	return &CompleteVASTaskUseCase{base}
}

func (uc *CompleteVASTaskUseCase) Execute(ctx context.Context, input CompleteVASTaskInput) error {
	return uc.Uow.Do(ctx, func(txCtx context.Context) error {
		task, err := uc.TaskRepo.FindByID(txCtx, input.TaskID)
		if err != nil {
			return err
		}
		if task.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if task.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("warehouse mismatch")
		}
		if task.TaskType != task_domain.TaskTypeVAS {
			return apperr.ErrConflict("not a VAS task")
		}

		vasTask, err := uc.VASRepo.FindTaskByTaskID(txCtx, task.ID)
		if err != nil {
			return err
		}

		if vasTask.Status != domain.VASStatusInProgress {
			return apperr.ErrConflict("VAS task is not in progress")
		}

		now := time.Now().UTC()

		// 1. Record Materials Consumed
		for _, mInput := range input.ConsumedMaterials {
			if mInput.Qty <= 0 {
				return apperr.ErrBadRequest("consumed material quantity must be greater than zero")
			}
			mat := &domain.VASMaterial{
				ID:          uuid.New(),
				TenantID:    input.TenantID,
				VASTaskID:   vasTask.ID,
				ProductID:   mInput.ProductID,
				QtyConsumed: mInput.Qty,
				CreatedAt:   now,
			}
			if err := uc.VASRepo.SaveMaterialConsumption(txCtx, mat); err != nil {
				return err
			}

			// Deduct material from Workstation Bin
			if vasTask.WorkstationBinID != nil {
				balances, err := uc.StockRepo.FindAvailableByProduct(txCtx, input.TenantID, input.WarehouseID, mInput.ProductID, inv_domain.StrategyFIFO)
				if err != nil {
					return fmt.Errorf("find VAS material stock: %w", err)
				}
				var source *inv_domain.InventoryBalance
				for _, b := range balances {
					if b.BinLocationID == *vasTask.WorkstationBinID && b.QtyAvailable >= mInput.Qty {
						source = b
						break
					}
				}
				if source == nil {
					return apperr.ErrConflict("insufficient VAS workstation stock")
				}
				if err := source.AdjustQty(-mInput.Qty); err != nil {
					return fmt.Errorf("consume VAS material stock: %w", err)
				}
				if err := uc.StockRepo.UpdateBalance(txCtx, source); err != nil {
					return fmt.Errorf("update VAS material stock: %w", err)
				}

				mov := inv_domain.NewInventoryMovement(
					input.TenantID, input.WarehouseID, mInput.ProductID, vasTask.VASOrderID,
					fmt.Sprintf("MOV-VAS-MAT-%d", now.UnixNano()),
					inv_domain.MovementTypeAdjustment, inv_domain.ReferenceTypeOutbound, // Could be specialized ReferenceTypeVAS
					vasTask.WorkstationBinID, uuid.Nil, inv_domain.InventoryStatusAvailable, source.BatchNo, source.SerialNo, -mInput.Qty, "PCS", now, &input.UserID,
				)
				if err := uc.MovementRepo.Append(txCtx, mov); err != nil {
					return err
				}
			}
		}

		// 2. Complete Tasks
		vasTask.Status = domain.VASStatusCompleted
		vasTask.UpdatedAt = now
		if err := uc.VASRepo.UpdateTask(txCtx, vasTask); err != nil {
			return err
		}

		task.Complete()
		if err := uc.TaskRepo.Update(txCtx, task); err != nil {
			return err
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, vasTask.ID, "VASTask", "VASCompleted", map[string]any{
			"vas_task_id": vasTask.ID,
			"activity":    vasTask.ActivityType,
			"product_id":  vasTask.ProductID,
		})
		if vasTask.ActivityType == domain.VASActivityRepack || vasTask.ActivityType == domain.VASActivityRelabel {
			eventName := "RepackCompleted"
			if vasTask.ActivityType == domain.VASActivityRelabel {
				eventName = "RelabelCompleted"
			}
			_ = uc.emitOutboxEvent(txCtx, input.TenantID, vasTask.ID, "VASTask", eventName, map[string]any{
				"vas_task_id": vasTask.ID,
				"activity":    vasTask.ActivityType,
				"product_id":  vasTask.ProductID,
			})
		}

		order, err := uc.VASRepo.FindOrder(txCtx, vasTask.VASOrderID)
		if err == nil {
			allCompleted := len(order.Tasks) > 0
			for _, task := range order.Tasks {
				if task.ID == vasTask.ID {
					task.Status = domain.VASStatusCompleted
				}
				if task.Status != domain.VASStatusCompleted {
					allCompleted = false
				}
			}
			if allCompleted {
				order.Status = domain.VASStatusCompleted
				order.CompletedAt = &now
				order.UpdatedAt = now
				_ = uc.VASRepo.UpdateOrder(txCtx, order)
			}
		}

		return nil
	})
}

// ---- Outbound VAS Readiness / Waiver -------------------------------------

type VASReadinessTask struct {
	TaskID       uuid.UUID `json:"task_id"`
	VASTaskID    uuid.UUID `json:"vas_task_id"`
	ActivityType string    `json:"activity_type"`
	Status       string    `json:"status"`
	Required     bool      `json:"required"`
}

type VASStatusOutput struct {
	OutboundHeaderID uuid.UUID          `json:"outbound_header_id"`
	Required         bool               `json:"required"`
	Ready            bool               `json:"ready"`
	RequiredTasks    []string           `json:"required_tasks"`
	CompletedTasks   []string           `json:"completed_tasks"`
	WaivedTasks      []string           `json:"waived_tasks"`
	BlockingTasks    []string           `json:"blocking_tasks"`
	Tasks            []VASReadinessTask `json:"tasks"`
	Message          string             `json:"message"`
}

type vasOutboundMetadata struct {
	VASRequired      bool              `json:"vas_required"`
	RequiresVAS      bool              `json:"requires_vas"`
	RequiredVAS      []string          `json:"required_vas"`
	VASWaivers       []string          `json:"vas_waivers"`
	VASWaiverReasons map[string]string `json:"vas_waiver_reasons"`
}

func normalizeVASActivity(activity string) string {
	switch activity {
	case "relabel", "Relabel":
		return domain.VASActivityRelabel
	case "repack", "Repack":
		return domain.VASActivityRepack
	case "kitting", "Kitting":
		return domain.VASActivityKitting
	case "barcode replacement", "BARCODE_REPLACEMENT", "barcode_replacement":
		return "BARCODE_REPLACEMENT"
	case "shrink wrapping", "SHRINK_WRAPPING", "shrink_wrapping":
		return "SHRINK_WRAPPING"
	default:
		return activity
	}
}

func decodeVASOutboundMetadata(raw []byte) vasOutboundMetadata {
	var metadata vasOutboundMetadata
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &metadata)
	}
	for i := range metadata.RequiredVAS {
		metadata.RequiredVAS[i] = normalizeVASActivity(metadata.RequiredVAS[i])
	}
	for i := range metadata.VASWaivers {
		metadata.VASWaivers[i] = normalizeVASActivity(metadata.VASWaivers[i])
	}
	return metadata
}

func encodeVASOutboundMetadata(metadata vasOutboundMetadata) []byte {
	raw, _ := json.Marshal(metadata)
	return raw
}

func waivedVASSet(metadata vasOutboundMetadata) map[string]bool {
	out := make(map[string]bool, len(metadata.VASWaivers))
	for _, activity := range metadata.VASWaivers {
		out[normalizeVASActivity(activity)] = true
	}
	return out
}

func evaluateVASReadiness(ctx context.Context, vasRepo repository.VASRepository, header *domain.OutboundHeader) (*VASStatusOutput, error) {
	if vasRepo == nil {
		return &VASStatusOutput{
			OutboundHeaderID: header.ID,
			Required:         false,
			Ready:            true,
			RequiredTasks:    []string{},
			CompletedTasks:   []string{},
			WaivedTasks:      []string{},
			BlockingTasks:    []string{},
			Tasks:            []VASReadinessTask{},
			Message:          "VAS ready for shipment.",
		}, nil
	}
	metadata := decodeVASOutboundMetadata(header.ExtensionData)
	orders, err := vasRepo.FindOrdersByOutboundID(ctx, header.TenantID, header.WarehouseID, header.ID)
	if err != nil {
		return nil, err
	}
	requiredSet := make(map[string]bool)
	for _, activity := range metadata.RequiredVAS {
		requiredSet[normalizeVASActivity(activity)] = true
	}
	for _, order := range orders {
		for _, task := range order.Tasks {
			if len(metadata.RequiredVAS) == 0 {
				requiredSet[normalizeVASActivity(task.ActivityType)] = true
			}
		}
	}
	required := metadata.VASRequired || metadata.RequiresVAS || len(requiredSet) > 0
	waived := waivedVASSet(metadata)
	completed := make(map[string]bool)
	output := &VASStatusOutput{
		OutboundHeaderID: header.ID,
		Required:         required,
		Ready:            !required,
		RequiredTasks:    make([]string, 0),
		CompletedTasks:   make([]string, 0),
		WaivedTasks:      metadata.VASWaivers,
		BlockingTasks:    make([]string, 0),
		Tasks:            make([]VASReadinessTask, 0),
	}
	for activity := range requiredSet {
		output.RequiredTasks = append(output.RequiredTasks, activity)
	}
	for _, order := range orders {
		for _, task := range order.Tasks {
			activity := normalizeVASActivity(task.ActivityType)
			if task.Status == domain.VASStatusCompleted {
				completed[activity] = true
			}
			output.Tasks = append(output.Tasks, VASReadinessTask{
				TaskID:       task.TaskID,
				VASTaskID:    task.ID,
				ActivityType: activity,
				Status:       task.Status.String(),
				Required:     requiredSet[activity],
			})
		}
	}
	for activity := range requiredSet {
		if completed[activity] {
			output.CompletedTasks = append(output.CompletedTasks, activity)
			continue
		}
		if waived[activity] {
			output.WaivedTasks = append(output.WaivedTasks, activity)
			continue
		}
		output.BlockingTasks = append(output.BlockingTasks, activity)
	}
	output.Ready = !required || len(output.BlockingTasks) == 0
	if output.Ready {
		output.Message = "VAS ready for shipment."
	} else {
		output.Message = fmt.Sprintf("Shipment blocked: required VAS task %s is not completed.", output.BlockingTasks[0])
	}
	return output, nil
}

type GetOutboundVASStatusInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	OutboundID  uuid.UUID
}

type GetOutboundVASStatusUseCase struct {
	BaseVASUseCase
}

func NewGetOutboundVASStatusUseCase(base BaseVASUseCase) *GetOutboundVASStatusUseCase {
	return &GetOutboundVASStatusUseCase{BaseVASUseCase: base}
}

func (uc *BaseVASUseCase) evaluateOutboundVAS(ctx context.Context, tenantID, warehouseID, outboundID uuid.UUID) (*VASStatusOutput, error) {
	header, err := uc.OutboundRepo.FindHeaderByID(ctx, outboundID)
	if err != nil {
		return nil, apperr.ErrNotFound("outbound header not found")
	}
	if header.TenantID != tenantID {
		return nil, apperr.ErrForbidden("tenant mismatch")
	}
	if header.WarehouseID != warehouseID {
		return nil, apperr.ErrForbidden("warehouse mismatch")
	}
	return evaluateVASReadiness(ctx, uc.VASRepo, header)
}

func (uc *GetOutboundVASStatusUseCase) Execute(ctx context.Context, input GetOutboundVASStatusInput) (*VASStatusOutput, error) {
	return uc.evaluateOutboundVAS(ctx, input.TenantID, input.WarehouseID, input.OutboundID)
}

type WaiveOutboundVASInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	OutboundID  uuid.UUID
	Activity    string
	Reason      string
	UserID      uuid.UUID
}

type WaiveOutboundVASUseCase struct {
	BaseVASUseCase
}

func NewWaiveOutboundVASUseCase(base BaseVASUseCase) *WaiveOutboundVASUseCase {
	return &WaiveOutboundVASUseCase{BaseVASUseCase: base}
}

func (uc *WaiveOutboundVASUseCase) Execute(ctx context.Context, input WaiveOutboundVASInput) (*VASStatusOutput, error) {
	var output *VASStatusOutput
	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		if input.Reason == "" {
			return apperr.ErrBadRequest("waiver reason is required")
		}
		header, err := uc.OutboundRepo.FindHeaderByID(txCtx, input.OutboundID)
		if err != nil {
			return apperr.ErrNotFound("outbound header not found")
		}
		if header.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if header.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("warehouse mismatch")
		}
		activity := normalizeVASActivity(input.Activity)
		metadata := decodeVASOutboundMetadata(header.ExtensionData)
		metadata.VASRequired = true
		if metadata.VASWaiverReasons == nil {
			metadata.VASWaiverReasons = make(map[string]string)
		}
		found := false
		for _, existing := range metadata.VASWaivers {
			if existing == activity {
				found = true
				break
			}
		}
		if !found {
			metadata.VASWaivers = append(metadata.VASWaivers, activity)
		}
		metadata.VASWaiverReasons[activity] = input.Reason
		header.ExtensionData = encodeVASOutboundMetadata(metadata)
		if err := uc.OutboundRepo.UpdateHeader(txCtx, header); err != nil {
			return err
		}
		_ = uc.emitOutboxEvent(txCtx, input.TenantID, header.ID, "OutboundHeader", "VASWaived", map[string]any{
			"outbound_header_id": header.ID.String(),
			"activity":           activity,
			"reason":             input.Reason,
			"waived_by":          input.UserID.String(),
		})
		output, err = uc.evaluateOutboundVAS(txCtx, input.TenantID, input.WarehouseID, input.OutboundID)
		return err
	})
	return output, err
}

// ==============================================================================
// Execute Kitting (POST /api/v1/wms/vas/kitting/execute)
// ==============================================================================

type ExecuteKittingInput struct {
	TenantID         uuid.UUID
	WarehouseID      uuid.UUID
	KitProductID     uuid.UUID
	QtyProduced      float64
	WorkstationBinID uuid.UUID
	Components       []ConsumedMaterialInput
	UserID           uuid.UUID
}

type ExecuteKittingUseCase struct {
	BaseVASUseCase
}

func NewExecuteKittingUseCase(base BaseVASUseCase) *ExecuteKittingUseCase {
	return &ExecuteKittingUseCase{base}
}

func (uc *ExecuteKittingUseCase) Execute(ctx context.Context, input ExecuteKittingInput) error {
	// Kitting is a specialized VAS flow that deducts components and ADDs a finished Kit product.
	return uc.Uow.Do(ctx, func(txCtx context.Context) error {
		now := time.Now().UTC()
		refID := uuid.New() // Generate a dummy ref ID for the "Kitting Order"

		// 1. Deduct Components
		for _, comp := range input.Components {
			if comp.Qty <= 0 {
				return apperr.ErrBadRequest("component quantity must be greater than zero")
			}
			balances, err := uc.StockRepo.FindAvailableByProduct(txCtx, input.TenantID, input.WarehouseID, comp.ProductID, inv_domain.StrategyFIFO)
			if err != nil {
				return fmt.Errorf("find kitting component stock: %w", err)
			}
			var source *inv_domain.InventoryBalance
			for _, b := range balances {
				if b.BinLocationID == input.WorkstationBinID && b.QtyAvailable >= comp.Qty {
					source = b
					break
				}
			}
			if source == nil {
				return apperr.ErrConflict("insufficient kitting component stock")
			}
			if err := source.AdjustQty(-comp.Qty); err != nil {
				return fmt.Errorf("consume kitting component stock: %w", err)
			}
			if err := uc.StockRepo.UpdateBalance(txCtx, source); err != nil {
				return fmt.Errorf("update kitting component stock: %w", err)
			}
			movOut := inv_domain.NewInventoryMovement(
				input.TenantID, input.WarehouseID, comp.ProductID, refID,
				fmt.Sprintf("MOV-KIT-OUT-%d", now.UnixNano()),
				inv_domain.MovementTypeAdjustment, inv_domain.ReferenceTypeOutbound, // Special Ref type would be better
				&input.WorkstationBinID, uuid.Nil, inv_domain.InventoryStatusAvailable, source.BatchNo, source.SerialNo, -comp.Qty, "PCS", now, &input.UserID,
			)
			if err := uc.MovementRepo.Append(txCtx, movOut); err != nil {
				return err
			}
		}

		// 2. Add Finished Kit
		if input.QtyProduced <= 0 {
			return apperr.ErrBadRequest("kit produced quantity must be greater than zero")
		}
		kitBalance := &inv_domain.InventoryBalance{
			TenantID:        input.TenantID,
			WarehouseID:     input.WarehouseID,
			ProductID:       input.KitProductID,
			BinLocationID:   input.WorkstationBinID,
			InventoryStatus: inv_domain.InventoryStatusAvailable,
			BatchNo:         "",
			SerialNo:        "",
			QtyOnHand:       input.QtyProduced,
			QtyAvailable:    input.QtyProduced,
			UpdatedAt:       now,
		}
		if err := uc.StockRepo.Upsert(txCtx, kitBalance); err != nil {
			return fmt.Errorf("receive kitted product stock: %w", err)
		}
		movIn := inv_domain.NewInventoryMovement(
			input.TenantID, input.WarehouseID, input.KitProductID, refID,
			fmt.Sprintf("MOV-KIT-IN-%d", now.UnixNano()),
			inv_domain.MovementTypeAdjustment, inv_domain.ReferenceTypeOutbound,
			nil, input.WorkstationBinID, inv_domain.InventoryStatusAvailable, "", "", input.QtyProduced, "PCS", now, &input.UserID,
		)
		if err := uc.MovementRepo.Append(txCtx, movIn); err != nil {
			return err
		}

		// Emit KittingCompleted Event
		_ = uc.emitOutboxEvent(txCtx, input.TenantID, refID, "KittingExecution", "KittingCompleted", map[string]any{
			"kit_product_id": input.KitProductID,
			"qty_produced":   input.QtyProduced,
		})

		return nil
	})
}
