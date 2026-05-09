//go:build ignore
// Package http contains OMS HTTP handlers and route registration.
package http

import (
	"github.com/gin-gonic/gin"
	"github.com/rifqyar/wms-backend/internal/oms/domain"
	"github.com/rifqyar/wms-backend/internal/oms/usecase"
	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/pagination"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
	"github.com/rifqyar/wms-backend/pkg/validator"
	"time"
)

// Handler holds all OMS HTTP handlers.
type Handler struct {
	getOrdersUC   *usecase.GetOrdersUseCase
	createOrderUC *usecase.CreateOrderUseCase
}

// NewHandler creates a new OMS Handler.
func NewHandler(getOrdersUC *usecase.GetOrdersUseCase, createOrderUC *usecase.CreateOrderUseCase) *Handler {
	return &Handler{getOrdersUC: getOrdersUC, createOrderUC: createOrderUC}
}

// GetOrders handles GET /api/v1/oms/orders
func (h *Handler) GetOrders(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)
	status := domain.OrderStatus(c.Query("status"))

	out, err := h.getOrdersUC.Execute(ctx, usecase.GetOrdersInput{Page: page, Status: status})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "orders retrieved", out.Orders, pagination.NewMeta(page, out.Total))
}

// CreateOrderLineRequest represents a single order line in the create request.
type CreateOrderLineRequest struct {
	SKU         string  `json:"sku"          validate:"required"`
	ProductID   string  `json:"product_id"   validate:"required,uuid"`
	ProductName string  `json:"product_name" validate:"required"`
	Quantity    float64 `json:"quantity"     validate:"required,positive_qty"`
	UOM         string  `json:"uom"          validate:"required"`
	UnitPrice   float64 `json:"unit_price"   validate:"required,positive_qty"`
	TaxRate     float64 `json:"tax_rate"     validate:"min=0,max=1"`
	LotNumber   string  `json:"lot_number"`
}

// CreateOrderRequest is the POST /oms/orders request body.
type CreateOrderRequest struct {
	OrderType    string                   `json:"order_type"    validate:"required,oneof=sales purchase transfer return"`
	CustomerID   string                   `json:"customer_id"   validate:"omitempty,uuid"`
	CustomerName string                   `json:"customer_name"`
	Currency     string                   `json:"currency"      validate:"required,len=3"`
	Notes        string                   `json:"notes"`
	RequiredDate *time.Time               `json:"required_date"`
	ExternalRef  string                   `json:"external_ref"`
	Lines        []CreateOrderLineRequest `json:"lines"         validate:"required,min=1,dive"`
}

// CreateOrder handles POST /api/v1/oms/orders
func (h *Handler) CreateOrder(c *gin.Context) {
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	ctx := shared.ContextFromGin(c)
	lines := make([]usecase.CreateOrderLineInput, len(req.Lines))
	for i, l := range req.Lines {
		lines[i] = usecase.CreateOrderLineInput{
			SKU: l.SKU, ProductID: l.ProductID, ProductName: l.ProductName,
			Quantity: l.Quantity, UOM: l.UOM, UnitPrice: l.UnitPrice,
			TaxRate: l.TaxRate, LotNumber: l.LotNumber,
		}
	}

	out, err := h.createOrderUC.Execute(ctx, usecase.CreateOrderInput{
		OrderType: domain.OrderType(req.OrderType), CustomerID: req.CustomerID,
		CustomerName: req.CustomerName, Currency: req.Currency,
		Notes: req.Notes, RequiredDate: req.RequiredDate,
		Lines: lines, ExternalRef: req.ExternalRef,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "order created", out.Order)
}

// RegisterRoutes attaches OMS routes to the given router group.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtMw gin.HandlerFunc) {
	oms := rg.Group("/oms")
	oms.Use(jwtMw, middleware.TenantScope())
	{
		oms.GET("/orders",
			middleware.RequirePermission(rbac.Of(rbac.ModuleOMS, rbac.ActionRead)),
			h.GetOrders,
		)
		oms.POST("/orders",
			middleware.RequirePermission(rbac.Of(rbac.ModuleOMS, rbac.ActionCreate)),
			h.CreateOrder,
		)
	}
}

