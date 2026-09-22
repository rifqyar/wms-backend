package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/oms/domain"
	"github.com/rifqyar/wms-backend/internal/oms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"go.uber.org/zap"
)

type workflowNoopUOW struct{}

func (workflowNoopUOW) Do(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type workflowOrderRepo struct {
	repository.OrderRepository

	order        *domain.SalesOrder
	activeHold   *domain.OrderHold
	savedHold    *domain.OrderHold
	history      []*domain.OrderStatusHistory
	updatedOrder *domain.SalesOrder

	cancelOutboundCalled  bool
	releaseForHoldCalled  bool
	markLinesOnHoldCalled bool
	releaseHoldsCalled    bool
	restoreLinesCalled    bool
	statusUpdates         []domain.OrderStatus
}

func (r *workflowOrderRepo) FindByID(ctx context.Context, tenantID, orderID uuid.UUID) (*domain.SalesOrder, error) {
	if r.order == nil || r.order.TenantID != tenantID || r.order.ID != orderID {
		return nil, apperr.ErrNotFound("sales order")
	}
	return r.order, nil
}

func (r *workflowOrderRepo) FindByOrderNumber(ctx context.Context, tenantID uuid.UUID, orderNumber string) (*domain.SalesOrder, error) {
	if r.order == nil || r.order.TenantID != tenantID || r.order.OrderNo != orderNumber {
		return nil, apperr.ErrNotFound("sales order")
	}
	return r.order, nil
}

func (r *workflowOrderRepo) Update(ctx context.Context, order *domain.SalesOrder) error {
	r.updatedOrder = order
	return nil
}

func (r *workflowOrderRepo) SaveStatusHistory(ctx context.Context, history *domain.OrderStatusHistory) error {
	r.history = append(r.history, history)
	return nil
}

func (r *workflowOrderRepo) SaveOrderHold(ctx context.Context, hold *domain.OrderHold) error {
	r.savedHold = hold
	return nil
}

func (r *workflowOrderRepo) FindActiveHold(ctx context.Context, tenantID, orderID uuid.UUID) (*domain.OrderHold, error) {
	if r.activeHold == nil {
		return nil, apperr.ErrNotFound("active order hold")
	}
	return r.activeHold, nil
}

func (r *workflowOrderRepo) ReleaseActiveHolds(ctx context.Context, tenantID, orderID uuid.UUID, releasedBy *uuid.UUID, releaseReason string) error {
	r.releaseHoldsCalled = true
	return nil
}

func (r *workflowOrderRepo) MarkSalesOrderLinesOnHold(ctx context.Context, tenantID, orderID uuid.UUID) error {
	r.markLinesOnHoldCalled = true
	return nil
}

func (r *workflowOrderRepo) ReleaseOutboundAllocationsForHold(ctx context.Context, tenantID, orderID uuid.UUID, heldBy *uuid.UUID, reason string) error {
	r.releaseForHoldCalled = true
	return nil
}

func (r *workflowOrderRepo) RestoreSalesOrderLinesAfterHold(ctx context.Context, tenantID, orderID uuid.UUID) error {
	r.restoreLinesCalled = true
	return nil
}

func (r *workflowOrderRepo) UpdateSalesOrderStatus(ctx context.Context, tenantID, orderID uuid.UUID, status domain.OrderStatus) error {
	r.statusUpdates = append(r.statusUpdates, status)
	if r.order != nil {
		r.order.OrderStatus = status
	}
	return nil
}

func (r *workflowOrderRepo) CancelOutboundForSalesOrder(ctx context.Context, tenantID, orderID uuid.UUID, cancelledBy *uuid.UUID, reason string) error {
	r.cancelOutboundCalled = true
	return nil
}

func newWorkflowUseCase(repo *workflowOrderRepo) *SalesOrderWorkflowUseCase {
	return NewSalesOrderWorkflowUseCase(workflowNoopUOW{}, repo, zap.NewNop())
}

func TestSalesOrderCancelReleasesOutboundAllocationAndRecordsHistory(t *testing.T) {
	tenantID := uuid.New()
	orderID := uuid.New()
	userID := uuid.New()
	repo := &workflowOrderRepo{order: &domain.SalesOrder{
		ID:          orderID,
		TenantID:    tenantID,
		OrderNo:     "SO-1001",
		OrderStatus: domain.OrderStatusAllocated,
	}}

	order, err := newWorkflowUseCase(repo).Cancel(context.Background(), SalesOrderWorkflowInput{
		TenantID: tenantID,
		OrderRef: orderID.String(),
		UserID:   &userID,
		Reason:   " customer cancelled ",
	})
	if err != nil {
		t.Fatalf("Cancel() error = %v", err)
	}
	if order.OrderStatus != domain.OrderStatusCancelled {
		t.Fatalf("status = %v, want cancelled", order.OrderStatus)
	}
	if !repo.cancelOutboundCalled {
		t.Fatal("expected outbound cancellation/allocation release to be called")
	}
	if len(repo.history) != 1 || repo.history[0].NewStatus != int16(domain.OrderStatusCancelled) {
		t.Fatalf("history = %#v, want one cancelled history", repo.history)
	}
	if repo.updatedOrder.CancelReason != "customer cancelled" {
		t.Fatalf("cancel reason = %q, want trimmed reason", repo.updatedOrder.CancelReason)
	}
}

func TestSalesOrderCancelRejectsShippedOrder(t *testing.T) {
	tenantID := uuid.New()
	orderID := uuid.New()
	repo := &workflowOrderRepo{order: &domain.SalesOrder{
		ID:          orderID,
		TenantID:    tenantID,
		OrderStatus: domain.OrderStatusShipped,
	}}

	_, err := newWorkflowUseCase(repo).Cancel(context.Background(), SalesOrderWorkflowInput{
		TenantID: tenantID,
		OrderRef: orderID.String(),
	})
	if err == nil {
		t.Fatal("Cancel() error = nil, want workflow violation")
	}
	if repo.cancelOutboundCalled {
		t.Fatal("outbound cancellation must not run for non-cancellable orders")
	}
}

func TestSalesOrderPlaceHoldReleasesAllocationAndMarksLines(t *testing.T) {
	tenantID := uuid.New()
	orderID := uuid.New()
	userID := uuid.New()
	repo := &workflowOrderRepo{order: &domain.SalesOrder{
		ID:          orderID,
		TenantID:    tenantID,
		OrderStatus: domain.OrderStatusAllocated,
	}}

	order, err := newWorkflowUseCase(repo).PlaceHold(context.Background(), SalesOrderHoldInput{
		TenantID: tenantID,
		OrderRef: orderID.String(),
		UserID:   &userID,
		HoldType: domain.HoldTypeInventory,
		Reason:   "stock audit",
	})
	if err != nil {
		t.Fatalf("PlaceHold() error = %v", err)
	}
	if order.OrderStatus != domain.OrderStatusOnHold {
		t.Fatalf("status = %v, want on-hold", order.OrderStatus)
	}
	if repo.savedHold == nil || repo.savedHold.PreviousStatus == nil || *repo.savedHold.PreviousStatus != int16(domain.OrderStatusAllocated) {
		t.Fatalf("saved hold = %#v, want previous allocated status", repo.savedHold)
	}
	if !repo.releaseForHoldCalled {
		t.Fatal("expected outbound allocation release for hold")
	}
	if !repo.markLinesOnHoldCalled {
		t.Fatal("expected order lines to be marked on hold")
	}
}

func TestSalesOrderReleaseHoldRestoresPreviousStatusAndLines(t *testing.T) {
	tenantID := uuid.New()
	orderID := uuid.New()
	prev := int16(domain.OrderStatusAllocated)
	repo := &workflowOrderRepo{
		order: &domain.SalesOrder{
			ID:          orderID,
			TenantID:    tenantID,
			OrderStatus: domain.OrderStatusOnHold,
		},
		activeHold: &domain.OrderHold{
			TenantID:       tenantID,
			SalesOrderID:   orderID,
			PreviousStatus: &prev,
		},
	}

	order, err := newWorkflowUseCase(repo).ReleaseHold(context.Background(), SalesOrderWorkflowInput{
		TenantID: tenantID,
		OrderRef: orderID.String(),
		Reason:   "released",
	})
	if err != nil {
		t.Fatalf("ReleaseHold() error = %v", err)
	}
	if order.OrderStatus != domain.OrderStatusAllocated {
		t.Fatalf("status = %v, want restored allocated status", order.OrderStatus)
	}
	if !repo.releaseHoldsCalled {
		t.Fatal("expected active holds to be released")
	}
	if !repo.restoreLinesCalled {
		t.Fatal("expected order lines to be restored after hold")
	}
	if len(repo.statusUpdates) != 1 || repo.statusUpdates[0] != domain.OrderStatusAllocated {
		t.Fatalf("status updates = %#v, want allocated", repo.statusUpdates)
	}
}

func TestSalesOrderCanCancelLifecycle(t *testing.T) {
	cancellable := []domain.OrderStatus{
		domain.OrderStatusDraft,
		domain.OrderStatusSubmitted,
		domain.OrderStatusApproved,
		domain.OrderStatusAllocated,
		domain.OrderStatusPartiallyAllocated,
	}
	for _, status := range cancellable {
		if !(&domain.SalesOrder{OrderStatus: status}).CanCancel() {
			t.Fatalf("status %v should be cancellable", status)
		}
	}

	notCancellable := []domain.OrderStatus{
		domain.OrderStatusPicking,
		domain.OrderStatusPacking,
		domain.OrderStatusShipped,
		domain.OrderStatusCompleted,
		domain.OrderStatusCancelled,
	}
	for _, status := range notCancellable {
		if (&domain.SalesOrder{OrderStatus: status}).CanCancel() {
			t.Fatalf("status %v should not be cancellable", status)
		}
	}
}

func TestReturnOrderLifecycleGuards(t *testing.T) {
	if !(&domain.ReturnOrder{ReturnStatus: domain.RMARequested}).CanApprove() {
		t.Fatal("requested RMA should be approvable")
	}
	if !(&domain.ReturnOrder{ReturnStatus: domain.RMAPendingApproval}).CanReject() {
		t.Fatal("pending approval RMA should be rejectable")
	}
	if !(&domain.ReturnOrder{ReturnStatus: domain.RMAApproved}).CanShip() {
		t.Fatal("approved RMA should be shippable")
	}
	if (&domain.ReturnOrder{ReturnStatus: domain.RMARequested}).CanShip() {
		t.Fatal("requested RMA should not be shippable")
	}
}

func TestSalesOrderDetailRemainingQtyNeverNegative(t *testing.T) {
	line := domain.SalesOrderDetail{OrderedQty: 5, DeliveredQty: 4, CancelledQty: 4}
	if got := line.RemainingQty(); got != 0 {
		t.Fatalf("RemainingQty() = %v, want 0", got)
	}
}

func TestWorkflowNotFoundErrorShape(t *testing.T) {
	repo := &workflowOrderRepo{}
	_, err := newWorkflowUseCase(repo).Cancel(context.Background(), SalesOrderWorkflowInput{
		TenantID: uuid.New(),
		OrderRef: uuid.New().String(),
	})
	if err == nil {
		t.Fatal("Cancel() error = nil, want not found")
	}
	var appErr *apperr.AppError
	if !errors.As(err, &appErr) || appErr.Code != apperr.CodeNotFound {
		t.Fatalf("error = %v, want not found AppError", err)
	}
}
