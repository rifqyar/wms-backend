package usecase

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/oms/domain"
	"github.com/rifqyar/wms-backend/internal/oms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// ---- Submit RMA for Approval ----------------------------------------------

type SubmitRMAForApprovalInput struct {
	TenantID    uuid.UUID
	ReturnID    uuid.UUID
	SubmittedBy *uuid.UUID
	Remarks     string
}

type SubmitRMAForApprovalUseCase struct {
	uow       transaction.UnitOfWork
	orderRepo repository.OrderRepository
	log       *zap.Logger
}

func NewSubmitRMAForApprovalUseCase(
	uow transaction.UnitOfWork,
	orderRepo repository.OrderRepository,
	log *zap.Logger,
) *SubmitRMAForApprovalUseCase {
	return &SubmitRMAForApprovalUseCase{uow: uow, orderRepo: orderRepo, log: log}
}

func (uc *SubmitRMAForApprovalUseCase) Execute(ctx context.Context, input SubmitRMAForApprovalInput) (*domain.ReturnOrder, error) {
	var updated *domain.ReturnOrder
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		order, err := uc.orderRepo.FindReturnOrderByID(txCtx, input.TenantID, input.ReturnID)
		if err != nil {
			return err
		}
		if !order.CanSubmitForApproval() {
			return apperr.ErrBadRequest("RMA can only be submitted for approval from REQUESTED status")
		}
		oldStatus := order.ReturnStatus
		order.ReturnStatus = domain.RMAPendingApproval
		if err := uc.orderRepo.UpdateReturnOrder(txCtx, order); err != nil {
			return err
		}
		if err := uc.orderRepo.SaveReturnStatusHistory(txCtx, &domain.ReturnStatusHistory{
			ID:            uuid.New(),
			TenantID:      input.TenantID,
			ReturnOrderID: order.ID,
			OldStatus:     &oldStatus,
			NewStatus:     domain.RMAPendingApproval,
			Remarks:       input.Remarks,
			ChangedBy:     input.SubmittedBy,
			ChangedAt:     time.Now().UTC(),
		}); err != nil {
			uc.log.Warn("failed to save RMA status history", zap.Error(err))
		}
		eventPayload, _ := json.Marshal(map[string]any{
			"tenant_id":    input.TenantID,
			"return_id":    order.ID,
			"return_no":    order.ReturnNo,
			"old_status":   int16(oldStatus),
			"new_status":   int16(domain.RMAPendingApproval),
			"submitted_by": input.SubmittedBy,
		})
		if tx := transaction.GetTx(txCtx, nil); tx != nil {
			if err := tx.Exec(`
				INSERT INTO integration.integration_outbox
					(id, tenant_id, aggregate_type, aggregate_id, event_type, event_payload, publish_status, retry_count, created_at)
				VALUES (?, ?, ?, ?, ?, ?::jsonb, 0, 0, NOW())`,
				uuid.New(), input.TenantID, "ReturnOrder", order.ID, "RMASubmittedForApproval", string(eventPayload),
			).Error; err != nil {
				uc.log.Error("failed to create outbox event for RMA submit-for-approval", zap.Error(err))
				return err
			}
		}
		refreshed, err := uc.orderRepo.FindReturnOrderByID(txCtx, input.TenantID, input.ReturnID)
		if err != nil {
			return err
		}
		updated = refreshed
		return nil
	})
	return updated, err
}

// ---- Ship RMA (mark in transit) -------------------------------------------

type ShipRMAInput struct {
	TenantID       uuid.UUID
	ReturnID       uuid.UUID
	TrackingNumber string
	Carrier        string
	ShippedBy      *uuid.UUID
}

type ShipRMAUseCase struct {
	uow       transaction.UnitOfWork
	orderRepo repository.OrderRepository
	log       *zap.Logger
}

func NewShipRMAUseCase(
	uow transaction.UnitOfWork,
	orderRepo repository.OrderRepository,
	log *zap.Logger,
) *ShipRMAUseCase {
	return &ShipRMAUseCase{uow: uow, orderRepo: orderRepo, log: log}
}

func (uc *ShipRMAUseCase) Execute(ctx context.Context, input ShipRMAInput) (*domain.ReturnOrder, error) {
	var updated *domain.ReturnOrder
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		order, err := uc.orderRepo.FindReturnOrderByID(txCtx, input.TenantID, input.ReturnID)
		if err != nil {
			return err
		}
		if !order.CanShip() {
			return apperr.ErrBadRequest("RMA must be in APPROVED status to mark as shipped/in-transit")
		}
		oldStatus := order.ReturnStatus
		order.ReturnStatus = domain.RMAInTransit
		order.TrackingNumber = input.TrackingNumber
		order.Carrier = input.Carrier
		now := time.Now().UTC()
		order.ShippedAt = &now

		if err := uc.orderRepo.UpdateReturnOrder(txCtx, order); err != nil {
			return err
		}
		if err := uc.orderRepo.SaveReturnStatusHistory(txCtx, &domain.ReturnStatusHistory{
			ID:            uuid.New(),
			TenantID:      input.TenantID,
			ReturnOrderID: order.ID,
			OldStatus:     &oldStatus,
			NewStatus:     domain.RMAInTransit,
			Remarks:       "RMA shipped with tracking: " + input.TrackingNumber,
			ChangedBy:     input.ShippedBy,
			ChangedAt:     now,
		}); err != nil {
			uc.log.Warn("failed to save RMA status history", zap.Error(err))
		}
		eventPayload, _ := json.Marshal(map[string]any{
			"tenant_id":       input.TenantID,
			"return_id":       order.ID,
			"return_no":       order.ReturnNo,
			"tracking_number": input.TrackingNumber,
			"carrier":         input.Carrier,
			"shipped_at":      now,
			"shipped_by":      input.ShippedBy,
		})
		if tx := transaction.GetTx(txCtx, nil); tx != nil {
			if err := tx.Exec(`
				INSERT INTO integration.integration_outbox
					(id, tenant_id, aggregate_type, aggregate_id, event_type, event_payload, publish_status, retry_count, created_at)
				VALUES (?, ?, ?, ?, ?, ?::jsonb, 0, 0, NOW())`,
				uuid.New(), input.TenantID, "ReturnOrder", order.ID, "RMAShipped", string(eventPayload),
			).Error; err != nil {
				uc.log.Error("failed to create outbox event for RMA shipment", zap.Error(err))
				return err
			}
		}
		refreshed, err := uc.orderRepo.FindReturnOrderByID(txCtx, input.TenantID, input.ReturnID)
		if err != nil {
			return err
		}
		updated = refreshed
		return nil
	})
	return updated, err
}

// ---- Add RMA Note ---------------------------------------------------------

type AddRMANoteInput struct {
	TenantID  uuid.UUID
	ReturnID  uuid.UUID
	NoteType  string
	Content   string
	CreatedBy *uuid.UUID
}

type AddRMANoteUseCase struct {
	uow       transaction.UnitOfWork
	orderRepo repository.OrderRepository
	log       *zap.Logger
}

func NewAddRMANoteUseCase(
	uow transaction.UnitOfWork,
	orderRepo repository.OrderRepository,
	log *zap.Logger,
) *AddRMANoteUseCase {
	return &AddRMANoteUseCase{uow: uow, orderRepo: orderRepo, log: log}
}

func (uc *AddRMANoteUseCase) Execute(ctx context.Context, input AddRMANoteInput) (*domain.ReturnOrderNote, error) {
	var note *domain.ReturnOrderNote
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		_, err := uc.orderRepo.FindReturnOrderByID(txCtx, input.TenantID, input.ReturnID)
		if err != nil {
			return err
		}
		n := &domain.ReturnOrderNote{
			ID:            uuid.New(),
			TenantID:      input.TenantID,
			ReturnOrderID: input.ReturnID,
			NoteType:      input.NoteType,
			Content:       input.Content,
			CreatedBy:     input.CreatedBy,
		}
		if n.NoteType == "" {
			n.NoteType = "GENERAL"
		}
		if err := uc.orderRepo.SaveReturnOrderNote(txCtx, n); err != nil {
			return err
		}
		note = n
		return nil
	})
	return note, err
}

// ---- List RMA Notes -------------------------------------------------------

type ListRMANotesUseCase struct {
	orderRepo repository.OrderRepository
}

func NewListRMANotesUseCase(orderRepo repository.OrderRepository) *ListRMANotesUseCase {
	return &ListRMANotesUseCase{orderRepo: orderRepo}
}

func (uc *ListRMANotesUseCase) Execute(ctx context.Context, tenantID, returnID uuid.UUID) ([]*domain.ReturnOrderNote, error) {
	return uc.orderRepo.ListReturnOrderNotes(ctx, tenantID, returnID)
}

// ---- List RMA Status History -----------------------------------------------

type ListRMAStatusHistoryUseCase struct {
	orderRepo repository.OrderRepository
}

func NewListRMAStatusHistoryUseCase(orderRepo repository.OrderRepository) *ListRMAStatusHistoryUseCase {
	return &ListRMAStatusHistoryUseCase{orderRepo: orderRepo}
}

func (uc *ListRMAStatusHistoryUseCase) Execute(ctx context.Context, tenantID, returnID uuid.UUID) ([]*domain.ReturnStatusHistory, error) {
	return uc.orderRepo.ListReturnStatusHistory(ctx, tenantID, returnID)
}
