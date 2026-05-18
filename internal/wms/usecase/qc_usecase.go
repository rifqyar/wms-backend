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

type BaseQCUseCase struct {
	InboundRepo   repository.InboundRepository
	ReceivingRepo repository.ReceivingRepository
	MovementRepo  inv_repo.MovementRepository
	TaskRepo      task_repo.TaskRepository
	OutboxRepo    OutboxSaver
	Uow           transaction.UnitOfWork
	Log           *zap.Logger
}

func (uc *BaseQCUseCase) emitMovementEvent(ctx context.Context, tenantID, warehouseID, productID uuid.UUID, binID *uuid.UUID, status int16, batchNo, serialNo string, qty float64, movID uuid.UUID) error {
	payload, _ := json.Marshal(map[string]any{
		"tenant_id":        tenantID,
		"warehouse_id":     warehouseID,
		"product_id":       productID,
		"bin_location_id":  binID,
		"inventory_status": status,
		"batch_no":         batchNo,
		"serial_no":        serialNo,
		"qty":              qty,
	})
	outbox := &int_domain.IntegrationOutbox{
		ID:            uuid.New(),
		TenantID:      tenantID,
		AggregateType: "InventoryMovement",
		AggregateID:   movID,
		EventType:     "InventoryMovementCreated",
		EventPayload:  payload,
		PublishStatus: int_domain.PublishStatusPending,
	}
	return uc.OutboxRepo.Save(ctx, outbox)
}

// ==============================================================================
// StartQCUseCase (POST /api/v1/wms/inbounds/:id/qc/start)
// ==============================================================================

type StartQCInput struct {
	TenantID        uuid.UUID
	WarehouseID     uuid.UUID
	InboundHeaderID uuid.UUID
}

type StartQCUseCase struct {
	BaseQCUseCase
}

func NewStartQCUseCase(base BaseQCUseCase) *StartQCUseCase {
	return &StartQCUseCase{base}
}

func (uc *StartQCUseCase) Execute(ctx context.Context, input StartQCInput) error {
	return uc.Uow.Do(ctx, func(ctx context.Context) error {
		inb, err := uc.InboundRepo.FindByID(ctx, input.TenantID, input.WarehouseID, input.InboundHeaderID)
		if err != nil {
			return err
		}
		if inb.InboundStatus == domain.InboundStatusQC {
			return apperr.ErrConflict("QC has already been started for this inbound")
		}
		if inb.InboundStatus != domain.InboundStatusReceiving {
			return apperr.ErrConflict("inbound must be in RECEIVING status after receipt confirmation before QC can start")
		}

		receiving, err := uc.ReceivingRepo.FindByInboundID(ctx, input.TenantID, input.WarehouseID, input.InboundHeaderID)
		if err != nil {
			return err
		}
		if !receiving.IsCompleted() {
			return apperr.ErrConflict("receipt must be confirmed before QC can start")
		}

		qcLines := map[uuid.UUID]float64{}
		for _, detail := range receiving.Details {
			acceptedQty := detail.ReceivedQty - detail.DamagedQty - detail.RejectedQty
			if acceptedQty > 0 {
				qcLines[detail.ProductID] += acceptedQty
			}
		}
		if len(qcLines) == 0 {
			return apperr.ErrBadRequest("no accepted receiving quantity is available for QC")
		}

		docType := int16(1) // Inbound
		now := time.Now().UTC()
		i := 0

		for productID, qty := range qcLines {
			// Generate task
			task := &task_domain.Task{
				ID:                 uuid.New(),
				TenantID:           input.TenantID,
				WarehouseID:        input.WarehouseID,
				TaskType:           task_domain.TaskTypeQC,
				TaskStatus:         task_domain.TaskStatusPending,
				SourceDocumentType: &docType,
				SourceDocumentID:   &inb.ID,
				ExtensionData:      []byte(fmt.Sprintf(`{"product_id": "%s", "qty": %f}`, productID, qty)),
			}
			if err := uc.TaskRepo.Save(ctx, task); err != nil {
				return err
			}

			// Generate Movement from AVAILABLE to QC_HOLD
			// OUT of AVAILABLE
			movOut := inv_domain.NewInventoryMovement(
				input.TenantID, input.WarehouseID, productID, inb.ID,
				fmt.Sprintf("MOV-QC-OUT-%d-%d", now.Unix(), i),
				inv_domain.MovementTypeAdjustment, inv_domain.ReferenceTypeQC,
				nil, uuid.Nil, // Assume Dock Bin is known, we use Nil for now if unknown
				inv_domain.InventoryStatusAvailable, "", "", -qty, "PCS", now, nil,
			)
			if err := uc.MovementRepo.Append(ctx, movOut); err != nil {
				return err
			}
			if err := uc.emitMovementEvent(ctx, input.TenantID, input.WarehouseID, productID, nil, int16(inv_domain.InventoryStatusAvailable), "", "", -qty, movOut.ID); err != nil {
				return err
			}

			// IN to QC_HOLD
			movIn := inv_domain.NewInventoryMovement(
				input.TenantID, input.WarehouseID, productID, inb.ID,
				fmt.Sprintf("MOV-QC-IN-%d-%d", now.Unix(), i),
				inv_domain.MovementTypeAdjustment, inv_domain.ReferenceTypeQC,
				nil, uuid.Nil,
				inv_domain.InventoryStatusQCHold, "", "", qty, "PCS", now, nil,
			)
			if err := uc.MovementRepo.Append(ctx, movIn); err != nil {
				return err
			}
			if err := uc.emitMovementEvent(ctx, input.TenantID, input.WarehouseID, productID, nil, int16(inv_domain.InventoryStatusQCHold), "", "", qty, movIn.ID); err != nil {
				return err
			}
			i++
		}

		if inb.InboundStatus.CanTransitionTo(domain.InboundStatusQC) {
			if err := uc.InboundRepo.UpdateStatus(ctx, input.TenantID, input.WarehouseID, inb.ID, domain.InboundStatusQC); err != nil {
				return err
			}
		}

		payload, _ := json.Marshal(map[string]any{"inbound_id": inb.ID, "tenant_id": input.TenantID})
		outbox := &int_domain.IntegrationOutbox{
			ID:            uuid.New(),
			TenantID:      input.TenantID,
			AggregateType: "Inbound",
			AggregateID:   inb.ID,
			EventType:     "QCStarted",
			EventPayload:  payload,
			PublishStatus: int_domain.PublishStatusPending,
		}
		return uc.OutboxRepo.Save(ctx, outbox)
	})
}

// ==============================================================================
// PassQCUseCase (POST /api/v1/wms/inbounds/:id/qc/pass)
// ==============================================================================

type ProcessQCInput struct {
	TenantID        uuid.UUID
	WarehouseID     uuid.UUID
	InboundHeaderID uuid.UUID
	ProductID       uuid.UUID
	Qty             float64
}

type PassQCUseCase struct {
	BaseQCUseCase
}

func NewPassQCUseCase(base BaseQCUseCase) *PassQCUseCase {
	return &PassQCUseCase{base}
}

func (uc *PassQCUseCase) Execute(ctx context.Context, input ProcessQCInput) error {
	return uc.Uow.Do(ctx, func(ctx context.Context) error {
		if err := uc.validateQCProcessQty(ctx, input); err != nil {
			return err
		}
		now := time.Now().UTC()
		// Move from QC_HOLD to AVAILABLE
		movOut := inv_domain.NewInventoryMovement(
			input.TenantID, input.WarehouseID, input.ProductID, input.InboundHeaderID,
			fmt.Sprintf("MOV-QCP-OUT-%d", now.UnixNano()),
			inv_domain.MovementTypeAdjustment, inv_domain.ReferenceTypeQC,
			nil, uuid.Nil, inv_domain.InventoryStatusQCHold, "", "", -input.Qty, "PCS", now, nil,
		)
		if err := uc.MovementRepo.Append(ctx, movOut); err != nil {
			return err
		}
		if err := uc.emitMovementEvent(ctx, input.TenantID, input.WarehouseID, input.ProductID, nil, int16(inv_domain.InventoryStatusQCHold), "", "", -input.Qty, movOut.ID); err != nil {
			return err
		}

		movIn := inv_domain.NewInventoryMovement(
			input.TenantID, input.WarehouseID, input.ProductID, input.InboundHeaderID,
			fmt.Sprintf("MOV-QCP-IN-%d", now.UnixNano()),
			inv_domain.MovementTypeAdjustment, inv_domain.ReferenceTypeQC,
			nil, uuid.Nil, inv_domain.InventoryStatusAvailable, "", "", input.Qty, "PCS", now, nil,
		)
		if err := uc.MovementRepo.Append(ctx, movIn); err != nil {
			return err
		}
		if err := uc.emitMovementEvent(ctx, input.TenantID, input.WarehouseID, input.ProductID, nil, int16(inv_domain.InventoryStatusAvailable), "", "", input.Qty, movIn.ID); err != nil {
			return err
		}

		payload, _ := json.Marshal(map[string]any{"inbound_id": input.InboundHeaderID, "product_id": input.ProductID, "qty": input.Qty})
		outbox := &int_domain.IntegrationOutbox{
			ID: uuid.New(), TenantID: input.TenantID,
			AggregateType: "QC", AggregateID: input.InboundHeaderID,
			EventType: "QCPassed", EventPayload: payload, PublishStatus: int_domain.PublishStatusPending,
		}
		return uc.OutboxRepo.Save(ctx, outbox)
	})
}

// ==============================================================================
// FailQCUseCase (POST /api/v1/wms/inbounds/:id/qc/fail)
// ==============================================================================

type FailQCUseCase struct {
	BaseQCUseCase
}

func NewFailQCUseCase(base BaseQCUseCase) *FailQCUseCase {
	return &FailQCUseCase{base}
}

func (uc *FailQCUseCase) Execute(ctx context.Context, input ProcessQCInput) error {
	return uc.Uow.Do(ctx, func(ctx context.Context) error {
		if err := uc.validateQCProcessQty(ctx, input); err != nil {
			return err
		}
		now := time.Now().UTC()
		// Move from QC_HOLD to DAMAGED
		movOut := inv_domain.NewInventoryMovement(
			input.TenantID, input.WarehouseID, input.ProductID, input.InboundHeaderID,
			fmt.Sprintf("MOV-QCF-OUT-%d", now.UnixNano()),
			inv_domain.MovementTypeAdjustment, inv_domain.ReferenceTypeQC,
			nil, uuid.Nil, inv_domain.InventoryStatusQCHold, "", "", -input.Qty, "PCS", now, nil,
		)
		if err := uc.MovementRepo.Append(ctx, movOut); err != nil {
			return err
		}
		if err := uc.emitMovementEvent(ctx, input.TenantID, input.WarehouseID, input.ProductID, nil, int16(inv_domain.InventoryStatusQCHold), "", "", -input.Qty, movOut.ID); err != nil {
			return err
		}

		movIn := inv_domain.NewInventoryMovement(
			input.TenantID, input.WarehouseID, input.ProductID, input.InboundHeaderID,
			fmt.Sprintf("MOV-QCF-IN-%d", now.UnixNano()),
			inv_domain.MovementTypeAdjustment, inv_domain.ReferenceTypeQC,
			nil, uuid.Nil, inv_domain.InventoryStatusDamaged, "", "", input.Qty, "PCS", now, nil,
		)
		if err := uc.MovementRepo.Append(ctx, movIn); err != nil {
			return err
		}
		if err := uc.emitMovementEvent(ctx, input.TenantID, input.WarehouseID, input.ProductID, nil, int16(inv_domain.InventoryStatusDamaged), "", "", input.Qty, movIn.ID); err != nil {
			return err
		}

		payload, _ := json.Marshal(map[string]any{"inbound_id": input.InboundHeaderID, "product_id": input.ProductID, "qty": input.Qty})
		outbox := &int_domain.IntegrationOutbox{
			ID: uuid.New(), TenantID: input.TenantID,
			AggregateType: "QC", AggregateID: input.InboundHeaderID,
			EventType: "QCFailed", EventPayload: payload, PublishStatus: int_domain.PublishStatusPending,
		}
		return uc.OutboxRepo.Save(ctx, outbox)
	})
}

// ==============================================================================
// RejectQCUseCase (POST /api/v1/wms/inbounds/:id/reject)
// ==============================================================================

type RejectQCUseCase struct {
	BaseQCUseCase
}

func NewRejectQCUseCase(base BaseQCUseCase) *RejectQCUseCase {
	return &RejectQCUseCase{base}
}

func (uc *RejectQCUseCase) Execute(ctx context.Context, input ProcessQCInput) error {
	return uc.Uow.Do(ctx, func(ctx context.Context) error {
		if err := uc.validateQCProcessQty(ctx, input); err != nil {
			return err
		}
		now := time.Now().UTC()
		// Move from QC_HOLD to QUARANTINE
		movOut := inv_domain.NewInventoryMovement(
			input.TenantID, input.WarehouseID, input.ProductID, input.InboundHeaderID,
			fmt.Sprintf("MOV-QCR-OUT-%d", now.UnixNano()),
			inv_domain.MovementTypeAdjustment, inv_domain.ReferenceTypeQC,
			nil, uuid.Nil, inv_domain.InventoryStatusQCHold, "", "", -input.Qty, "PCS", now, nil,
		)
		if err := uc.MovementRepo.Append(ctx, movOut); err != nil {
			return err
		}
		if err := uc.emitMovementEvent(ctx, input.TenantID, input.WarehouseID, input.ProductID, nil, int16(inv_domain.InventoryStatusQCHold), "", "", -input.Qty, movOut.ID); err != nil {
			return err
		}

		movIn := inv_domain.NewInventoryMovement(
			input.TenantID, input.WarehouseID, input.ProductID, input.InboundHeaderID,
			fmt.Sprintf("MOV-QCR-IN-%d", now.UnixNano()),
			inv_domain.MovementTypeAdjustment, inv_domain.ReferenceTypeQC,
			nil, uuid.Nil, inv_domain.InventoryStatusQuarantine, "", "", input.Qty, "PCS", now, nil,
		)
		if err := uc.MovementRepo.Append(ctx, movIn); err != nil {
			return err
		}
		if err := uc.emitMovementEvent(ctx, input.TenantID, input.WarehouseID, input.ProductID, nil, int16(inv_domain.InventoryStatusQuarantine), "", "", input.Qty, movIn.ID); err != nil {
			return err
		}

		payload, _ := json.Marshal(map[string]any{"inbound_id": input.InboundHeaderID, "product_id": input.ProductID, "qty": input.Qty})
		outbox := &int_domain.IntegrationOutbox{
			ID: uuid.New(), TenantID: input.TenantID,
			AggregateType: "QC", AggregateID: input.InboundHeaderID,
			EventType: "InventoryQuarantined", EventPayload: payload, PublishStatus: int_domain.PublishStatusPending,
		}
		return uc.OutboxRepo.Save(ctx, outbox)
	})
}

func (uc *BaseQCUseCase) validateQCProcessQty(ctx context.Context, input ProcessQCInput) error {
	if input.Qty <= 0 {
		return apperr.ErrBadRequest("qty must be greater than zero")
	}

	qty, err := uc.remainingQCHoldQty(ctx, input)
	if err != nil {
		return err
	}
	if qty <= 0 {
		return apperr.ErrConflict("no remaining QC hold quantity is available for this product")
	}
	if input.Qty > qty {
		return apperr.ErrBadRequest(fmt.Sprintf("qty exceeds remaining QC hold quantity %.4f", qty))
	}
	return nil
}

func (uc *BaseQCUseCase) remainingQCHoldQty(ctx context.Context, input ProcessQCInput) (float64, error) {
	movements, err := uc.MovementRepo.FindByReference(ctx, input.TenantID, input.WarehouseID, inv_domain.ReferenceTypeQC, input.InboundHeaderID)
	if err != nil {
		return 0, err
	}

	qty := 0.0
	for _, movement := range movements {
		if movement.ProductID == input.ProductID && movement.InventoryStatus == inv_domain.InventoryStatusQCHold {
			qty += movement.Qty
		}
	}
	return qty, nil
}
