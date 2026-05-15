// Package usecase contains OMS business logic.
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
	"github.com/rifqyar/wms-backend/internal/oms/domain"
	"github.com/rifqyar/wms-backend/internal/oms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// ---- Get Orders --------------------------------------------------------

type GetOrdersInput struct {
	TenantID uuid.UUID
	Limit    int
	Offset   int
	Status   *domain.OrderStatus
}

type GetOrdersOutput struct {
	Orders []*domain.SalesOrder
	Total  int64
}

type GetOrdersUseCase struct {
	orderRepo repository.OrderRepository
}

func NewGetOrdersUseCase(repo repository.OrderRepository) *GetOrdersUseCase {
	return &GetOrdersUseCase{orderRepo: repo}
}

func (uc *GetOrdersUseCase) Execute(ctx context.Context, input GetOrdersInput) (*GetOrdersOutput, error) {
	orders, total, err := uc.orderRepo.List(ctx, input.TenantID, input.Limit, input.Offset, input.Status)
	if err != nil {
		return nil, err
	}
	return &GetOrdersOutput{Orders: orders, Total: total}, nil
}

// ---- Get Order Detail --------------------------------------------------------

type GetOrderByIDUseCase struct {
	orderRepo repository.OrderRepository
}

func NewGetOrderByIDUseCase(repo repository.OrderRepository) *GetOrderByIDUseCase {
	return &GetOrderByIDUseCase{orderRepo: repo}
}

func (uc *GetOrderByIDUseCase) Execute(ctx context.Context, tenantID, orderID uuid.UUID) (*domain.SalesOrder, error) {
	return uc.orderRepo.FindByID(ctx, tenantID, orderID)
}

// ---- Create Sales Order ------------------------------------------------------

type CreateSalesOrderLineInput struct {
	ProductID uuid.UUID
	Quantity  float64
	UnitPrice float64
	Discount  float64
	TaxAmount float64
}

type CreateSalesOrderInput struct {
	TenantID          uuid.UUID
	CustomerID        uuid.UUID
	RequestedShipDate *time.Time
	SLADeadline       *time.Time
	Lines             []CreateSalesOrderLineInput
	CreatedBy         *uuid.UUID
}

type CreateSalesOrderOutput struct {
	OrderID uuid.UUID
}

type CreateSalesOrderUseCase struct {
	uow       transaction.UnitOfWork
	orderRepo repository.OrderRepository
	log       *zap.Logger
}

func NewCreateSalesOrderUseCase(
	uow transaction.UnitOfWork,
	orderRepo repository.OrderRepository,
	log *zap.Logger,
) *CreateSalesOrderUseCase {
	return &CreateSalesOrderUseCase{
		uow:       uow,
		orderRepo: orderRepo,
		log:       log,
	}
}

func (uc *CreateSalesOrderUseCase) Execute(ctx context.Context, input CreateSalesOrderInput) (*CreateSalesOrderOutput, error) {
	if len(input.Lines) == 0 {
		return nil, apperr.ErrBadRequest("order must have at least one line")
	}

	order := &domain.SalesOrder{
		ID:                uuid.New(),
		TenantID:          input.TenantID,
		OrderNo:           fmt.Sprintf("SO-%d", time.Now().UnixMilli()),
		OrderStatus:       domain.OrderStatusDraft,
		CustomerID:        input.CustomerID,
		OrderDate:         time.Now().UTC(),
		RequestedShipDate: input.RequestedShipDate,
		SLADeadline:       input.SLADeadline,
		CreatedBy:         input.CreatedBy,
	}

	for i, l := range input.Lines {
		order.Details = append(order.Details, domain.SalesOrderDetail{
			ID:             uuid.New(),
			SalesOrderID:   order.ID,
			TenantID:       input.TenantID,
			LineNo:         i + 1,
			ProductID:      l.ProductID,
			OrderedQty:     l.Quantity,
			UnitPrice:      l.UnitPrice,
			DiscountAmount: l.Discount,
			TaxAmount:      l.TaxAmount,
		})
	}

	// Use UnitOfWork to save Order + Publish Event
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		if err := uc.orderRepo.Save(txCtx, order); err != nil {
			return err
		}

		eventPayload, _ := json.Marshal(map[string]any{
			"tenant_id": input.TenantID,
			"order_id":  order.ID,
			"customer":  input.CustomerID,
		})

		outboxEvent := &int_domain.IntegrationOutbox{
			ID:            uuid.New(),
			TenantID:      input.TenantID,
			AggregateType: "SalesOrder",
			AggregateID:   order.ID,
			EventType:     "SalesOrderCreatedEvent",
			EventPayload:  eventPayload,
		}

		if err := transaction.GetTx(txCtx, nil).Create(outboxEvent).Error; err != nil {
			uc.log.Error("failed to create outbox event", zap.Error(err))
		}
		return nil
	})

	if err != nil {
		return nil, apperr.ErrInternal("failed to create sales order").WithCause(err)
	}

	return &CreateSalesOrderOutput{OrderID: order.ID}, nil
}

// ---- Purchase Orders ----------------------------------------------------

type GetPurchaseOrdersInput struct {
	TenantID uuid.UUID
	Limit    int
	Offset   int
	Status   *domain.POStatus
}

type GetPurchaseOrdersOutput struct {
	Orders []*domain.PurchaseOrder
	Total  int64
}

type GetPurchaseOrdersUseCase struct {
	orderRepo repository.OrderRepository
}

func NewGetPurchaseOrdersUseCase(repo repository.OrderRepository) *GetPurchaseOrdersUseCase {
	return &GetPurchaseOrdersUseCase{orderRepo: repo}
}

func (uc *GetPurchaseOrdersUseCase) Execute(ctx context.Context, input GetPurchaseOrdersInput) (*GetPurchaseOrdersOutput, error) {
	orders, total, err := uc.orderRepo.ListPurchaseOrders(ctx, input.TenantID, input.Limit, input.Offset, input.Status)
	if err != nil {
		return nil, err
	}
	return &GetPurchaseOrdersOutput{Orders: orders, Total: total}, nil
}

type GetPurchaseOrderByIDUseCase struct {
	orderRepo repository.OrderRepository
}

func NewGetPurchaseOrderByIDUseCase(repo repository.OrderRepository) *GetPurchaseOrderByIDUseCase {
	return &GetPurchaseOrderByIDUseCase{orderRepo: repo}
}

func (uc *GetPurchaseOrderByIDUseCase) Execute(ctx context.Context, tenantID, orderID uuid.UUID) (*domain.PurchaseOrder, error) {
	return uc.orderRepo.FindPurchaseOrderByID(ctx, tenantID, orderID)
}

type CreatePurchaseOrderLineInput struct {
	ProductID uuid.UUID
	Quantity  float64
}

type CreatePurchaseOrderInput struct {
	TenantID            uuid.UUID
	SupplierID          uuid.UUID
	ExpectedArrivalDate *time.Time
	Lines               []CreatePurchaseOrderLineInput
	CreatedBy           *uuid.UUID
}

type CreatePurchaseOrderOutput struct {
	PurchaseOrderID uuid.UUID
}

type CreatePurchaseOrderUseCase struct {
	uow       transaction.UnitOfWork
	orderRepo repository.OrderRepository
	log       *zap.Logger
}

func NewCreatePurchaseOrderUseCase(
	uow transaction.UnitOfWork,
	orderRepo repository.OrderRepository,
	log *zap.Logger,
) *CreatePurchaseOrderUseCase {
	return &CreatePurchaseOrderUseCase{
		uow:       uow,
		orderRepo: orderRepo,
		log:       log,
	}
}

func (uc *CreatePurchaseOrderUseCase) Execute(ctx context.Context, input CreatePurchaseOrderInput) (*CreatePurchaseOrderOutput, error) {
	if len(input.Lines) == 0 {
		return nil, apperr.ErrBadRequest("purchase order must have at least one line")
	}

	order := &domain.PurchaseOrder{
		ID:                  uuid.New(),
		TenantID:            input.TenantID,
		PONo:                fmt.Sprintf("PO-%d", time.Now().UnixMilli()),
		SupplierID:          input.SupplierID,
		POStatus:            domain.POStatusDraft,
		OrderDate:           time.Now().UTC(),
		ExpectedArrivalDate: input.ExpectedArrivalDate,
		CreatedBy:           input.CreatedBy,
	}

	for i, l := range input.Lines {
		order.Details = append(order.Details, domain.PurchaseOrderDetail{
			ID:              uuid.New(),
			TenantID:        input.TenantID,
			PurchaseOrderID: order.ID,
			LineNo:          i + 1,
			ProductID:       l.ProductID,
			OrderedQty:      l.Quantity,
			LineStatus:      domain.LineStatusPending,
		})
	}

	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		if err := uc.orderRepo.SavePurchaseOrder(txCtx, order); err != nil {
			return err
		}
		eventPayload, _ := json.Marshal(map[string]any{
			"tenant_id":         input.TenantID,
			"purchase_order_id": order.ID,
			"supplier_id":       input.SupplierID,
		})
		outboxEvent := &int_domain.IntegrationOutbox{
			ID:            uuid.New(),
			TenantID:      input.TenantID,
			AggregateType: "PurchaseOrder",
			AggregateID:   order.ID,
			EventType:     "PurchaseOrderCreatedEvent",
			EventPayload:  eventPayload,
		}
		if err := transaction.GetTx(txCtx, nil).Create(outboxEvent).Error; err != nil {
			uc.log.Error("failed to create purchase order outbox event", zap.Error(err))
		}
		return nil
	})
	if err != nil {
		return nil, apperr.ErrInternal("failed to create purchase order").WithCause(err)
	}

	return &CreatePurchaseOrderOutput{PurchaseOrderID: order.ID}, nil
}

type ConfirmPurchaseOrderInput struct {
	TenantID        uuid.UUID
	PurchaseOrderID uuid.UUID
	ConfirmedBy     *uuid.UUID
}

type ConfirmPurchaseOrderUseCase struct {
	uow       transaction.UnitOfWork
	orderRepo repository.OrderRepository
	log       *zap.Logger
}

func NewConfirmPurchaseOrderUseCase(
	uow transaction.UnitOfWork,
	orderRepo repository.OrderRepository,
	log *zap.Logger,
) *ConfirmPurchaseOrderUseCase {
	return &ConfirmPurchaseOrderUseCase{
		uow:       uow,
		orderRepo: orderRepo,
		log:       log,
	}
}

func (uc *ConfirmPurchaseOrderUseCase) Execute(ctx context.Context, input ConfirmPurchaseOrderInput) error {
	order, err := uc.orderRepo.FindPurchaseOrderByID(ctx, input.TenantID, input.PurchaseOrderID)
	if err != nil {
		return err
	}
	if order.POStatus != domain.POStatusDraft {
		return apperr.ErrBadRequest("purchase order can only be confirmed from draft status")
	}
	if len(order.Details) == 0 {
		return apperr.ErrBadRequest("purchase order must have at least one line before confirmation")
	}

	return uc.uow.Do(ctx, func(txCtx context.Context) error {
		if err := uc.orderRepo.UpdatePurchaseOrderStatus(txCtx, input.TenantID, input.PurchaseOrderID, domain.POStatusConfirmed); err != nil {
			return err
		}

		eventPayload, _ := json.Marshal(map[string]any{
			"tenant_id":         input.TenantID,
			"purchase_order_id": input.PurchaseOrderID,
			"confirmed_by":      input.ConfirmedBy,
		})
		outboxEvent := &int_domain.IntegrationOutbox{
			ID:            uuid.New(),
			TenantID:      input.TenantID,
			AggregateType: "PurchaseOrder",
			AggregateID:   input.PurchaseOrderID,
			EventType:     "PurchaseOrderConfirmedEvent",
			EventPayload:  eventPayload,
		}
		if err := transaction.GetTx(txCtx, nil).Create(outboxEvent).Error; err != nil {
			uc.log.Error("failed to create purchase order confirmed outbox event", zap.Error(err))
		}
		return nil
	})
}

// ---- Operational Read Models -----------------------------------------------

type ListAllocationsInput struct {
	TenantID     uuid.UUID
	Limit        int
	Offset       int
	SalesOrderID *uuid.UUID
	WarehouseID  *uuid.UUID
	Status       *domain.AllocationStatus
}

type ListAllocationsOutput struct {
	Rows  []*domain.Allocation
	Total int64
}

type ListAllocationsUseCase struct {
	orderRepo repository.OrderRepository
}

func NewListAllocationsUseCase(repo repository.OrderRepository) *ListAllocationsUseCase {
	return &ListAllocationsUseCase{orderRepo: repo}
}

func (uc *ListAllocationsUseCase) Execute(ctx context.Context, input ListAllocationsInput) (*ListAllocationsOutput, error) {
	rows, total, err := uc.orderRepo.ListAllocations(
		ctx,
		input.TenantID,
		input.Limit,
		input.Offset,
		input.SalesOrderID,
		input.WarehouseID,
		input.Status,
	)
	if err != nil {
		return nil, err
	}
	return &ListAllocationsOutput{Rows: rows, Total: total}, nil
}

type ListOrderStatusHistoryUseCase struct {
	orderRepo repository.OrderRepository
}

func NewListOrderStatusHistoryUseCase(repo repository.OrderRepository) *ListOrderStatusHistoryUseCase {
	return &ListOrderStatusHistoryUseCase{orderRepo: repo}
}

func (uc *ListOrderStatusHistoryUseCase) Execute(ctx context.Context, tenantID, orderID uuid.UUID) ([]*domain.OrderStatusHistory, error) {
	return uc.orderRepo.ListOrderStatusHistory(ctx, tenantID, orderID)
}

type ListReturnOrdersInput struct {
	TenantID uuid.UUID
	Limit    int
	Offset   int
	Status   *domain.ReturnStatus
}

type ListReturnOrdersOutput struct {
	Rows  []*domain.ReturnOrder
	Total int64
}

type ListReturnOrdersUseCase struct {
	orderRepo repository.OrderRepository
}

func NewListReturnOrdersUseCase(repo repository.OrderRepository) *ListReturnOrdersUseCase {
	return &ListReturnOrdersUseCase{orderRepo: repo}
}

func (uc *ListReturnOrdersUseCase) Execute(ctx context.Context, input ListReturnOrdersInput) (*ListReturnOrdersOutput, error) {
	rows, total, err := uc.orderRepo.ListReturnOrders(ctx, input.TenantID, input.Limit, input.Offset, input.Status)
	if err != nil {
		return nil, err
	}
	return &ListReturnOrdersOutput{Rows: rows, Total: total}, nil
}

type GetReturnOrderByIDUseCase struct {
	orderRepo repository.OrderRepository
}

func NewGetReturnOrderByIDUseCase(repo repository.OrderRepository) *GetReturnOrderByIDUseCase {
	return &GetReturnOrderByIDUseCase{orderRepo: repo}
}

func (uc *GetReturnOrderByIDUseCase) Execute(ctx context.Context, tenantID, returnID uuid.UUID) (*domain.ReturnOrder, error) {
	return uc.orderRepo.FindReturnOrderByID(ctx, tenantID, returnID)
}
