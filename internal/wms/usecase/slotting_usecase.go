package usecase

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/repository"
)

type BaseSlottingUseCase struct {
	SlottingRepo repository.SlottingRepository
	OutboxRepo   OutboxSaver
	Uow          transaction.UnitOfWork
	Log          *zap.Logger
}

func (uc *BaseSlottingUseCase) emitOutboxEvent(ctx context.Context, tenantID, aggregateID uuid.UUID, aggregateType, eventType string, payloadData map[string]any) error {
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
// Update Aisle Congestion (POST /api/v1/wms/slotting/congestion)
// ==============================================================================

type UpdateCongestionInput struct {
	TenantID        uuid.UUID
	WarehouseID     uuid.UUID
	Aisle           string  `json:"aisle"`
	ActiveForklifts int     `json:"active_forklifts"`
	CongestionScore float64 `json:"congestion_score"`
}

type UpdateCongestionUseCase struct {
	BaseSlottingUseCase
}

func NewUpdateCongestionUseCase(base BaseSlottingUseCase) *UpdateCongestionUseCase {
	return &UpdateCongestionUseCase{base}
}

func (uc *UpdateCongestionUseCase) Execute(ctx context.Context, input UpdateCongestionInput) error {
	congestion := &domain.AisleCongestion{
		ID:              uuid.New(),
		TenantID:        input.TenantID,
		WarehouseID:     input.WarehouseID,
		Aisle:           input.Aisle,
		ActiveForklifts: input.ActiveForklifts,
		CongestionScore: input.CongestionScore,
		UpdatedAt:       time.Now().UTC(),
	}
	return uc.SlottingRepo.UpsertCongestion(ctx, congestion)
}

// ==============================================================================
// Get Congestion Map (GET /api/v1/wms/slotting/congestion)
// ==============================================================================

type GetCongestionInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
}

type GetCongestionOutput struct {
	Aisles []*domain.AisleCongestion `json:"aisles"`
}

type GetCongestionUseCase struct {
	BaseSlottingUseCase
}

func NewGetCongestionUseCase(base BaseSlottingUseCase) *GetCongestionUseCase {
	return &GetCongestionUseCase{base}
}

func (uc *GetCongestionUseCase) Execute(ctx context.Context, input GetCongestionInput) (*GetCongestionOutput, error) {
	list, err := uc.SlottingRepo.ListCongestion(ctx, input.TenantID, input.WarehouseID)
	if err != nil {
		return nil, err
	}
	return &GetCongestionOutput{Aisles: list}, nil
}

// ==============================================================================
// Upsert Product Slotting Attribute (POST /api/v1/wms/slotting/product-attributes)
// ==============================================================================

type UpsertProductSlottingInput struct {
	TenantID       uuid.UUID
	ProductID      uuid.UUID `json:"product_id"`
	IsHazmat       bool      `json:"is_hazmat"`
	HazmatClass    *string   `json:"hazmat_class"`
	MinTemperature *float64  `json:"min_temperature"`
	MaxTemperature *float64  `json:"max_temperature"`
}

type UpsertProductSlottingUseCase struct {
	BaseSlottingUseCase
}

func NewUpsertProductSlottingUseCase(base BaseSlottingUseCase) *UpsertProductSlottingUseCase {
	return &UpsertProductSlottingUseCase{base}
}

func (uc *UpsertProductSlottingUseCase) Execute(ctx context.Context, input UpsertProductSlottingInput) error {
	attr := &domain.ProductSlottingAttribute{
		ID:             uuid.New(),
		TenantID:       input.TenantID,
		ProductID:      input.ProductID,
		IsHazmat:       input.IsHazmat,
		HazmatClass:    input.HazmatClass,
		MinTemperature: input.MinTemperature,
		MaxTemperature: input.MaxTemperature,
		UpdatedAt:      time.Now().UTC(),
	}
	return uc.SlottingRepo.UpsertProductSlottingAttribute(ctx, attr)
}
