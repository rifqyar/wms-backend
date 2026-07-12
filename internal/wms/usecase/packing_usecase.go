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
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type BasePackingUseCase struct {
	PackingRepo  repository.PackingRepository
	OutboundRepo repository.OutboundRepository
	OutboxRepo   OutboxSaver
	Uow          transaction.UnitOfWork
	Log          *zap.Logger
}

func (uc *BasePackingUseCase) emitOutboxEvent(ctx context.Context, tenantID, aggregateID uuid.UUID, aggregateType, eventType string, payloadData map[string]any) error {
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

// ---- Start Packing -------------------------------------------------------

type StartPackingInput struct {
	TenantID         uuid.UUID
	WarehouseID      uuid.UUID
	OutboundHeaderID uuid.UUID
	UserID           uuid.UUID
}

type StartPackingOutput struct {
	PackingID     uuid.UUID `json:"packing_id"`
	PackingNo     string    `json:"packing_no"`
	EligibleLines int       `json:"eligible_lines"`
}

type StartPackingUseCase struct {
	BasePackingUseCase
}

func NewStartPackingUseCase(base BasePackingUseCase) *StartPackingUseCase {
	return &StartPackingUseCase{BasePackingUseCase: base}
}

func (uc *StartPackingUseCase) Execute(ctx context.Context, input StartPackingInput) (*StartPackingOutput, error) {
	var output StartPackingOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		header, err := uc.OutboundRepo.FindHeaderByID(txCtx, input.OutboundHeaderID)
		if err != nil {
			return apperr.ErrNotFound("outbound header not found")
		}
		if header.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if header.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("warehouse mismatch")
		}
		if header.OutboundStatus != domain.OutboundStatusPicked &&
			header.OutboundStatus != domain.OutboundStatusPartiallyPicked {
			return apperr.ErrConflict("outbound must have completed picking before packing can start")
		}

		existing, _ := uc.PackingRepo.FindByOutboundHeaderID(txCtx, input.TenantID, input.OutboundHeaderID)
		if len(existing) > 0 {
			for _, p := range existing {
				if p.PackingStatus == domain.PackingStatusPending || p.PackingStatus == domain.PackingStatusInProgress {
					return apperr.ErrConflict("an active packing already exists for this outbound")
				}
			}
		}

		now := time.Now().UTC()
		packingNo := fmt.Sprintf("PK-%s-%d", now.Format("20060102"), now.UnixNano()%100000)

		details := make([]domain.PackingDetail, 0, len(header.Details))
		blockingLines := make([]int, 0)
		for _, d := range header.Details {
			if d.LineStatus == domain.OutboundLineCancelled {
				continue
			}
			if d.LineStatus != domain.OutboundLinePicked && d.LineStatus != domain.OutboundLinePartial {
				blockingLines = append(blockingLines, d.LineNo)
				continue
			}
			packedQty := d.PickedQty
			if packedQty <= 0 {
				continue
			}

			pd := domain.PackingDetail{
				ID:               uuid.New(),
				TenantID:         input.TenantID,
				PackingID:        uuid.Nil,
				OutboundDetailID: d.ID,
				ProductID:        d.ProductID,
				PackedQty:        packedQty,
				BatchNo:          d.BatchNo,
				SerialNo:         d.SerialNo,
			}
			details = append(details, pd)
		}
		if len(blockingLines) > 0 {
			return apperr.ErrConflict(fmt.Sprintf("packing blocked: outbound line(s) not picked: %v", blockingLines))
		}
		if len(details) == 0 {
			return apperr.ErrConflict("packing blocked: no picked quantities are eligible for packing")
		}

		packing := &domain.Packing{
			ID:               uuid.New(),
			TenantID:         input.TenantID,
			WarehouseID:      input.WarehouseID,
			PackingNo:        packingNo,
			OutboundHeaderID: header.ID,
			PackingStatus:    domain.PackingStatusInProgress,
			StartedAt:        &now,
			Details:          details,
		}

		for i := range packing.Details {
			packing.Details[i].PackingID = packing.ID
		}

		if err := uc.PackingRepo.Save(txCtx, packing); err != nil {
			return fmt.Errorf("save packing: %w", err)
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, packing.ID, "Packing", "PackingStarted", map[string]any{
			"packing_id":         packing.ID.String(),
			"packing_no":         packingNo,
			"outbound_header_id": header.ID.String(),
			"started_by":         input.UserID.String(),
		})

		output = StartPackingOutput{
			PackingID:     packing.ID,
			PackingNo:     packingNo,
			EligibleLines: len(details),
		}
		return nil
	})

	return &output, err
}

// ---- Confirm Packing Detail -----------------------------------------------

type ConfirmPackingDetailInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	PackingID   uuid.UUID
	DetailID    uuid.UUID
	PackedQty   float64
	Weight      float64
	Volume      float64
	CartonNo    string
	PalletNo    string
	UserID      uuid.UUID
}

type ConfirmPackingDetailOutput struct {
	PackingID uuid.UUID `json:"packing_id"`
	DetailID  uuid.UUID `json:"detail_id"`
	PackedQty float64   `json:"packed_qty"`
}

type ConfirmPackingDetailUseCase struct {
	BasePackingUseCase
}

func NewConfirmPackingDetailUseCase(base BasePackingUseCase) *ConfirmPackingDetailUseCase {
	return &ConfirmPackingDetailUseCase{BasePackingUseCase: base}
}

func (uc *ConfirmPackingDetailUseCase) Execute(ctx context.Context, input ConfirmPackingDetailInput) (*ConfirmPackingDetailOutput, error) {
	var output ConfirmPackingDetailOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		packing, err := uc.PackingRepo.FindByID(txCtx, input.PackingID)
		if err != nil {
			return apperr.ErrNotFound("packing not found")
		}
		if packing.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if packing.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("warehouse mismatch")
		}
		if packing.PackingStatus != domain.PackingStatusInProgress {
			return apperr.ErrConflict("packing must be in IN_PROGRESS status to confirm details")
		}

		var detail *domain.PackingDetail
		for i := range packing.Details {
			if packing.Details[i].ID == input.DetailID {
				detail = &packing.Details[i]
				break
			}
		}
		if detail == nil {
			return apperr.ErrNotFound("packing detail not found")
		}
		if input.PackedQty <= 0 {
			return apperr.ErrBadRequest("packed quantity must be greater than zero")
		}
		if input.PackedQty > detail.PackedQty {
			return apperr.ErrConflict("packed quantity cannot exceed picked quantity")
		}
		if input.PackedQty < detail.PackedQty {
			return apperr.ErrConflict("partial packing requires an exception workflow before completion")
		}
		if input.Weight < 0 || input.Volume < 0 {
			return apperr.ErrBadRequest("weight and volume cannot be negative")
		}

		now := time.Now().UTC()
		detail.PackedQty = input.PackedQty
		detail.Weight = input.Weight
		detail.Volume = input.Volume
		detail.CartonNo = input.CartonNo
		detail.PalletNo = input.PalletNo
		detail.PackedBy = &input.UserID
		detail.PackedAt = &now

		// Dynamically update header aggregates
		var totalWeight, totalVolume float64
		cartonSet := make(map[string]bool)
		palletSet := make(map[string]bool)

		for i := range packing.Details {
			totalWeight += packing.Details[i].Weight
			totalVolume += packing.Details[i].Volume
			if packing.Details[i].CartonNo != "" {
				cartonSet[packing.Details[i].CartonNo] = true
			}
			if packing.Details[i].PalletNo != "" {
				palletSet[packing.Details[i].PalletNo] = true
			}
		}

		packing.TotalWeight = totalWeight
		packing.TotalVolume = totalVolume
		packing.CartonCount = len(cartonSet)
		packing.PalletCount = len(palletSet)

		if err := uc.PackingRepo.Update(txCtx, packing); err != nil {
			return fmt.Errorf("update packing detail and header: %w", err)
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, detail.ID, "PackingDetail", "PackingDetailConfirmed", map[string]any{
			"packing_id": packing.ID.String(),
			"detail_id":  detail.ID.String(),
			"packed_qty": input.PackedQty,
		})

		output = ConfirmPackingDetailOutput{
			PackingID: packing.ID,
			DetailID:  detail.ID,
			PackedQty: input.PackedQty,
		}
		return nil
	})

	return &output, err
}

// ---- Complete Packing -----------------------------------------------------

type CompletePackingInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	PackingID   uuid.UUID
	UserID      uuid.UUID
}

type CompletePackingOutput struct {
	PackingID   uuid.UUID `json:"packing_id"`
	PackingNo   string    `json:"packing_no"`
	CartonCount int       `json:"carton_count"`
	PalletCount int       `json:"pallet_count"`
	TotalWeight float64   `json:"total_weight"`
	TotalVolume float64   `json:"total_volume"`
}

type CompletePackingUseCase struct {
	BasePackingUseCase
}

func NewCompletePackingUseCase(base BasePackingUseCase) *CompletePackingUseCase {
	return &CompletePackingUseCase{BasePackingUseCase: base}
}

func (uc *CompletePackingUseCase) Execute(ctx context.Context, input CompletePackingInput) (*CompletePackingOutput, error) {
	var output CompletePackingOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		packing, err := uc.PackingRepo.FindByID(txCtx, input.PackingID)
		if err != nil {
			return apperr.ErrNotFound("packing not found")
		}
		if packing.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if packing.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("warehouse mismatch")
		}
		if packing.PackingStatus != domain.PackingStatusInProgress {
			return apperr.ErrConflict("packing must be in IN_PROGRESS status to complete")
		}

		now := time.Now().UTC()
		packing.PackingStatus = domain.PackingStatusCompleted
		packing.PackedBy = &input.UserID
		packing.PackedAt = &now
		packing.CompletedAt = &now

		var totalWeight, totalVolume float64
		cartonSet := make(map[string]bool)
		palletSet := make(map[string]bool)

		for i := range packing.Details {
			if packing.Details[i].PackedAt == nil {
				return apperr.ErrConflict("all packing details must be confirmed before completion")
			}
			totalWeight += packing.Details[i].Weight
			totalVolume += packing.Details[i].Volume
			if packing.Details[i].CartonNo != "" {
				cartonSet[packing.Details[i].CartonNo] = true
			}
			if packing.Details[i].PalletNo != "" {
				palletSet[packing.Details[i].PalletNo] = true
			}
		}

		packing.TotalWeight = totalWeight
		packing.TotalVolume = totalVolume
		packing.CartonCount = len(cartonSet)
		packing.PalletCount = len(palletSet)

		if err := uc.PackingRepo.Update(txCtx, packing); err != nil {
			return fmt.Errorf("update packing: %w", err)
		}

		header, err := uc.OutboundRepo.FindHeaderByID(txCtx, packing.OutboundHeaderID)
		if err == nil && header.TenantID == input.TenantID && header.WarehouseID == input.WarehouseID {
			packedByDetail := make(map[uuid.UUID]float64, len(packing.Details))
			for _, d := range packing.Details {
				packedByDetail[d.OutboundDetailID] = d.PackedQty
			}
			for _, d := range header.Details {
				if d.LineStatus == domain.OutboundLineCancelled {
					continue
				}
				if packedQty, ok := packedByDetail[d.ID]; ok && packedQty > 0 {
					d.LineStatus = domain.OutboundLinePacked
					if err := uc.OutboundRepo.UpdateDetail(txCtx, &d); err != nil {
						return fmt.Errorf("update outbound detail packed status: %w", err)
					}
				}
			}
			header.OutboundStatus = domain.OutboundStatusPacked
			if err := uc.OutboundRepo.UpdateHeader(txCtx, header); err != nil {
				uc.Log.Warn("failed to update outbound status on packing complete", zap.Error(err))
			}
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, packing.ID, "Packing", "PackingCompleted", map[string]any{
			"packing_id":   packing.ID.String(),
			"packing_no":   packing.PackingNo,
			"carton_count": packing.CartonCount,
			"pallet_count": packing.PalletCount,
			"total_weight": totalWeight,
			"total_volume": totalVolume,
			"completed_by": input.UserID.String(),
		})

		output = CompletePackingOutput{
			PackingID:   packing.ID,
			PackingNo:   packing.PackingNo,
			CartonCount: packing.CartonCount,
			PalletCount: packing.PalletCount,
			TotalWeight: totalWeight,
			TotalVolume: totalVolume,
		}
		return nil
	})

	return &output, err
}

// ---- List Packings --------------------------------------------------------

type ListPackingsInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	Limit       int
	Offset      int
	Status      *domain.PackingStatus
}

type ListPackingsOutput struct {
	Packings []*domain.Packing `json:"packings"`
	Total    int64             `json:"total"`
}

type ListPackingsUseCase struct {
	BasePackingUseCase
}

func NewListPackingsUseCase(base BasePackingUseCase) *ListPackingsUseCase {
	return &ListPackingsUseCase{BasePackingUseCase: base}
}

func (uc *ListPackingsUseCase) Execute(ctx context.Context, input ListPackingsInput) (*ListPackingsOutput, error) {
	rows, total, err := uc.PackingRepo.List(ctx, input.TenantID, input.WarehouseID, input.Limit, input.Offset, input.Status)
	if err != nil {
		return nil, err
	}
	return &ListPackingsOutput{Packings: rows, Total: total}, nil
}

// ---- Get Packing By ID ----------------------------------------------------

type GetPackingByIDInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	ID          uuid.UUID
}

type GetPackingByIDOutput struct {
	Packing *domain.Packing `json:"packing"`
}

type GetPackingByIDUseCase struct {
	BasePackingUseCase
}

func NewGetPackingByIDUseCase(base BasePackingUseCase) *GetPackingByIDUseCase {
	return &GetPackingByIDUseCase{BasePackingUseCase: base}
}

func (uc *GetPackingByIDUseCase) Execute(ctx context.Context, input GetPackingByIDInput) (*GetPackingByIDOutput, error) {
	packing, err := uc.PackingRepo.FindByID(ctx, input.ID)
	if err != nil {
		return nil, apperr.ErrNotFound("packing not found")
	}
	if packing.TenantID != input.TenantID {
		return nil, apperr.ErrForbidden("tenant mismatch")
	}
	if packing.WarehouseID != input.WarehouseID {
		return nil, apperr.ErrForbidden("warehouse mismatch")
	}
	return &GetPackingByIDOutput{Packing: packing}, nil
}
