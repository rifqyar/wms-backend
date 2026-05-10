package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type BaseQCPalletUseCase struct {
	QCPalletRepo repository.QCPalletRepository
	OutboxRepo   OutboxSaver
	Uow          transaction.UnitOfWork
	Log          *zap.Logger
}

func (uc *BaseQCPalletUseCase) emitOutboxEvent(ctx context.Context, tenantID, aggregateID uuid.UUID, aggregateType, eventType string, payloadData map[string]any) error {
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
// Create QC Rule (POST /api/v1/wms/qc/rules)
// ==============================================================================

type CreateQCRuleInput struct {
	TenantID           uuid.UUID
	WarehouseID        uuid.UUID
	SupplierID         *uuid.UUID `json:"supplier_id"`
	ProductID          *uuid.UUID `json:"product_id"`
	RuleName           string     `json:"rule_name"`
	SamplingPercentage float64    `json:"sampling_percentage"`
	MinSampleQty       int        `json:"min_sample_qty"`
	Priority           int        `json:"priority"`
}

type CreateQCRuleOutput struct {
	RuleID uuid.UUID `json:"rule_id"`
}

type CreateQCRuleUseCase struct {
	BaseQCPalletUseCase
}

func NewCreateQCRuleUseCase(base BaseQCPalletUseCase) *CreateQCRuleUseCase {
	return &CreateQCRuleUseCase{base}
}

func (uc *CreateQCRuleUseCase) Execute(ctx context.Context, input CreateQCRuleInput) (*CreateQCRuleOutput, error) {
	now := time.Now().UTC()
	rule := &domain.QCRule{
		ID:                 uuid.New(),
		TenantID:           input.TenantID,
		WarehouseID:        input.WarehouseID,
		SupplierID:         input.SupplierID,
		ProductID:          input.ProductID,
		RuleName:           input.RuleName,
		SamplingPercentage: input.SamplingPercentage,
		MinSampleQty:       input.MinSampleQty,
		IsActive:           true,
		Priority:           input.Priority,
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	if err := uc.QCPalletRepo.SaveQCRule(ctx, rule); err != nil {
		return nil, err
	}

	return &CreateQCRuleOutput{RuleID: rule.ID}, nil
}

// ==============================================================================
// Generate QC Sample (POST /api/v1/wms/qc/samples/generate)
// ==============================================================================

type GenerateQCSampleInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	ReceivingID uuid.UUID  `json:"receiving_id"`
	ProductID   uuid.UUID  `json:"product_id"`
	TotalQty    float64    `json:"total_qty"`
	SupplierID  *uuid.UUID `json:"supplier_id"`
}

type GenerateQCSampleOutput struct {
	SampleID  uuid.UUID `json:"sample_id"`
	SampleQty float64   `json:"sample_qty"`
	Percentage float64  `json:"percentage"`
}

type GenerateQCSampleUseCase struct {
	BaseQCPalletUseCase
}

func NewGenerateQCSampleUseCase(base BaseQCPalletUseCase) *GenerateQCSampleUseCase {
	return &GenerateQCSampleUseCase{base}
}

func (uc *GenerateQCSampleUseCase) Execute(ctx context.Context, input GenerateQCSampleInput) (*GenerateQCSampleOutput, error) {
	// Look up the best matching QC rule
	rule, err := uc.QCPalletRepo.FindBestQCRule(ctx, input.TenantID, input.WarehouseID, input.SupplierID, &input.ProductID)

	var samplingPct float64 = 100 // Default: inspect 100%
	var minSample int = 1

	if err == nil && rule != nil {
		samplingPct = rule.SamplingPercentage
		minSample = rule.MinSampleQty
	}

	// Calculate sample qty
	sampleQty := math.Ceil(input.TotalQty * samplingPct / 100)
	if sampleQty < float64(minSample) {
		sampleQty = float64(minSample)
	}
	if sampleQty > input.TotalQty {
		sampleQty = input.TotalQty
	}

	now := time.Now().UTC()
	sample := &domain.QCSample{
		ID:          uuid.New(),
		TenantID:    input.TenantID,
		WarehouseID: input.WarehouseID,
		ReceivingID: input.ReceivingID,
		ProductID:   input.ProductID,
		TotalQty:    input.TotalQty,
		SampleQty:   sampleQty,
		Status:      domain.QCSampleStatusPending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := uc.QCPalletRepo.SaveQCSample(ctx, sample); err != nil {
		return nil, err
	}

	return &GenerateQCSampleOutput{
		SampleID:   sample.ID,
		SampleQty:  sampleQty,
		Percentage: samplingPct,
	}, nil
}

// ==============================================================================
// Record QC Sample Result (POST /api/v1/wms/qc/samples/:id/result)
// ==============================================================================

type RecordQCSampleResultInput struct {
	TenantID  uuid.UUID
	SampleID  uuid.UUID
	PassedQty float64   `json:"passed_qty"`
	FailedQty float64   `json:"failed_qty"`
	UserID    uuid.UUID
}

type RecordQCSampleResultUseCase struct {
	BaseQCPalletUseCase
}

func NewRecordQCSampleResultUseCase(base BaseQCPalletUseCase) *RecordQCSampleResultUseCase {
	return &RecordQCSampleResultUseCase{base}
}

func (uc *RecordQCSampleResultUseCase) Execute(ctx context.Context, input RecordQCSampleResultInput) error {
	return uc.Uow.Do(ctx, func(txCtx context.Context) error {
		sample, err := uc.QCPalletRepo.FindQCSample(txCtx, input.SampleID)
		if err != nil {
			return err
		}

		now := time.Now().UTC()
		sample.InspectedQty = input.PassedQty + input.FailedQty
		sample.PassedQty = input.PassedQty
		sample.FailedQty = input.FailedQty
		sample.Status = domain.QCSampleStatusCompleted
		sample.InspectedBy = &input.UserID
		sample.UpdatedAt = now

		if err := uc.QCPalletRepo.UpdateQCSample(txCtx, sample); err != nil {
			return err
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, sample.ID, "QCSample", "QCSampleCompleted", map[string]any{
			"sample_id": sample.ID, "passed": input.PassedQty, "failed": input.FailedQty,
		})

		return nil
	})
}

// ==============================================================================
// Create Handling Unit (POST /api/v1/wms/pallets)
// ==============================================================================

type HUContentInput struct {
	ProductID  uuid.UUID  `json:"product_id"`
	Qty        float64    `json:"qty"`
	LotNo      *string    `json:"lot_no"`
	ExpiryDate *time.Time `json:"expiry_date"`
}

type CreateHandlingUnitInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	LPNCode     string           `json:"lpn_code"`
	HUType      domain.HUType    `json:"hu_type"`
	BinID       *uuid.UUID       `json:"bin_id"`
	Contents    []HUContentInput `json:"contents"`
}

type CreateHandlingUnitOutput struct {
	HUID    uuid.UUID `json:"hu_id"`
	LPNCode string    `json:"lpn_code"`
}

type CreateHandlingUnitUseCase struct {
	BaseQCPalletUseCase
}

func NewCreateHandlingUnitUseCase(base BaseQCPalletUseCase) *CreateHandlingUnitUseCase {
	return &CreateHandlingUnitUseCase{base}
}

func (uc *CreateHandlingUnitUseCase) Execute(ctx context.Context, input CreateHandlingUnitInput) (*CreateHandlingUnitOutput, error) {
	var output CreateHandlingUnitOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		now := time.Now().UTC()

		lpn := input.LPNCode
		if lpn == "" {
			lpn = fmt.Sprintf("LPN-%s-%d", now.Format("20060102"), now.UnixNano()%100000)
		}

		hu := &domain.HandlingUnit{
			ID:           uuid.New(),
			TenantID:     input.TenantID,
			WarehouseID:  input.WarehouseID,
			HUNo:         lpn,
			LPNCode:      lpn,
			HUType:       &input.HUType,
			CurrentBinID: input.BinID,
			Status:       domain.HUStatusActive,
			CreatedAt:    now,
			UpdatedAt:    now,
		}

		if err := uc.QCPalletRepo.SaveHandlingUnit(txCtx, hu); err != nil {
			return err
		}

		for _, c := range input.Contents {
			content := &domain.HUContent{
				ID:         uuid.New(),
				TenantID:   input.TenantID,
				HUID:       hu.ID,
				ProductID:  c.ProductID,
				Qty:        c.Qty,
				LotNo:      c.LotNo,
				ExpiryDate: c.ExpiryDate,
				CreatedAt:  now,
			}
			if err := uc.QCPalletRepo.SaveHUContent(txCtx, content); err != nil {
				return err
			}
		}

		output.HUID = hu.ID
		output.LPNCode = lpn
		return nil
	})

	return &output, err
}

// ==============================================================================
// Consolidate Pallets (POST /api/v1/wms/pallets/consolidate)
// ==============================================================================

type ConsolidatePalletsInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	SourceHUIDs []uuid.UUID `json:"source_hu_ids"`
	TargetBinID *uuid.UUID  `json:"target_bin_id"`
}

type ConsolidatePalletsOutput struct {
	NewHUID    uuid.UUID `json:"new_hu_id"`
	NewLPNCode string    `json:"new_lpn_code"`
}

type ConsolidatePalletsUseCase struct {
	BaseQCPalletUseCase
}

func NewConsolidatePalletsUseCase(base BaseQCPalletUseCase) *ConsolidatePalletsUseCase {
	return &ConsolidatePalletsUseCase{base}
}

func (uc *ConsolidatePalletsUseCase) Execute(ctx context.Context, input ConsolidatePalletsInput) (*ConsolidatePalletsOutput, error) {
	var output ConsolidatePalletsOutput

	if len(input.SourceHUIDs) < 2 {
		return nil, apperr.ErrConflict("Need at least 2 handling units to consolidate")
	}

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		now := time.Now().UTC()

		huType := domain.HUTypePallet
		newHU := &domain.HandlingUnit{
			ID:           uuid.New(),
			TenantID:     input.TenantID,
			WarehouseID:  input.WarehouseID,
			HUNo:         fmt.Sprintf("LPN-CON-%d", now.UnixNano()%100000),
			LPNCode:      fmt.Sprintf("LPN-CON-%d", now.UnixNano()%100000),
			HUType:       &huType,
			CurrentBinID: input.TargetBinID,
			Status:       domain.HUStatusActive,
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		if err := uc.QCPalletRepo.SaveHandlingUnit(txCtx, newHU); err != nil {
			return err
		}

		// Move contents from source HUs to new HU
		for _, srcID := range input.SourceHUIDs {
			srcHU, err := uc.QCPalletRepo.FindHandlingUnit(txCtx, srcID)
			if err != nil {
				return err
			}

			for _, c := range srcHU.Contents {
				newContent := &domain.HUContent{
					ID:         uuid.New(),
					TenantID:   input.TenantID,
					HUID:       newHU.ID,
					ProductID:  c.ProductID,
					Qty:        c.Qty,
					LotNo:      c.LotNo,
					ExpiryDate: c.ExpiryDate,
					CreatedAt:  now,
				}
				if err := uc.QCPalletRepo.SaveHUContent(txCtx, newContent); err != nil {
					return err
				}
			}

			// Archive the source HU
			srcHU.Status = domain.HUStatusConsolidated
			srcHU.ParentHUID = &newHU.ID
			srcHU.UpdatedAt = now
			if err := uc.QCPalletRepo.UpdateHandlingUnit(txCtx, srcHU); err != nil {
				return err
			}
		}

		output.NewHUID = newHU.ID
		output.NewLPNCode = newHU.LPNCode

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, newHU.ID, "HandlingUnit", "PalletsConsolidated", map[string]any{
			"new_hu_id": newHU.ID, "source_count": len(input.SourceHUIDs),
		})

		return nil
	})

	return &output, err
}

// ==============================================================================
// Split Pallet (POST /api/v1/wms/pallets/:id/split)
// ==============================================================================

type SplitPalletInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	SourceHUID  uuid.UUID
	SplitItems  []HUContentInput `json:"split_items"`
	TargetBinID *uuid.UUID       `json:"target_bin_id"`
}

type SplitPalletOutput struct {
	NewHUID    uuid.UUID `json:"new_hu_id"`
	NewLPNCode string    `json:"new_lpn_code"`
}

type SplitPalletUseCase struct {
	BaseQCPalletUseCase
}

func NewSplitPalletUseCase(base BaseQCPalletUseCase) *SplitPalletUseCase {
	return &SplitPalletUseCase{base}
}

func (uc *SplitPalletUseCase) Execute(ctx context.Context, input SplitPalletInput) (*SplitPalletOutput, error) {
	var output SplitPalletOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		now := time.Now().UTC()

		srcHU, err := uc.QCPalletRepo.FindHandlingUnit(txCtx, input.SourceHUID)
		if err != nil {
			return err
		}

		// Create new HU for split items
		newLpn := fmt.Sprintf("LPN-SPL-%d", now.UnixNano()%100000)
		newHU := &domain.HandlingUnit{
			ID:           uuid.New(),
			TenantID:     input.TenantID,
			WarehouseID:  input.WarehouseID,
			HUNo:         newLpn,
			LPNCode:      newLpn,
			HUType:       srcHU.HUType,
			CurrentBinID: input.TargetBinID,
			Status:       domain.HUStatusActive,
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		if err := uc.QCPalletRepo.SaveHandlingUnit(txCtx, newHU); err != nil {
			return err
		}

		// Add split items to new HU
		for _, item := range input.SplitItems {
			content := &domain.HUContent{
				ID:         uuid.New(),
				TenantID:   input.TenantID,
				HUID:       newHU.ID,
				ProductID:  item.ProductID,
				Qty:        item.Qty,
				LotNo:      item.LotNo,
				ExpiryDate: item.ExpiryDate,
				CreatedAt:  now,
			}
			if err := uc.QCPalletRepo.SaveHUContent(txCtx, content); err != nil {
				return err
			}
		}

		// Mark source as split
		srcHU.Status = domain.HUStatusSplit
		srcHU.UpdatedAt = now
		if err := uc.QCPalletRepo.UpdateHandlingUnit(txCtx, srcHU); err != nil {
			return err
		}

		output.NewHUID = newHU.ID
		output.NewLPNCode = newHU.LPNCode

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, newHU.ID, "HandlingUnit", "PalletSplit", map[string]any{
			"source_hu_id": input.SourceHUID, "new_hu_id": newHU.ID,
		})

		return nil
	})

	return &output, err
}
