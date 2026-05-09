// Package usecase contains OMS business logic.
package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/oms/domain"
	"github.com/rifqyar/wms-backend/internal/oms/repository"
	"github.com/rifqyar/wms-backend/internal/shared"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/pagination"
)

// ---- Get Orders --------------------------------------------------------

type GetOrdersInput struct {
	Page   pagination.Request
	Status domain.OrderStatus
}

type GetOrdersOutput struct {
	Orders []*domain.Order
	Total  int64
}

// GetOrdersUseCase lists orders for the current tenant.
type GetOrdersUseCase struct {
	orderRepo repository.OrderRepository
}

func NewGetOrdersUseCase(repo repository.OrderRepository) *GetOrdersUseCase {
	return &GetOrdersUseCase{orderRepo: repo}
}

func (uc *GetOrdersUseCase) Execute(ctx context.Context, input GetOrdersInput) (*GetOrdersOutput, error) {
	orders, total, err := uc.orderRepo.List(ctx, input.Page, input.Status)
	if err != nil {
		return nil, err
	}
	return &GetOrdersOutput{Orders: orders, Total: total}, nil
}

// ---- Create Order ------------------------------------------------------

type CreateOrderLineInput struct {
	SKU         string
	ProductID   string
	ProductName string
	Quantity    float64
	UOM         string
	UnitPrice   float64
	TaxRate     float64
	LotNumber   string
}

type CreateOrderInput struct {
	OrderType    domain.OrderType
	CustomerID   string
	CustomerName string
	Currency     string
	Notes        string
	RequiredDate *time.Time
	Lines        []CreateOrderLineInput
	ExternalRef  string
}

type CreateOrderOutput struct {
	Order *domain.Order
}

// CreateOrderUseCase creates a new sales/purchase order.
type CreateOrderUseCase struct {
	orderRepo repository.OrderRepository
}

func NewCreateOrderUseCase(repo repository.OrderRepository) *CreateOrderUseCase {
	return &CreateOrderUseCase{orderRepo: repo}
}

func (uc *CreateOrderUseCase) Execute(ctx context.Context, input CreateOrderInput) (*CreateOrderOutput, error) {
	tenantID := shared.MustTenantID(ctx)
	warehouseID := shared.WarehouseIDFrom(ctx)
	userID := shared.UserIDFrom(ctx)

	if len(input.Lines) == 0 {
		return nil, apperr.ErrBadRequest("order must have at least one line")
	}

	order := &domain.Order{
		BaseAggregate: shared.NewBaseAggregate(tenantID, warehouseID, userID),
		OrderNumber:   generateOrderNumber(input.OrderType),
		OrderType:     input.OrderType,
		Status:        domain.OrderStatusDraft,
		CustomerID:    input.CustomerID,
		CustomerName:  input.CustomerName,
		Currency:      input.Currency,
		Notes:         input.Notes,
		RequiredDate:  input.RequiredDate,
		ExternalRef:   input.ExternalRef,
	}

	for i, l := range input.Lines {
		order.Lines = append(order.Lines, domain.OrderLine{
			ID:          uuid.NewString(),
			OrderID:     order.ID.String(),
			TenantID:    tenantID,
			LineNumber:  i + 1,
			SKU:         l.SKU,
			ProductID:   l.ProductID,
			ProductName: l.ProductName,
			Quantity:    l.Quantity,
			UOM:         l.UOM,
			UnitPrice:   l.UnitPrice,
			TaxRate:     l.TaxRate,
			LotNumber:   l.LotNumber,
			CreatedAt:   time.Now().UTC(),
		})
	}
	order.TotalAmount = order.TotalLineAmount()

	if err := uc.orderRepo.Save(ctx, order); err != nil {
		return nil, apperr.ErrInternal("failed to create order").WithCause(err)
	}
	return &CreateOrderOutput{Order: order}, nil
}

func generateOrderNumber(orderType domain.OrderType) string {
	prefix := map[domain.OrderType]string{
		domain.OrderTypeSales:    "SO",
		domain.OrderTypePurchase: "PO",
		domain.OrderTypeTransfer: "TO",
		domain.OrderTypeReturn:   "RO",
	}
	p := prefix[orderType]
	if p == "" {
		p = "ORD"
	}
	return fmt.Sprintf("%s-%d", p, time.Now().UTC().UnixMilli())
}
