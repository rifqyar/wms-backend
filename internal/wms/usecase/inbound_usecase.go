// Package usecase contains WMS business logic.
package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/pagination"
)

// GetInboundInput is the list query input.
type GetInboundInput struct {
	Page   pagination.Request
	Status domain.InboundStatus
}

// GetInboundOutput is the list result.
type GetInboundOutput struct {
	Inbounds []*domain.Inbound
	Total    int64
}

// GetInboundUseCase lists inbound shipments.
type GetInboundUseCase struct {
	repo repository.InboundRepository
}

func NewGetInboundUseCase(repo repository.InboundRepository) *GetInboundUseCase {
	return &GetInboundUseCase{repo: repo}
}

func (uc *GetInboundUseCase) Execute(ctx context.Context, input GetInboundInput) (*GetInboundOutput, error) {
	inbounds, total, err := uc.repo.List(ctx, input.Page, input.Status)
	if err != nil {
		return nil, err
	}
	return &GetInboundOutput{Inbounds: inbounds, Total: total}, nil
}

// ---- Create Inbound ----------------------------------------------------

type CreateInboundLineInput struct {
	SKU         string
	ProductID   string
	ProductName string
	ExpectedQty float64
	UOM         string
	LotNumber   string
	ExpiryDate  *time.Time
}

type CreateInboundInput struct {
	SupplierID      string
	SupplierName    string
	PurchaseOrderID string
	ExpectedDate    *time.Time
	DockDoor        string
	Notes           string
	Lines           []CreateInboundLineInput
}

type CreateInboundOutput struct {
	Inbound *domain.Inbound
}

// CreateInboundUseCase creates a new inbound shipment (ASN).
type CreateInboundUseCase struct {
	repo repository.InboundRepository
}

func NewCreateInboundUseCase(repo repository.InboundRepository) *CreateInboundUseCase {
	return &CreateInboundUseCase{repo: repo}
}

func (uc *CreateInboundUseCase) Execute(ctx context.Context, input CreateInboundInput) (*CreateInboundOutput, error) {
	tenantID := shared.MustTenantID(ctx)
	warehouseID := shared.WarehouseIDFrom(ctx)
	userID := shared.UserIDFrom(ctx)

	if len(input.Lines) == 0 {
		return nil, apperr.ErrBadRequest("inbound must have at least one line")
	}

	inbound := &domain.Inbound{
		BaseAggregate:   shared.NewBaseAggregate(tenantID, warehouseID, userID),
		ASNNumber:       fmt.Sprintf("ASN-%d", time.Now().UTC().UnixMilli()),
		Status:          domain.InboundStatusScheduled,
		SupplierID:      input.SupplierID,
		SupplierName:    input.SupplierName,
		PurchaseOrderID: input.PurchaseOrderID,
		ExpectedDate:    input.ExpectedDate,
		DockDoor:        input.DockDoor,
		Notes:           input.Notes,
	}

	for i, l := range input.Lines {
		inbound.Lines = append(inbound.Lines, domain.InboundLine{
			ID:          uuid.NewString(),
			InboundID:   inbound.ID.String(),
			TenantID:    tenantID,
			LineNumber:  i + 1,
			SKU:         l.SKU,
			ProductID:   l.ProductID,
			ProductName: l.ProductName,
			ExpectedQty: l.ExpectedQty,
			UOM:         l.UOM,
			LotNumber:   l.LotNumber,
			ExpiryDate:  l.ExpiryDate,
			CreatedAt:   time.Now().UTC(),
		})
	}

	if err := uc.repo.Save(ctx, inbound); err != nil {
		return nil, apperr.ErrInternal("failed to create inbound").WithCause(err)
	}
	return &CreateInboundOutput{Inbound: inbound}, nil
}
