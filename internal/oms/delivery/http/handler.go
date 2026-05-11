// Package http contains OMS HTTP handlers and route registration.
package http

import (
	"time"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/oms/domain"
	"github.com/rifqyar/wms-backend/internal/oms/usecase"
	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/pagination"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
	"github.com/rifqyar/wms-backend/pkg/validator"
)

// Handler holds all OMS HTTP handlers.
type Handler struct {
	getOrdersUC          *usecase.GetOrdersUseCase
	createOrderUC        *usecase.CreateSalesOrderUseCase
	getPurchaseOrdersUC  *usecase.GetPurchaseOrdersUseCase
	createPurchaseOrderUC *usecase.CreatePurchaseOrderUseCase
}

// NewHandler creates a new OMS Handler.
func NewHandler(
	getUC *usecase.GetOrdersUseCase,
	createUC *usecase.CreateSalesOrderUseCase,
	getPurchaseOrdersUC *usecase.GetPurchaseOrdersUseCase,
	createPurchaseOrderUC *usecase.CreatePurchaseOrderUseCase,
) *Handler {
	return &Handler{
		getOrdersUC:           getUC,
		createOrderUC:         createUC,
		getPurchaseOrdersUC:   getPurchaseOrdersUC,
		createPurchaseOrderUC: createPurchaseOrderUC,
	}
}

// GetOrders handles GET /api/v1/oms/orders
// @Summary      Get Orders
// @Description  Get a paginated list of sales orders.
// @Tags         OMS
// @Accept       json
// @Produce      json
// @Param        status  query     int  false  "Order Status"
// @Param        limit   query     int  false  "Limit"
// @Param        offset  query     int  false  "Offset"
// @Success      200     {object}  response.Envelope
// @Security     BearerAuth
// @Router       /api/v1/oms/orders [get]
func (h *Handler) GetOrders(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	var statusPtr *domain.OrderStatus
	if s := c.Query("status"); s != "" {
		if parsed, err := strconv.Atoi(s); err == nil {
			status := domain.OrderStatus(parsed)
			statusPtr = &status
		}
	}

	out, err := h.getOrdersUC.Execute(ctx, usecase.GetOrdersInput{
		TenantID: tenantID,
		Limit:    page.Limit,
		Offset:   page.Offset(),
		Status:   statusPtr,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "orders retrieved", out.Orders, pagination.NewMeta(page, out.Total))
}

// CreateOrderLineRequest represents a single order line.
type CreateOrderLineRequest struct {
	ProductID string  `json:"product_id"   validate:"required,uuid"`
	Quantity  float64 `json:"quantity"     validate:"required,positive_qty"`
	UnitPrice float64 `json:"unit_price"   validate:"required,min=0"`
	Discount  float64 `json:"discount"     validate:"omitempty,min=0"`
	TaxAmount float64 `json:"tax_amount"   validate:"omitempty,min=0"`
}

// CreateOrderRequest is the POST /oms/orders request body.
type CreateOrderRequest struct {
	CustomerID        string                   `json:"customer_id"         validate:"required,uuid"`
	RequestedShipDate *time.Time               `json:"requested_ship_date" validate:"omitempty"`
	SLADeadline       *time.Time               `json:"sla_deadline"        validate:"omitempty"`
	Lines             []CreateOrderLineRequest `json:"lines"               validate:"required,min=1,dive"`
}

// CreateOrder handles POST /api/v1/oms/orders
// @Summary      Create Sales Order
// @Description  Creates a new sales order.
// @Tags         OMS
// @Accept       json
// @Produce      json
// @Param        body  body      CreateOrderRequest  true  "Order creation data"
// @Success      201   {object}  response.Envelope
// @Security     BearerAuth
// @Router       /api/v1/oms/orders [post]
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
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))
	
	custUUID, _ := uuid.Parse(req.CustomerID)

	lines := make([]usecase.CreateSalesOrderLineInput, len(req.Lines))
	for i, l := range req.Lines {
		prodUUID, _ := uuid.Parse(l.ProductID)
		lines[i] = usecase.CreateSalesOrderLineInput{
			ProductID: prodUUID,
			Quantity:  l.Quantity,
			UnitPrice: l.UnitPrice,
			Discount:  l.Discount,
			TaxAmount: l.TaxAmount,
		}
	}

	out, err := h.createOrderUC.Execute(ctx, usecase.CreateSalesOrderInput{
		TenantID:          tenantID,
		CustomerID:        custUUID,
		RequestedShipDate: req.RequestedShipDate,
		SLADeadline:       req.SLADeadline,
		Lines:             lines,
		CreatedBy:         &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "order created", gin.H{"order_id": out.OrderID})
}

type CreatePurchaseOrderLineRequest struct {
	ProductID string  `json:"product_id" validate:"required,uuid"`
	Quantity  float64 `json:"quantity"   validate:"required,positive_qty"`
}

type CreatePurchaseOrderRequest struct {
	SupplierID          string                           `json:"supplier_id"            validate:"required,uuid"`
	ExpectedArrivalDate *time.Time                       `json:"expected_arrival_date"  validate:"omitempty"`
	Lines               []CreatePurchaseOrderLineRequest `json:"lines"                  validate:"required,min=1,dive"`
}

func (h *Handler) GetPurchaseOrders(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	var statusPtr *domain.POStatus
	if s := c.Query("status"); s != "" {
		if parsed, err := strconv.Atoi(s); err == nil {
			status := domain.POStatus(parsed)
			statusPtr = &status
		}
	}

	out, err := h.getPurchaseOrdersUC.Execute(ctx, usecase.GetPurchaseOrdersInput{
		TenantID: tenantID,
		Limit:    page.Limit,
		Offset:   page.Offset(),
		Status:   statusPtr,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "purchase orders retrieved", out.Orders, pagination.NewMeta(page, out.Total))
}

func (h *Handler) CreatePurchaseOrder(c *gin.Context) {
	var req CreatePurchaseOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))
	supplierID, _ := uuid.Parse(req.SupplierID)

	lines := make([]usecase.CreatePurchaseOrderLineInput, len(req.Lines))
	for i, l := range req.Lines {
		productID, _ := uuid.Parse(l.ProductID)
		lines[i] = usecase.CreatePurchaseOrderLineInput{
			ProductID: productID,
			Quantity:  l.Quantity,
		}
	}

	out, err := h.createPurchaseOrderUC.Execute(ctx, usecase.CreatePurchaseOrderInput{
		TenantID:            tenantID,
		SupplierID:          supplierID,
		ExpectedArrivalDate: req.ExpectedArrivalDate,
		Lines:               lines,
		CreatedBy:           &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "purchase order created", gin.H{"purchase_order_id": out.PurchaseOrderID})
}

// RegisterRoutes attaches OMS routes to the router group.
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
		oms.GET("/purchase-orders",
			middleware.RequirePermission(rbac.Of(rbac.ModuleOMS, rbac.ActionRead)),
			h.GetPurchaseOrders,
		)
		oms.POST("/purchase-orders",
			middleware.RequirePermission(rbac.Of(rbac.ModuleOMS, rbac.ActionCreate)),
			h.CreatePurchaseOrder,
		)
	}
}
