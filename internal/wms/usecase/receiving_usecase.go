package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	forms_domain "github.com/rifqyar/wms-backend/internal/forms/domain"
	forms_repo "github.com/rifqyar/wms-backend/internal/forms/repository"
	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	inv_domain "github.com/rifqyar/wms-backend/internal/inventory/domain"
	inv_repo "github.com/rifqyar/wms-backend/internal/inventory/repository"
	oms_repo "github.com/rifqyar/wms-backend/internal/oms/repository"
	task_domain "github.com/rifqyar/wms-backend/internal/task/domain"
	task_repo "github.com/rifqyar/wms-backend/internal/task/repository"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// ---- Common Dependencies ----
type BaseReceivingUseCase struct {
	InboundRepo   repository.InboundRepository
	ReceivingRepo repository.ReceivingRepository
	TaskRepo      task_repo.TaskRepository
	FormRepo      forms_repo.FormRepository
	MovementRepo  inv_repo.MovementRepository
	OrderRepo     oms_repo.OrderRepository
	DockAptRepo   repository.DockAppointmentRepository
	OutboxRepo    OutboxSaver
	Uow           transaction.UnitOfWork
	Log           *zap.Logger
}

type OutboxSaver interface {
	Save(ctx context.Context, record *int_domain.IntegrationOutbox) error
}

// ==============================================================================
// StartReceivingUseCase (POST /api/v1/wms/inbounds/:id/receive)
// ==============================================================================

type StartReceivingInput struct {
	TenantID        uuid.UUID
	WarehouseID     uuid.UUID
	InboundHeaderID uuid.UUID
	UserID          *uuid.UUID
}

type StartReceivingOutput struct {
	ReceivingID uuid.UUID `json:"receiving_id"`
	ReceivingNo string    `json:"receiving_no"`
}

type StartReceivingUseCase struct {
	BaseReceivingUseCase
}

func NewStartReceivingUseCase(base BaseReceivingUseCase) *StartReceivingUseCase {
	return &StartReceivingUseCase{base}
}

func (uc *StartReceivingUseCase) Execute(ctx context.Context, input StartReceivingInput) (*StartReceivingOutput, error) {
	var out *StartReceivingOutput
	err := uc.Uow.Do(ctx, func(ctx context.Context) error {
		inb, err := uc.InboundRepo.FindByID(ctx, input.TenantID, input.WarehouseID, input.InboundHeaderID)
		if err != nil {
			return fmt.Errorf("inbound not found: %w", err)
		}

		if inb.InboundStatus != domain.InboundStatusArrived && inb.InboundStatus != domain.InboundStatusReceiving {
			return fmt.Errorf("inbound must be in ARRIVED or RECEIVING status to start receiving")
		}

		if inb.InboundStatus == domain.InboundStatusReceiving {
			existing, err := uc.ReceivingRepo.FindByInboundID(ctx, input.TenantID, input.WarehouseID, input.InboundHeaderID)
			if err == nil {
				out = &StartReceivingOutput{ReceivingID: existing.ID, ReceivingNo: existing.ReceivingNo}
				return nil
			}
		}

		// Transition to RECEIVING
		if inb.InboundStatus == domain.InboundStatusArrived {
			if err := inb.TransitionTo(domain.InboundStatusReceiving); err != nil {
				return err
			}
			if err := uc.InboundRepo.UpdateStatus(ctx, input.TenantID, input.WarehouseID, inb.ID, inb.InboundStatus); err != nil {
				return err
			}
		}

		// Create Receiving Document
		rcv := &domain.Receiving{
			ID:              uuid.New(),
			TenantID:        input.TenantID,
			WarehouseID:     input.WarehouseID,
			InboundHeaderID: inb.ID,
			ReceivingNo:     domain.NewReceivingNo(time.Now().Unix()),
			ReceivingStatus: domain.ReceivingStatusPending,
			ReceivedBy:      input.UserID,
		}

		if err := uc.ReceivingRepo.Save(ctx, rcv); err != nil {
			return fmt.Errorf("failed to save receiving doc: %w", err)
		}
		out = &StartReceivingOutput{ReceivingID: rcv.ID, ReceivingNo: rcv.ReceivingNo}

		// Generate Tasks for each InboundDetail
		docType := int16(1) // 1 = Inbound
		for _, detail := range inb.Details {
			task := &task_domain.Task{
				ID:                 uuid.New(),
				TenantID:           input.TenantID,
				WarehouseID:        input.WarehouseID,
				TaskType:           task_domain.TaskTypePutaway, // Task is conceptually Putaway/Receiving
				TaskStatus:         task_domain.TaskStatusPending,
				SourceDocumentType: &docType,
				SourceDocumentID:   &inb.ID,
				ExtensionData:      []byte(fmt.Sprintf(`{"product_id": "%s", "expected_qty": %f}`, detail.ProductID, detail.ExpectedQty)),
			}
			if err := uc.TaskRepo.Save(ctx, task); err != nil {
				return fmt.Errorf("failed to save task: %w", err)
			}
		}

		// Emit ReceivingStarted Event
		payload, _ := json.Marshal(map[string]any{
			"inbound_id":   inb.ID,
			"receiving_id": rcv.ID,
			"tenant_id":    input.TenantID,
		})
		outbox := &int_domain.IntegrationOutbox{
			ID:            uuid.New(),
			TenantID:      input.TenantID,
			AggregateType: "Receiving",
			AggregateID:   rcv.ID,
			EventType:     "ReceivingStarted",
			EventPayload:  payload,
			PublishStatus: int_domain.PublishStatusPending,
		}
		if err := uc.OutboxRepo.Save(ctx, outbox); err != nil {
			return fmt.Errorf("failed to save outbox event: %w", err)
		}

		return nil
	})
	return out, err
}

// ==============================================================================
// ScanReceivingUseCase (POST /api/v1/wms/inbounds/:id/receive/scan)
// ==============================================================================

type ScanReceivingInput struct {
	TenantID        uuid.UUID
	WarehouseID     uuid.UUID
	InboundHeaderID uuid.UUID
	ReceivingID     uuid.UUID
	InboundDetailID uuid.UUID
	ProductID       uuid.UUID
	SourceBinID     *uuid.UUID
	ReceivedQty     float64
	DamagedQty      float64
	RejectedQty     float64
	BatchNo         string
	SerialNo        string
	ExpiryDate      *time.Time
	FormVersionID   *uuid.UUID
	FormData        []byte // JSON payload from dynamic form
}

type ScanReceivingUseCase struct {
	BaseReceivingUseCase
}

func NewScanReceivingUseCase(base BaseReceivingUseCase) *ScanReceivingUseCase {
	return &ScanReceivingUseCase{base}
}

// resolveDockBin looks up the dock assigned to this inbound via dock appointments
// and returns the dock ID as the source bin for receiving. Falls back to uuid.Nil if not found.
func (uc *BaseReceivingUseCase) resolveDockBin(ctx context.Context, tenantID, warehouseID, inboundID uuid.UUID) uuid.UUID {
	if uc.DockAptRepo != nil {
		apts, _, err := uc.DockAptRepo.List(ctx, tenantID, warehouseID, 50, 0, nil)
		if err == nil {
			for _, apt := range apts {
				if apt.InboundHeaderID != nil && *apt.InboundHeaderID == inboundID {
					return apt.DockID
				}
			}
		}
	}
	return uuid.Nil
}

func (uc *ScanReceivingUseCase) Execute(ctx context.Context, input ScanReceivingInput) error {
	return uc.Uow.Do(ctx, func(ctx context.Context) error {
		inbound, err := uc.InboundRepo.FindByID(ctx, input.TenantID, input.WarehouseID, input.InboundHeaderID)
		if err != nil {
			return err
		}
		if inbound.InboundStatus != domain.InboundStatusReceiving {
			return apperr.ErrConflict("inbound must be in RECEIVING status before scan")
		}

		receiving, err := uc.ReceivingRepo.FindByID(ctx, input.TenantID, input.WarehouseID, input.ReceivingID)
		if err != nil {
			return err
		}
		if receiving.InboundHeaderID != input.InboundHeaderID {
			return apperr.ErrConflict("receiving document does not belong to this inbound")
		}
		if receiving.IsCompleted() {
			return apperr.ErrConflict("receiving document is already completed; create or start another receiving document before scanning more lines")
		}
if input.SourceBinID == nil {
		dockBinID := uc.resolveDockBin(ctx, input.TenantID, input.WarehouseID, input.InboundHeaderID)
		input.SourceBinID = &dockBinID
	}
	if input.ReceivedQty <= 0 {
		return apperr.ErrBadRequest("received_qty must be greater than zero")
	}
	if input.DamagedQty < 0 {
		return apperr.ErrBadRequest("damaged_qty cannot be negative")
	}
	if input.RejectedQty < 0 {
		return apperr.ErrBadRequest("rejected_qty cannot be negative")
	}
	if input.DamagedQty+input.RejectedQty > input.ReceivedQty {
		return apperr.ErrBadRequest("damaged_qty plus rejected_qty cannot exceed received_qty")
	}

		var inboundDetail *domain.InboundDetail
		for i := range inbound.Details {
			if inbound.Details[i].ID == input.InboundDetailID {
				inboundDetail = &inbound.Details[i]
				break
			}
		}
		if inboundDetail == nil {
			return apperr.ErrBadRequest("inbound detail not found")
		}
		if inboundDetail.ProductID != input.ProductID {
			return apperr.ErrBadRequest("product_id does not match inbound detail")
		}
		if inboundDetail.ReceivedQty+input.ReceivedQty > inboundDetail.ExpectedQty {
			return apperr.ErrBadRequest("received_qty exceeds remaining expected quantity")
		}

		rcvDetail := &domain.ReceivingDetail{
			ID:              uuid.New(),
			TenantID:        input.TenantID,
			ReceivingID:     input.ReceivingID,
			InboundDetailID: input.InboundDetailID,
			ProductID:       input.ProductID,
			ReceivedQty:     input.ReceivedQty,
			DamagedQty:      input.DamagedQty,
			RejectedQty:     input.RejectedQty,
			BatchNo:         input.BatchNo,
			SerialNo:        input.SerialNo,
			ExpiryDate:      input.ExpiryDate,
			SourceBinID:     input.SourceBinID,
		}

		if err := uc.ReceivingRepo.SaveDetail(ctx, rcvDetail); err != nil {
			return fmt.Errorf("failed to save receiving detail: %w", err)
		}
		if err := uc.InboundRepo.UpdateDetailReceivedQty(ctx, input.TenantID, input.InboundDetailID, input.ReceivedQty); err != nil {
			return fmt.Errorf("failed to update inbound received quantity: %w", err)
		}
		if inbound.PurchaseOrderID != nil && uc.OrderRepo != nil {
			if err := uc.OrderRepo.IncrementPurchaseOrderReceivedQty(ctx, input.TenantID, *inbound.PurchaseOrderID, input.ProductID, input.ReceivedQty); err != nil {
				return fmt.Errorf("failed to update purchase order received quantity: %w", err)
			}
			if err := uc.OrderRepo.RefreshPurchaseOrderReceiptStatus(ctx, input.TenantID, *inbound.PurchaseOrderID); err != nil {
				return fmt.Errorf("failed to update purchase order status: %w", err)
			}
		}

		if len(input.FormData) > 0 && input.FormVersionID != nil {
			ext := &forms_domain.TransactionExtension{
				ID:            uuid.New(),
				TenantID:      input.TenantID,
				ReferenceType: 1, // Let's say 1 = ReceivingDetail
				ReferenceID:   rcvDetail.ID,
				FormVersionID: *input.FormVersionID,
				ExtensionData: input.FormData,
			}
			if err := uc.FormRepo.SaveTransactionExtension(ctx, ext); err != nil {
				return fmt.Errorf("failed to save form extension: %w", err)
			}
		}

		return nil
	})
}

// ==============================================================================
// ConfirmReceivingUseCase (POST /api/v1/wms/inbounds/:id/receive/confirm)
// ==============================================================================

type ConfirmReceivingInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	ReceivingID uuid.UUID
}

type ConfirmReceivingUseCase struct {
	BaseReceivingUseCase
}

func NewConfirmReceivingUseCase(base BaseReceivingUseCase) *ConfirmReceivingUseCase {
	return &ConfirmReceivingUseCase{base}
}

func (uc *ConfirmReceivingUseCase) Execute(ctx context.Context, input ConfirmReceivingInput) error {
	return uc.Uow.Do(ctx, func(ctx context.Context) error {
		rcv, err := uc.ReceivingRepo.FindByID(ctx, input.TenantID, input.WarehouseID, input.ReceivingID)
		if err != nil {
			return err
		}

		if rcv.IsCompleted() {
			return apperr.ErrConflict("receiving is already completed")
		}
		if len(rcv.Details) == 0 {
			return apperr.ErrBadRequest("cannot confirm receipt before recording at least one receiving line")
		}

		rcv.Complete()
		if err := uc.ReceivingRepo.UpdateStatus(ctx, input.TenantID, input.WarehouseID, rcv.ID, rcv.ReceivingStatus); err != nil {
			return err
		}

		// 2. Generate Immutable Inventory Movements for CQRS
		now := time.Now().UTC()
		for i, d := range rcv.Details {
			acceptedQty := d.ReceivedQty - d.DamagedQty - d.RejectedQty
			if acceptedQty > 0 {
				movNo := fmt.Sprintf("MOV-RCV-%d-%d", now.Unix(), i)
				mov := inv_domain.NewInventoryMovement(
					input.TenantID,
					input.WarehouseID,
					d.ProductID,
					rcv.InboundHeaderID,
					movNo,
					inv_domain.MovementTypeInbound,
					inv_domain.ReferenceTypeInbound,
					nil,            // Source is external vendor
					*d.SourceBinID, // Dock bin
					1,              // Available status
					d.BatchNo,
					d.SerialNo,
					acceptedQty,
					"PCS", // TODO: Fetch from product
					now,
					nil, // CreatedBy
				)

				if err := uc.MovementRepo.Append(ctx, mov); err != nil {
					return fmt.Errorf("failed to save inventory movement: %w", err)
				}

				// Emit InventoryReceiptCreated for Projection
				payload, _ := json.Marshal(map[string]any{
					"tenant_id":        input.TenantID,
					"warehouse_id":     input.WarehouseID,
					"product_id":       d.ProductID,
					"bin_location_id":  d.SourceBinID,
					"inventory_status": 1,
					"batch_no":         d.BatchNo,
					"serial_no":        d.SerialNo,
					"qty":              acceptedQty,
				})
				outbox := &int_domain.IntegrationOutbox{
					ID:            uuid.New(),
					TenantID:      input.TenantID,
					AggregateType: "InventoryMovement",
					AggregateID:   mov.ID,
					EventType:     "InventoryMovementCreated",
					EventPayload:  payload,
					PublishStatus: int_domain.PublishStatusPending,
				}
				if err := uc.OutboxRepo.Save(ctx, outbox); err != nil {
					return err
				}
			}
		}

		// Emit ReceivingCompleted Event
		payload, _ := json.Marshal(map[string]any{
			"receiving_id": rcv.ID,
			"inbound_id":   rcv.InboundHeaderID,
			"tenant_id":    input.TenantID,
		})
		outbox := &int_domain.IntegrationOutbox{
			ID:            uuid.New(),
			TenantID:      input.TenantID,
			AggregateType: "Receiving",
			AggregateID:   rcv.ID,
			EventType:     "ReceivingCompleted",
			EventPayload:  payload,
			PublishStatus: int_domain.PublishStatusPending,
		}
		if err := uc.OutboxRepo.Save(ctx, outbox); err != nil {
			return err
		}

		return nil
	})
}

// ==============================================================================
// ListReceivingTasksUseCase (GET /api/v1/wms/inbounds/:id/receiving-tasks)
// ==============================================================================

type ListReceivingTasksInput struct {
	TenantID        uuid.UUID
	InboundHeaderID uuid.UUID
}

type ListReceivingTasksUseCase struct {
	BaseReceivingUseCase
}

func NewListReceivingTasksUseCase(base BaseReceivingUseCase) *ListReceivingTasksUseCase {
	return &ListReceivingTasksUseCase{base}
}

func (uc *ListReceivingTasksUseCase) Execute(ctx context.Context, input ListReceivingTasksInput) ([]*task_domain.Task, error) {
	return uc.TaskRepo.FindBySourceDocument(ctx, input.TenantID, input.InboundHeaderID, 1)
}
