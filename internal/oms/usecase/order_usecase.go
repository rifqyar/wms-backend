// Package usecase contains OMS business logic.
package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	master_domain "github.com/rifqyar/wms-backend/internal/master/domain"
	"github.com/rifqyar/wms-backend/internal/oms/domain"
	"github.com/rifqyar/wms-backend/internal/oms/repository"
	shared_domain "github.com/rifqyar/wms-backend/internal/shared/domain"
	wms_domain "github.com/rifqyar/wms-backend/internal/wms/domain"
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

func (uc *GetOrderByIDUseCase) ExecuteByRef(ctx context.Context, tenantID uuid.UUID, ref string) (*domain.SalesOrder, error) {
	if orderID, err := uuid.Parse(strings.TrimSpace(ref)); err == nil {
		return uc.orderRepo.FindByID(ctx, tenantID, orderID)
	}
	return uc.orderRepo.FindByOrderNumber(ctx, tenantID, strings.TrimSpace(ref))
}

// ---- Create Sales Order ------------------------------------------------------

type CreateSalesOrderLineInput struct {
	ProductID   *uuid.UUID
	ProductCode string
	Quantity    float64
	UnitPrice   float64
	Discount    float64
	TaxAmount   float64
}

type CreateSalesOrderInput struct {
	TenantID          uuid.UUID
	WarehouseID       *uuid.UUID
	WarehouseCode     string
	CustomerID        *uuid.UUID
	CustomerCode      string
	SoldToID          *uuid.UUID
	SoldToCode        string
	ShipToID          *uuid.UUID
	ShipToCode        string
	BillToID          *uuid.UUID
	BillToCode        string
	RequestedShipDate *time.Time
	SLADeadline       *time.Time
	PriorityLevel     *domain.PriorityLevel
	DeliveryAddress   []byte
	BillingAddress    []byte
	Lines             []CreateSalesOrderLineInput
	CreatedBy         *uuid.UUID
}

type CreateSalesOrderOutput struct {
	OrderID uuid.UUID
	OrderNo string
}

type CreateSalesOrderUseCase struct {
	uow        transaction.UnitOfWork
	orderRepo  repository.OrderRepository
	lookupRepo repository.MasterLookupRepository
	log        *zap.Logger
}

func NewCreateSalesOrderUseCase(
	uow transaction.UnitOfWork,
	orderRepo repository.OrderRepository,
	lookupRepo repository.MasterLookupRepository,
	log *zap.Logger,
) *CreateSalesOrderUseCase {
	return &CreateSalesOrderUseCase{
		uow:        uow,
		orderRepo:  orderRepo,
		lookupRepo: lookupRepo,
		log:        log,
	}
}

func (uc *CreateSalesOrderUseCase) Execute(ctx context.Context, input CreateSalesOrderInput) (*CreateSalesOrderOutput, error) {
	if len(input.Lines) == 0 {
		return nil, apperr.ErrBadRequest("order must have at least one line")
	}
	if input.CustomerID == nil && strings.TrimSpace(input.CustomerCode) == "" {
		return nil, apperr.ErrBadRequest("customer_code is required")
	}

	customer, err := uc.resolveCustomer(ctx, input)
	if err != nil {
		return nil, err
	}
	warehouse, err := uc.resolveWarehouse(ctx, input)
	if err != nil {
		return nil, err
	}

	priority := domain.PriorityNormal
	if input.PriorityLevel != nil {
		priority = *input.PriorityLevel
	}

	order := &domain.SalesOrder{
		ID:                uuid.New(),
		TenantID:          input.TenantID,
		WarehouseID:       nil,
		OrderNo:           generateSalesOrderNo(time.Now().UTC()),
		OrderStatus:       domain.OrderStatusDraft,
		CustomerID:        customer.ID,
		CustomerCode:      customer.CustomerCode,
		SoldToID:          input.SoldToID,
		SoldToCode:        input.SoldToCode,
		ShipToID:          input.ShipToID,
		ShipToCode:        input.ShipToCode,
		BillToID:          input.BillToID,
		BillToCode:        input.BillToCode,
		OrderDate:         time.Now().UTC(),
		RequestedShipDate: input.RequestedShipDate,
		PriorityLevel:     priority,
		SLADeadline:       input.SLADeadline,
		DeliveryAddress:   input.DeliveryAddress,
		BillingAddress:    input.BillingAddress,
		CreatedBy:         input.CreatedBy,
	}
	if warehouse != nil {
		order.WarehouseID = &warehouse.ID
	}

	for i, l := range input.Lines {
		product, err := uc.resolveProduct(ctx, input.TenantID, l)
		if err != nil {
			return nil, err
		}
		snapshot, _ := json.Marshal(map[string]any{
			"sku_code": product.SKUCode,
			"sku_name": product.SKUName,
			"uom":      product.UOM,
		})
		order.Details = append(order.Details, domain.SalesOrderDetail{
			ID:              uuid.New(),
			SalesOrderID:    order.ID,
			TenantID:        input.TenantID,
			LineNo:          i + 1,
			ProductID:       product.ID,
			OrderedQty:      l.Quantity,
			LineStatus:      domain.LineStatusOpen,
			ProductSnapshot: snapshot,
			UnitPrice:       l.UnitPrice,
			DiscountAmount:  l.Discount,
			TaxAmount:       l.TaxAmount,
		})
	}

	// Use UnitOfWork to save Order + Publish Event
	err = uc.uow.Do(ctx, func(txCtx context.Context) error {
		if err := uc.orderRepo.Save(txCtx, order); err != nil {
			return err
		}

		eventPayload, _ := json.Marshal(map[string]any{
			"tenant_id":     input.TenantID,
			"order_id":      order.ID,
			"customer_id":   customer.ID,
			"customer_code": customer.CustomerCode,
			"order_no":      order.OrderNo,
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

	return &CreateSalesOrderOutput{OrderID: order.ID, OrderNo: order.OrderNo}, nil
}

func (uc *CreateSalesOrderUseCase) resolveCustomer(ctx context.Context, input CreateSalesOrderInput) (*master_domain.Customer, error) {
	if strings.TrimSpace(input.CustomerCode) != "" {
		return uc.lookupRepo.FindCustomerByCode(ctx, input.TenantID, input.CustomerCode)
	}
	return uc.lookupRepo.FindCustomerByID(ctx, input.TenantID, *input.CustomerID)
}

func (uc *CreateSalesOrderUseCase) resolveWarehouse(ctx context.Context, input CreateSalesOrderInput) (*shared_domain.Warehouse, error) {
	if strings.TrimSpace(input.WarehouseCode) != "" {
		return uc.lookupRepo.FindWarehouseByCode(ctx, input.TenantID, input.WarehouseCode)
	}
	if input.WarehouseID != nil {
		return uc.lookupRepo.FindWarehouseByID(ctx, input.TenantID, *input.WarehouseID)
	}
	return nil, nil
}

func (uc *CreateSalesOrderUseCase) resolveProduct(ctx context.Context, tenantID uuid.UUID, line CreateSalesOrderLineInput) (*master_domain.Product, error) {
	if line.Quantity <= 0 {
		return nil, apperr.ErrValidation("line quantity must be greater than zero")
	}
	if strings.TrimSpace(line.ProductCode) != "" {
		return uc.lookupRepo.FindProductBySKU(ctx, tenantID, line.ProductCode)
	}
	if line.ProductID != nil {
		return uc.lookupRepo.FindProductByID(ctx, tenantID, *line.ProductID)
	}
	return nil, apperr.ErrBadRequest("product_code is required for every line")
}

func generateSalesOrderNo(now time.Time) string {
	return fmt.Sprintf("SO-%s-%06d", now.Format("20060102-150405"), now.Nanosecond()/1000)
}

// ---- Update / Workflow Sales Order --------------------------------------

type UpdateSalesOrderInput struct {
	TenantID          uuid.UUID
	OrderRef          string
	WarehouseID       *uuid.UUID
	WarehouseCode     string
	CustomerID        *uuid.UUID
	CustomerCode      string
	SoldToID          *uuid.UUID
	SoldToCode        string
	ShipToID          *uuid.UUID
	ShipToCode        string
	BillToID          *uuid.UUID
	BillToCode        string
	RequestedShipDate *time.Time
	SLADeadline       *time.Time
	PriorityLevel     *domain.PriorityLevel
	DeliveryAddress   []byte
	BillingAddress    []byte
	Lines             []CreateSalesOrderLineInput
	UpdatedBy         *uuid.UUID
}

type UpdateSalesOrderUseCase struct {
	uow        transaction.UnitOfWork
	orderRepo  repository.OrderRepository
	lookupRepo repository.MasterLookupRepository
	log        *zap.Logger
}

func NewUpdateSalesOrderUseCase(
	uow transaction.UnitOfWork,
	orderRepo repository.OrderRepository,
	lookupRepo repository.MasterLookupRepository,
	log *zap.Logger,
) *UpdateSalesOrderUseCase {
	return &UpdateSalesOrderUseCase{uow: uow, orderRepo: orderRepo, lookupRepo: lookupRepo, log: log}
}

func (uc *UpdateSalesOrderUseCase) Execute(ctx context.Context, input UpdateSalesOrderInput) (*domain.SalesOrder, error) {
	var updated *domain.SalesOrder
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		order, err := findSalesOrderByRef(txCtx, uc.orderRepo, input.TenantID, input.OrderRef)
		if err != nil {
			return err
		}
		if order.OrderStatus != domain.OrderStatusDraft {
			return apperr.ErrBadRequest("sales order can only be updated while draft")
		}

		if input.CustomerID != nil || strings.TrimSpace(input.CustomerCode) != "" {
			customer, err := resolveCustomerWithRepo(txCtx, uc.lookupRepo, CreateSalesOrderInput{TenantID: input.TenantID, CustomerID: input.CustomerID, CustomerCode: input.CustomerCode})
			if err != nil {
				return err
			}
			order.CustomerID = customer.ID
			order.CustomerCode = customer.CustomerCode
		}
		if input.WarehouseID != nil || strings.TrimSpace(input.WarehouseCode) != "" {
			warehouse, err := resolveWarehouseWithRepo(txCtx, uc.lookupRepo, CreateSalesOrderInput{TenantID: input.TenantID, WarehouseID: input.WarehouseID, WarehouseCode: input.WarehouseCode})
			if err != nil {
				return err
			}
			if warehouse != nil {
				order.WarehouseID = &warehouse.ID
			}
		}
		if input.RequestedShipDate != nil {
			order.RequestedShipDate = input.RequestedShipDate
		}
		if input.SLADeadline != nil {
			order.SLADeadline = input.SLADeadline
		}
		if input.PriorityLevel != nil {
			order.PriorityLevel = *input.PriorityLevel
		}
		if input.DeliveryAddress != nil {
			order.DeliveryAddress = input.DeliveryAddress
		}
		if input.BillingAddress != nil {
			order.BillingAddress = input.BillingAddress
		}
		if input.SoldToID != nil {
			order.SoldToID = input.SoldToID
		}
		if input.SoldToCode != "" {
			order.SoldToCode = input.SoldToCode
		}
		if input.ShipToID != nil {
			order.ShipToID = input.ShipToID
		}
		if input.ShipToCode != "" {
			order.ShipToCode = input.ShipToCode
		}
		if input.BillToID != nil {
			order.BillToID = input.BillToID
		}
		if input.BillToCode != "" {
			order.BillToCode = input.BillToCode
		}

		if err := uc.orderRepo.Update(txCtx, order); err != nil {
			return err
		}
		if input.Lines != nil {
			details, err := uc.buildDetails(txCtx, input.TenantID, order.ID, input.Lines)
			if err != nil {
				return err
			}
			if err := uc.orderRepo.ReplaceSalesOrderDetails(txCtx, input.TenantID, order.ID, details); err != nil {
				return err
			}
		}
		if err := saveSalesOrderEvent(txCtx, input.TenantID, order.ID, "SalesOrderUpdatedEvent", map[string]any{
			"tenant_id":  input.TenantID,
			"order_id":   order.ID,
			"order_no":   order.OrderNo,
			"updated_by": input.UpdatedBy,
		}); err != nil {
			uc.log.Error("failed to create sales order updated outbox event", zap.Error(err))
		}
		refreshed, err := uc.orderRepo.FindByID(txCtx, input.TenantID, order.ID)
		if err != nil {
			return err
		}
		updated = refreshed
		return nil
	})
	return updated, err
}

func (uc *UpdateSalesOrderUseCase) buildDetails(ctx context.Context, tenantID, orderID uuid.UUID, lines []CreateSalesOrderLineInput) ([]domain.SalesOrderDetail, error) {
	if len(lines) == 0 {
		return nil, apperr.ErrBadRequest("order must have at least one line")
	}
	details := make([]domain.SalesOrderDetail, 0, len(lines))
	createUC := CreateSalesOrderUseCase{lookupRepo: uc.lookupRepo}
	for i, line := range lines {
		product, err := createUC.resolveProduct(ctx, tenantID, line)
		if err != nil {
			return nil, err
		}
		snapshot, _ := json.Marshal(map[string]any{"sku_code": product.SKUCode, "sku_name": product.SKUName, "uom": product.UOM})
		details = append(details, domain.SalesOrderDetail{
			ID:              uuid.New(),
			TenantID:        tenantID,
			SalesOrderID:    orderID,
			LineNo:          i + 1,
			ProductID:       product.ID,
			OrderedQty:      line.Quantity,
			LineStatus:      domain.LineStatusOpen,
			ProductSnapshot: snapshot,
			UnitPrice:       line.UnitPrice,
			DiscountAmount:  line.Discount,
			TaxAmount:       line.TaxAmount,
		})
	}
	return details, nil
}

type SalesOrderWorkflowInput struct {
	TenantID uuid.UUID
	OrderRef string
	UserID   *uuid.UUID
	Reason   string
}

type SalesOrderHoldInput struct {
	TenantID uuid.UUID
	OrderRef string
	UserID   *uuid.UUID
	HoldType domain.HoldType
	Reason   string
}

type SalesOrderWorkflowUseCase struct {
	uow       transaction.UnitOfWork
	orderRepo repository.OrderRepository
	log       *zap.Logger
}

func NewSalesOrderWorkflowUseCase(uow transaction.UnitOfWork, orderRepo repository.OrderRepository, log *zap.Logger) *SalesOrderWorkflowUseCase {
	return &SalesOrderWorkflowUseCase{uow: uow, orderRepo: orderRepo, log: log}
}

func (uc *SalesOrderWorkflowUseCase) Submit(ctx context.Context, input SalesOrderWorkflowInput) (*domain.SalesOrder, error) {
	return uc.transition(ctx, input, domain.OrderStatusDraft, domain.OrderStatusSubmitted, domain.ApprovalStatusPending, "SalesOrderSubmittedEvent", "submitted")
}

func (uc *SalesOrderWorkflowUseCase) Approve(ctx context.Context, input SalesOrderWorkflowInput) (*domain.SalesOrder, error) {
	return uc.transition(ctx, input, domain.OrderStatusSubmitted, domain.OrderStatusApproved, domain.ApprovalStatusApproved, "SalesOrderApprovedEvent", "approved")
}

func (uc *SalesOrderWorkflowUseCase) Cancel(ctx context.Context, input SalesOrderWorkflowInput) (*domain.SalesOrder, error) {
	var updated *domain.SalesOrder
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		order, err := findSalesOrderByRef(txCtx, uc.orderRepo, input.TenantID, input.OrderRef)
		if err != nil {
			return err
		}
		if !order.CanCancel() {
			return apperr.ErrBadRequest("sales order cannot be cancelled from current status")
		}
		oldStatus := int16(order.OrderStatus)
		now := time.Now().UTC()
		order.OrderStatus = domain.OrderStatusCancelled
		order.CancelledAt = &now
		order.CancelledBy = input.UserID
		order.CancelReason = strings.TrimSpace(input.Reason)
		if err := uc.orderRepo.Update(txCtx, order); err != nil {
			return err
		}
		if err := uc.orderRepo.CancelOutboundForSalesOrder(txCtx, input.TenantID, order.ID, input.UserID, order.CancelReason); err != nil {
			return err
		}
		if err := uc.recordHistory(txCtx, order, &oldStatus, int16(order.OrderStatus), input.UserID, "cancelled: "+order.CancelReason); err != nil {
			return err
		}
		if err := saveSalesOrderEvent(txCtx, input.TenantID, order.ID, "SalesOrderCancelledEvent", workflowPayload(input, order)); err != nil {
			uc.log.Error("failed to create sales order cancelled outbox event", zap.Error(err))
		}
		updated = order
		return nil
	})
	return updated, err
}

func (uc *SalesOrderWorkflowUseCase) PlaceHold(ctx context.Context, input SalesOrderHoldInput) (*domain.SalesOrder, error) {
	var updated *domain.SalesOrder
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		order, err := findSalesOrderByRef(txCtx, uc.orderRepo, input.TenantID, input.OrderRef)
		if err != nil {
			return err
		}
		if !canPlaceHold(order.OrderStatus) {
			return apperr.ErrBadRequest("sales order cannot be placed on hold from current status")
		}
		if _, err := uc.orderRepo.FindActiveHold(txCtx, input.TenantID, order.ID); err == nil {
			return apperr.ErrConflict("sales order already has an active hold")
		} else if !isNotFound(err) {
			return err
		}

		oldStatus := int16(order.OrderStatus)
		hold := &domain.OrderHold{
			ID:             uuid.New(),
			TenantID:       input.TenantID,
			SalesOrderID:   order.ID,
			HoldType:       input.HoldType,
			HoldReason:     strings.TrimSpace(input.Reason),
			PreviousStatus: &oldStatus,
			CreatedAt:      time.Now().UTC(),
		}
		if err := uc.orderRepo.SaveOrderHold(txCtx, hold); err != nil {
			return err
		}
		order.OrderStatus = domain.OrderStatusOnHold
		if err := uc.orderRepo.Update(txCtx, order); err != nil {
			return err
		}
		if err := uc.orderRepo.ReleaseOutboundAllocationsForHold(txCtx, input.TenantID, order.ID, input.UserID, hold.HoldReason); err != nil {
			return err
		}
		if err := uc.orderRepo.MarkSalesOrderLinesOnHold(txCtx, input.TenantID, order.ID); err != nil {
			return err
		}
		if err := uc.recordHistory(txCtx, order, &oldStatus, int16(domain.OrderStatusOnHold), input.UserID, "hold placed: "+hold.HoldReason); err != nil {
			return err
		}
		if err := saveSalesOrderEvent(txCtx, input.TenantID, order.ID, "SalesOrderPlacedOnHold", map[string]any{
			"tenant_id":       input.TenantID,
			"order_id":        order.ID,
			"order_no":        order.OrderNo,
			"hold_id":         hold.ID,
			"hold_type":       input.HoldType,
			"reason":          hold.HoldReason,
			"previous_status": oldStatus,
			"user_id":         input.UserID,
		}); err != nil {
			uc.log.Error("failed to create sales order hold outbox event", zap.Error(err))
		}
		refreshed, err := uc.orderRepo.FindByID(txCtx, input.TenantID, order.ID)
		if err != nil {
			return err
		}
		updated = refreshed
		return nil
	})
	return updated, err
}

func (uc *SalesOrderWorkflowUseCase) ReleaseHold(ctx context.Context, input SalesOrderWorkflowInput) (*domain.SalesOrder, error) {
	var updated *domain.SalesOrder
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		order, err := findSalesOrderByRef(txCtx, uc.orderRepo, input.TenantID, input.OrderRef)
		if err != nil {
			return err
		}
		if order.OrderStatus != domain.OrderStatusOnHold {
			return apperr.ErrBadRequest("sales order is not on hold")
		}
		hold, err := uc.orderRepo.FindActiveHold(txCtx, input.TenantID, order.ID)
		if err != nil {
			return err
		}

		newStatus := domain.OrderStatusSubmitted
		if hold.PreviousStatus != nil {
			newStatus = domain.OrderStatus(*hold.PreviousStatus)
		}
		oldStatus := int16(order.OrderStatus)
		if err := uc.orderRepo.ReleaseActiveHolds(txCtx, input.TenantID, order.ID, input.UserID, strings.TrimSpace(input.Reason)); err != nil {
			return err
		}
		if err := uc.orderRepo.UpdateSalesOrderStatus(txCtx, input.TenantID, order.ID, newStatus); err != nil {
			return err
		}
		order.OrderStatus = newStatus
		if err := uc.orderRepo.RestoreSalesOrderLinesAfterHold(txCtx, input.TenantID, order.ID); err != nil {
			return err
		}
		if err := uc.recordHistory(txCtx, order, &oldStatus, int16(newStatus), input.UserID, "hold released: "+strings.TrimSpace(input.Reason)); err != nil {
			return err
		}
		if err := saveSalesOrderEvent(txCtx, input.TenantID, order.ID, "SalesOrderHoldReleased", map[string]any{
			"tenant_id":  input.TenantID,
			"order_id":   order.ID,
			"order_no":   order.OrderNo,
			"hold_id":    hold.ID,
			"reason":     input.Reason,
			"new_status": newStatus,
			"user_id":    input.UserID,
		}); err != nil {
			uc.log.Error("failed to create sales order hold release outbox event", zap.Error(err))
		}
		refreshed, err := uc.orderRepo.FindByID(txCtx, input.TenantID, order.ID)
		if err != nil {
			return err
		}
		updated = refreshed
		return nil
	})
	return updated, err
}

func (uc *SalesOrderWorkflowUseCase) transition(ctx context.Context, input SalesOrderWorkflowInput, from, to domain.OrderStatus, approval domain.ApprovalStatus, eventType, verb string) (*domain.SalesOrder, error) {
	var updated *domain.SalesOrder
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		order, err := findSalesOrderByRef(txCtx, uc.orderRepo, input.TenantID, input.OrderRef)
		if err != nil {
			return err
		}
		if order.OrderStatus != from {
			return apperr.ErrBadRequest(fmt.Sprintf("sales order can only be %s from status %d", verb, from))
		}
		if len(order.Details) == 0 {
			return apperr.ErrBadRequest("sales order must have at least one line")
		}
		oldStatus := int16(order.OrderStatus)
		now := time.Now().UTC()
		order.OrderStatus = to
		order.ApprovalStatus = approval
		switch to {
		case domain.OrderStatusSubmitted:
			order.SubmittedAt = &now
		case domain.OrderStatusApproved:
			order.ApprovedAt = &now
			order.ApprovedBy = input.UserID
		}
		if err := uc.orderRepo.Update(txCtx, order); err != nil {
			return err
		}
		if err := uc.recordHistory(txCtx, order, &oldStatus, int16(to), input.UserID, verb); err != nil {
			return err
		}
		if err := saveSalesOrderEvent(txCtx, input.TenantID, order.ID, eventType, workflowPayload(input, order)); err != nil {
			uc.log.Error("failed to create sales order workflow outbox event", zap.Error(err))
		}
		updated = order
		return nil
	})
	return updated, err
}

func (uc *SalesOrderWorkflowUseCase) recordHistory(ctx context.Context, order *domain.SalesOrder, oldStatus *int16, newStatus int16, userID *uuid.UUID, remarks string) error {
	return uc.orderRepo.SaveStatusHistory(ctx, &domain.OrderStatusHistory{
		ID:           uuid.New(),
		TenantID:     order.TenantID,
		SalesOrderID: order.ID,
		OldStatus:    oldStatus,
		NewStatus:    newStatus,
		Remarks:      remarks,
		ChangedBy:    userID,
		ChangedAt:    time.Now().UTC(),
	})
}

func canPlaceHold(status domain.OrderStatus) bool {
	switch status {
	case domain.OrderStatusDraft,
		domain.OrderStatusSubmitted,
		domain.OrderStatusApproved,
		domain.OrderStatusAllocated,
		domain.OrderStatusPartiallyAllocated:
		return true
	default:
		return false
	}
}

func findSalesOrderByRef(ctx context.Context, repo repository.OrderRepository, tenantID uuid.UUID, ref string) (*domain.SalesOrder, error) {
	if orderID, err := uuid.Parse(strings.TrimSpace(ref)); err == nil {
		return repo.FindByID(ctx, tenantID, orderID)
	}
	return repo.FindByOrderNumber(ctx, tenantID, strings.TrimSpace(ref))
}

func resolveCustomerWithRepo(ctx context.Context, repo repository.MasterLookupRepository, input CreateSalesOrderInput) (*master_domain.Customer, error) {
	if strings.TrimSpace(input.CustomerCode) != "" {
		return repo.FindCustomerByCode(ctx, input.TenantID, input.CustomerCode)
	}
	return repo.FindCustomerByID(ctx, input.TenantID, *input.CustomerID)
}

func resolveWarehouseWithRepo(ctx context.Context, repo repository.MasterLookupRepository, input CreateSalesOrderInput) (*shared_domain.Warehouse, error) {
	if strings.TrimSpace(input.WarehouseCode) != "" {
		return repo.FindWarehouseByCode(ctx, input.TenantID, input.WarehouseCode)
	}
	if input.WarehouseID != nil {
		return repo.FindWarehouseByID(ctx, input.TenantID, *input.WarehouseID)
	}
	return nil, nil
}

func workflowPayload(input SalesOrderWorkflowInput, order *domain.SalesOrder) map[string]any {
	return map[string]any{
		"tenant_id": input.TenantID,
		"order_id":  order.ID,
		"order_no":  order.OrderNo,
		"user_id":   input.UserID,
		"reason":    input.Reason,
	}
}

func saveSalesOrderEvent(ctx context.Context, tenantID, orderID uuid.UUID, eventType string, payload map[string]any) error {
	eventPayload, _ := json.Marshal(payload)
	return transaction.GetTx(ctx, nil).Create(&int_domain.IntegrationOutbox{
		ID:            uuid.New(),
		TenantID:      tenantID,
		AggregateType: "SalesOrder",
		AggregateID:   orderID,
		EventType:     eventType,
		EventPayload:  eventPayload,
	}).Error
}

// ---- Soft Allocation ----------------------------------------------------

type AllocateSalesOrderInput struct {
	TenantID      uuid.UUID
	OrderRef      string
	WarehouseID   *uuid.UUID
	WarehouseCode string
	Strategy      *domain.AllocationStrategy
	AllocatedBy   *uuid.UUID
}

type AllocateSalesOrderLineResult struct {
	LineID       uuid.UUID
	ProductID    uuid.UUID
	OrderedQty   float64
	AllocatedQty float64
	BackorderQty float64
	LineStatus   domain.LineStatus
}

type AllocateSalesOrderOutput struct {
	OrderID          uuid.UUID
	OrderNo          string
	OrderStatus      domain.OrderStatus
	OutboundHeaderID *uuid.UUID
	Lines            []AllocateSalesOrderLineResult
}

type AllocateSalesOrderUseCase struct {
	uow        transaction.UnitOfWork
	orderRepo  repository.OrderRepository
	lookupRepo repository.MasterLookupRepository
	log        *zap.Logger
}

func NewAllocateSalesOrderUseCase(
	uow transaction.UnitOfWork,
	orderRepo repository.OrderRepository,
	lookupRepo repository.MasterLookupRepository,
	log *zap.Logger,
) *AllocateSalesOrderUseCase {
	return &AllocateSalesOrderUseCase{uow: uow, orderRepo: orderRepo, lookupRepo: lookupRepo, log: log}
}

func (uc *AllocateSalesOrderUseCase) Execute(ctx context.Context, input AllocateSalesOrderInput) (*AllocateSalesOrderOutput, error) {
	return nil, apperr.ErrBadRequest("sales order allocation is handled by Outbound Fulfillment allocation")

	strategy := domain.AllocationStrategyFIFO
	if input.Strategy != nil {
		strategy = *input.Strategy
	}

	var output *AllocateSalesOrderOutput
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		order, err := findSalesOrderByRef(txCtx, uc.orderRepo, input.TenantID, input.OrderRef)
		if err != nil {
			return err
		}
		if _, err := uc.orderRepo.FindActiveHold(txCtx, input.TenantID, order.ID); err == nil || order.OrderStatus == domain.OrderStatusOnHold {
			return apperr.ErrBadRequest("sales order is on hold and cannot be allocated")
		} else if !isNotFound(err) {
			return err
		}
		if order.OrderStatus != domain.OrderStatusApproved && order.OrderStatus != domain.OrderStatusPartiallyAllocated {
			return apperr.ErrBadRequest("sales order can only be allocated after approval")
		}
		if len(order.Details) == 0 {
			return apperr.ErrBadRequest("sales order must have at least one line")
		}

		warehouseID, err := uc.resolveAllocationWarehouse(txCtx, input, order)
		if err != nil {
			return err
		}

		oldStatus := int16(order.OrderStatus)
		outbound := &wms_domain.OutboundHeader{
			ID:             uuid.New(),
			TenantID:       input.TenantID,
			WarehouseID:    warehouseID,
			OutboundNo:     generateOutboundNo(time.Now().UTC()),
			OutboundStatus: wms_domain.OutboundStatusDraft,
			CustomerID:     &order.CustomerID,
			SalesOrderID:   &order.ID,
			ShipmentDate:   order.RequestedShipDate,
			CreatedBy:      input.AllocatedBy,
			CreatedAt:      time.Now().UTC(),
		}

		var allocations []domain.Allocation
		var results []AllocateSalesOrderLineResult
		fullyAllocated := true
		anyAllocated := false
		outboundLineNo := 1

		for idx := range order.Details {
			line := &order.Details[idx]
			remaining := line.OrderedQty - line.AllocatedQty
			if remaining <= 0 {
				results = append(results, lineAllocationResult(line))
				continue
			}

			available, err := uc.orderRepo.GetSoftAvailableQty(txCtx, input.TenantID, warehouseID, line.ProductID)
			if err != nil {
				return err
			}
			allocateQty := remaining
			if available < allocateQty {
				allocateQty = available
			}
			if allocateQty < 0 {
				allocateQty = 0
			}

			line.AllocatedQty += allocateQty
			line.BackorderQty = line.OrderedQty - line.AllocatedQty
			if line.BackorderQty < 0 {
				line.BackorderQty = 0
			}
			line.LineStatus = allocationLineStatus(line.AllocatedQty, line.OrderedQty)
			if line.BackorderQty > 0 {
				fullyAllocated = false
			}
			if allocateQty > 0 {
				anyAllocated = true
				detailID := line.ID
				allocations = append(allocations, domain.Allocation{
					ID:                 uuid.New(),
					TenantID:           input.TenantID,
					SalesOrderID:       order.ID,
					SalesOrderDetailID: &detailID,
					ProductID:          line.ProductID,
					WarehouseID:        warehouseID,
					AllocatedQty:       allocateQty,
					BackorderQty:       line.BackorderQty,
					AllocationStatus:   domain.AllocationStatusAllocated,
					AllocationStrategy: &strategy,
					OutboundHeaderID:   &outbound.ID,
					AllocatedAt:        time.Now().UTC(),
				})
				outbound.Details = append(outbound.Details, wms_domain.OutboundDetail{
					ID:                 uuid.New(),
					TenantID:           input.TenantID,
					OutboundHeaderID:   outbound.ID,
					LineNo:             outboundLineNo,
					ProductID:          line.ProductID,
					SalesOrderDetailID: &line.ID,
					OrderedQty:         allocateQty,
				})
				outboundLineNo++
			}
			if err := uc.orderRepo.UpdateSalesOrderDetailAllocation(txCtx, line); err != nil {
				return err
			}
			results = append(results, lineAllocationResult(line))
		}

		if !anyAllocated {
			return apperr.ErrInventoryConflict("no ATP inventory available for soft allocation")
		}

		if err := uc.orderRepo.CreateOutboundFromSalesOrder(txCtx, outbound); err != nil {
			return err
		}
		if err := uc.orderRepo.SaveAllocations(txCtx, allocations); err != nil {
			return err
		}

		newStatus := domain.OrderStatusAllocated
		if !fullyAllocated {
			newStatus = domain.OrderStatusPartiallyAllocated
		}
		if err := uc.orderRepo.UpdateSalesOrderStatus(txCtx, input.TenantID, order.ID, newStatus); err != nil {
			return err
		}
		order.OrderStatus = newStatus

		if err := uc.orderRepo.SaveStatusHistory(txCtx, &domain.OrderStatusHistory{
			ID:           uuid.New(),
			TenantID:     input.TenantID,
			SalesOrderID: order.ID,
			OldStatus:    &oldStatus,
			NewStatus:    int16(newStatus),
			Remarks:      "soft allocated ATP at warehouse level",
			ChangedBy:    input.AllocatedBy,
			ChangedAt:    time.Now().UTC(),
		}); err != nil {
			return err
		}
		if err := saveSalesOrderEvent(txCtx, input.TenantID, order.ID, "SalesOrderSoftAllocatedEvent", map[string]any{
			"tenant_id":          input.TenantID,
			"warehouse_id":       warehouseID,
			"order_id":           order.ID,
			"order_no":           order.OrderNo,
			"order_status":       newStatus,
			"outbound_header_id": outbound.ID,
			"hard_allocation":    false,
		}); err != nil {
			uc.log.Error("failed to create sales order soft allocation event", zap.Error(err))
		}

		output = &AllocateSalesOrderOutput{
			OrderID:          order.ID,
			OrderNo:          order.OrderNo,
			OrderStatus:      newStatus,
			OutboundHeaderID: &outbound.ID,
			Lines:            results,
		}
		return nil
	})
	return output, err
}

func (uc *AllocateSalesOrderUseCase) resolveAllocationWarehouse(ctx context.Context, input AllocateSalesOrderInput, order *domain.SalesOrder) (uuid.UUID, error) {
	if strings.TrimSpace(input.WarehouseCode) != "" {
		warehouse, err := uc.lookupRepo.FindWarehouseByCode(ctx, input.TenantID, input.WarehouseCode)
		if err != nil {
			return uuid.Nil, err
		}
		return warehouse.ID, nil
	}
	if input.WarehouseID != nil {
		warehouse, err := uc.lookupRepo.FindWarehouseByID(ctx, input.TenantID, *input.WarehouseID)
		if err != nil {
			return uuid.Nil, err
		}
		return warehouse.ID, nil
	}
	if order.WarehouseID != nil {
		return *order.WarehouseID, nil
	}
	return uuid.Nil, apperr.ErrBadRequest("warehouse_code is required for allocation")
}

func allocationLineStatus(allocated, ordered float64) domain.LineStatus {
	if allocated <= 0 {
		return domain.LineStatusBackordered
	}
	if allocated >= ordered {
		return domain.LineStatusAllocated
	}
	return domain.LineStatusPartiallyAllocated
}

func lineAllocationResult(line *domain.SalesOrderDetail) AllocateSalesOrderLineResult {
	return AllocateSalesOrderLineResult{
		LineID:       line.ID,
		ProductID:    line.ProductID,
		OrderedQty:   line.OrderedQty,
		AllocatedQty: line.AllocatedQty,
		BackorderQty: line.BackorderQty,
		LineStatus:   line.LineStatus,
	}
}

func generateOutboundNo(now time.Time) string {
	return fmt.Sprintf("OBD-%s-%06d", now.Format("20060102-150405"), now.Nanosecond()/1000)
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
	UnitPrice float64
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
			UnitPrice:       l.UnitPrice,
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
			"po_no":             order.PONo,
		})
		outboxEvent := &int_domain.IntegrationOutbox{
			ID:            uuid.New(),
			TenantID:      input.TenantID,
			AggregateType: "PurchaseOrder",
			AggregateID:   order.ID,
			EventType:     EventPurchaseOrderCreated,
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
func (uc *SalesOrderWorkflowUseCase) EvaluateSalesOrderCompletion(ctx context.Context, tenantID uuid.UUID, orderID uuid.UUID) error {
	return uc.uow.Do(ctx, func(txCtx context.Context) error {
		order, err := uc.orderRepo.FindByID(txCtx, tenantID, orderID)
		if err != nil {
			return err
		}
		if order.OrderStatus == domain.OrderStatusCompleted || order.OrderStatus == domain.OrderStatusCancelled {
			return nil
		}
		// Enterprise Rule: Sales Order is considered completed if it is delivered AND fully paid
		// In a multi-tenant system, this would be driven by a TenantConfig (e.g. require_payment_before_completion)
		isDelivered := order.OrderStatus == domain.OrderStatusDelivered
		isPaid := order.PaymentStatus == domain.PaymentStatusPaid
		
		if isDelivered && isPaid {
			if err := uc.orderRepo.UpdateSalesOrderStatus(txCtx, tenantID, order.ID, domain.OrderStatusCompleted); err != nil {
				return err
			}
			payloadBytes, _ := json.Marshal(map[string]any{"reason": "enterprise_auto_completion"})
			outboxEvent := &int_domain.IntegrationOutbox{
				ID:            uuid.New(),
				TenantID:      tenantID,
				AggregateType: "SalesOrder",
				AggregateID:   order.ID,
				EventType:     "SalesOrderCompleted",
				EventPayload:  payloadBytes,
			}
			if err := transaction.GetTx(txCtx, nil).Create(outboxEvent).Error; err != nil {
				uc.log.Error("failed to create sales order completed outbox event", zap.Error(err))
			}
		}
		return nil
	})
}


