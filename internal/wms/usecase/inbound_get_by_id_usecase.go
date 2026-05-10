// Package usecase contains WMS business logic.
package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// ---- Get Inbound By ID --------------------------------------------------

type GetInboundByIDInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	InboundID   uuid.UUID
}

type GetInboundByIDOutput struct {
	Inbound *domain.InboundHeader
}

type GetInboundByIDUseCase struct {
	repo repository.InboundRepository
}

func NewGetInboundByIDUseCase(repo repository.InboundRepository) *GetInboundByIDUseCase {
	return &GetInboundByIDUseCase{repo: repo}
}

func (uc *GetInboundByIDUseCase) Execute(ctx context.Context, input GetInboundByIDInput) (*GetInboundByIDOutput, error) {
	if input.InboundID == uuid.Nil {
		return nil, apperr.ErrBadRequest("inbound_id is required")
	}

	inbound, err := uc.repo.FindByID(ctx, input.TenantID, input.WarehouseID, input.InboundID)
	if err != nil {
		return nil, err
	}
	return &GetInboundByIDOutput{Inbound: inbound}, nil
}
