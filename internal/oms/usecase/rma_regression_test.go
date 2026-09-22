package usecase

import (
	"context"
	"testing"

	"github.com/google/uuid"
	invDomain "github.com/rifqyar/wms-backend/internal/inventory/domain"
	invRepo "github.com/rifqyar/wms-backend/internal/inventory/repository"
	"github.com/rifqyar/wms-backend/internal/oms/domain"
	"github.com/rifqyar/wms-backend/internal/oms/repository"
	"go.uber.org/zap"
)

type rmaOrderRepo struct {
	repository.OrderRepository

	order   *domain.ReturnOrder
	updates []*domain.ReturnOrder
}

func (r *rmaOrderRepo) FindReturnOrderByID(ctx context.Context, tenantID, returnID uuid.UUID) (*domain.ReturnOrder, error) {
	if r.order == nil || r.order.TenantID != tenantID || r.order.ID != returnID {
		return nil, nil
	}
	return r.order, nil
}

func (r *rmaOrderRepo) UpdateReturnOrder(ctx context.Context, order *domain.ReturnOrder) error {
	r.updates = append(r.updates, order)
	r.order = order
	return nil
}

type movementRecorder struct {
	invRepo.MovementRepository

	movements []*invDomain.InventoryMovement
}

func (r *movementRecorder) Append(ctx context.Context, movement *invDomain.InventoryMovement) error {
	r.movements = append(r.movements, movement)
	return nil
}

func TestInspectRMAClassifiesGoodReturnAsAccepted(t *testing.T) {
	tenantID := uuid.New()
	returnID := uuid.New()
	detailID := uuid.New()
	repo := &rmaOrderRepo{order: &domain.ReturnOrder{
		ID:           returnID,
		TenantID:     tenantID,
		ReturnStatus: domain.RMAReceived,
		Details: []domain.ReturnOrderDetail{{
			ID:          detailID,
			TenantID:    tenantID,
			ReceivedQty: 2,
		}},
	}}

	order, err := NewInspectRMAUseCase(workflowNoopUOW{}, repo, zap.NewNop()).Execute(context.Background(), InspectRMAInput{
		TenantID: tenantID,
		ReturnID: returnID,
		Lines: []InspectRMALineInput{{
			ReturnOrderDetailID: detailID,
			AcceptedQty:         2,
		}},
	})
	if err != nil {
		t.Fatalf("InspectRMA good return error = %v", err)
	}
	if order.ReturnStatus != domain.RMAAccepted {
		t.Fatalf("status = %v, want accepted", order.ReturnStatus)
	}
	if order.Details[0].AcceptedQty != 2 || order.Details[0].RejectedQty != 0 {
		t.Fatalf("detail = %#v, want accepted 2 rejected 0", order.Details[0])
	}
}

func TestInspectRMAClassifiesDamagedReturnAsPartiallyAccepted(t *testing.T) {
	tenantID := uuid.New()
	returnID := uuid.New()
	detailID := uuid.New()
	repo := &rmaOrderRepo{order: &domain.ReturnOrder{
		ID:           returnID,
		TenantID:     tenantID,
		ReturnStatus: domain.RMAReceived,
		Details: []domain.ReturnOrderDetail{{
			ID:          detailID,
			TenantID:    tenantID,
			ReceivedQty: 3,
		}},
	}}

	order, err := NewInspectRMAUseCase(workflowNoopUOW{}, repo, zap.NewNop()).Execute(context.Background(), InspectRMAInput{
		TenantID: tenantID,
		ReturnID: returnID,
		Lines: []InspectRMALineInput{{
			ReturnOrderDetailID: detailID,
			AcceptedQty:         1,
			RejectedQty:         2,
		}},
	})
	if err != nil {
		t.Fatalf("InspectRMA damaged return error = %v", err)
	}
	if order.ReturnStatus != domain.RMAPartiallyAccepted {
		t.Fatalf("status = %v, want partially accepted", order.ReturnStatus)
	}
	if order.Details[0].AcceptedQty != 1 || order.Details[0].RejectedQty != 2 {
		t.Fatalf("detail = %#v, want accepted 1 rejected 2", order.Details[0])
	}
}

func TestApplyDispositionPostsGoodAndDamagedReturnMovements(t *testing.T) {
	tenantID := uuid.New()
	warehouseID := uuid.New()
	returnID := uuid.New()
	goodDetailID := uuid.New()
	damagedDetailID := uuid.New()
	goodProductID := uuid.New()
	damagedProductID := uuid.New()
	repo := &rmaOrderRepo{order: &domain.ReturnOrder{
		ID:           returnID,
		TenantID:     tenantID,
		ReturnNo:     "RMA-1001",
		ReturnStatus: domain.RMAInspection,
		Details: []domain.ReturnOrderDetail{
			{
				ID:          goodDetailID,
				TenantID:    tenantID,
				ProductID:   goodProductID,
				AcceptedQty: 2,
			},
			{
				ID:          damagedDetailID,
				TenantID:    tenantID,
				ProductID:   damagedProductID,
				AcceptedQty: 1,
			},
		},
	}}
	movements := &movementRecorder{}

	out, err := NewApplyDispositionUseCase(workflowNoopUOW{}, repo, nil, movements, zap.NewNop()).Execute(context.Background(), ApplyDispositionInput{
		TenantID:    tenantID,
		ReturnID:    returnID,
		WarehouseID: warehouseID,
		Lines: []DispositionLineInput{
			{ReturnOrderDetailID: goodDetailID, DispositionCode: domain.DispositionRestock},
			{ReturnOrderDetailID: damagedDetailID, DispositionCode: domain.DispositionScrap},
		},
	})
	if err != nil {
		t.Fatalf("ApplyDisposition() error = %v", err)
	}
	if out.ReturnStatus != domain.RMACompleted {
		t.Fatalf("status = %v, want completed", out.ReturnStatus)
	}
	if len(movements.movements) != 2 {
		t.Fatalf("movement count = %d, want 2", len(movements.movements))
	}
	if movements.movements[0].InventoryStatus != invDomain.InventoryStatusAvailable ||
		movements.movements[0].MovementType != invDomain.MovementTypeInbound {
		t.Fatalf("good movement = %#v, want available inbound", movements.movements[0])
	}
	if movements.movements[1].MovementType != invDomain.MovementTypeGoodsIssue {
		t.Fatalf("damaged movement = %#v, want goods issue", movements.movements[1])
	}
}
