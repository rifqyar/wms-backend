// Package http contains OMS HTTP handlers and route registration.
package http

import (
	"strconv"
	"time"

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
	getOrdersUC            *usecase.GetOrdersUseCase
	getOrderByIDUC         *usecase.GetOrderByIDUseCase
	createOrderUC          *usecase.CreateSalesOrderUseCase
	getPurchaseOrdersUC    *usecase.GetPurchaseOrdersUseCase
	getPurchaseOrderByIDUC *usecase.GetPurchaseOrderByIDUseCase
	createPurchaseOrderUC  *usecase.CreatePurchaseOrderUseCase
	confirmPurchaseOrderUC *usecase.ConfirmPurchaseOrderUseCase
	listAllocationsUC      *usecase.ListAllocationsUseCase
	listStatusHistoryUC    *usecase.ListOrderStatusHistoryUseCase
	listReturnOrdersUC     *usecase.ListReturnOrdersUseCase
	getReturnOrderByIDUC   *usecase.GetReturnOrderByIDUseCase
}

type SalesOrderDetailResponse struct {
	ID             uuid.UUID `json:"id"`
	TenantID       uuid.UUID `json:"tenant_id"`
	SalesOrderID   uuid.UUID `json:"sales_order_id"`
	LineNo         int       `json:"line_no"`
	ProductID      uuid.UUID `json:"product_id"`
	OrderedQty     float64   `json:"ordered_qty"`
	AllocatedQty   float64   `json:"allocated_qty"`
	ShippedQty     float64   `json:"shipped_qty"`
	BackorderQty   float64   `json:"backorder_qty"`
	LineStatus     int16     `json:"line_status"`
	UnitPrice      float64   `json:"unit_price"`
	TaxAmount      float64   `json:"tax_amount"`
	DiscountAmount float64   `json:"discount_amount"`
	CreatedAt      time.Time `json:"created_at"`
}

type SalesOrderResponse struct {
	ID                uuid.UUID                  `json:"id"`
	TenantID          uuid.UUID                  `json:"tenant_id"`
	OrderNo           string                     `json:"order_no"`
	CustomerID        uuid.UUID                  `json:"customer_id"`
	OrderStatus       int16                      `json:"order_status"`
	OrderDate         time.Time                  `json:"order_date"`
	RequestedShipDate *time.Time                 `json:"requested_ship_date,omitempty"`
	PriorityLevel     int16                      `json:"priority_level"`
	InvoiceStatus     int16                      `json:"invoice_status"`
	PaymentStatus     int16                      `json:"payment_status"`
	SLADeadline       *time.Time                 `json:"sla_deadline,omitempty"`
	OrderType         *domain.OrderType          `json:"order_type,omitempty"`
	CreatedBy         *uuid.UUID                 `json:"created_by,omitempty"`
	CreatedAt         time.Time                  `json:"created_at"`
	Details           []SalesOrderDetailResponse `json:"details,omitempty"`
}

type PurchaseOrderDetailResponse struct {
	ID              uuid.UUID `json:"id"`
	TenantID        uuid.UUID `json:"tenant_id"`
	PurchaseOrderID uuid.UUID `json:"purchase_order_id"`
	LineNo          int       `json:"line_no"`
	ProductID       uuid.UUID `json:"product_id"`
	OrderedQty      float64   `json:"ordered_qty"`
	ReceivedQty     float64   `json:"received_qty"`
	LineStatus      int16     `json:"line_status"`
}

type PurchaseOrderResponse struct {
	ID                  uuid.UUID                     `json:"id"`
	TenantID            uuid.UUID                     `json:"tenant_id"`
	PONo                string                        `json:"po_no"`
	SupplierID          uuid.UUID                     `json:"supplier_id"`
	POStatus            int16                         `json:"po_status"`
	OrderDate           time.Time                     `json:"order_date"`
	ExpectedArrivalDate *time.Time                    `json:"expected_arrival_date,omitempty"`
	CreatedBy           *uuid.UUID                    `json:"created_by,omitempty"`
	CreatedAt           time.Time                     `json:"created_at"`
	Details             []PurchaseOrderDetailResponse `json:"details,omitempty"`
}

type AllocationResponse struct {
	ID                 uuid.UUID `json:"id"`
	TenantID           uuid.UUID `json:"tenant_id"`
	SalesOrderID       uuid.UUID `json:"sales_order_id"`
	ProductID          uuid.UUID `json:"product_id"`
	WarehouseID        uuid.UUID `json:"warehouse_id"`
	AllocatedQty       float64   `json:"allocated_qty"`
	AllocationStatus   int16     `json:"allocation_status"`
	AllocationStrategy *int16    `json:"allocation_strategy,omitempty"`
	AllocationPriority *int      `json:"allocation_priority,omitempty"`
	AllocatedAt        time.Time `json:"allocated_at"`
}

type OrderStatusHistoryResponse struct {
	ID           uuid.UUID  `json:"id"`
	TenantID     uuid.UUID  `json:"tenant_id"`
	SalesOrderID uuid.UUID  `json:"sales_order_id"`
	OldStatus    *int16     `json:"old_status,omitempty"`
	NewStatus    int16      `json:"new_status"`
	Remarks      string     `json:"remarks"`
	ChangedBy    *uuid.UUID `json:"changed_by,omitempty"`
	ChangedAt    time.Time  `json:"changed_at"`
}

type ReturnOrderDetailResponse struct {
	ID                 uuid.UUID  `json:"id"`
	TenantID           uuid.UUID  `json:"tenant_id"`
	ReturnOrderID      uuid.UUID  `json:"return_order_id"`
	SalesOrderDetailID *uuid.UUID `json:"sales_order_detail_id,omitempty"`
	ProductID          uuid.UUID  `json:"product_id"`
	ReturnQty          float64    `json:"return_qty"`
	ReceivedQty        float64    `json:"received_qty"`
	ReturnCondition    *int16     `json:"return_condition,omitempty"`
	LineStatus         int16      `json:"line_status"`
}

type ReturnOrderResponse struct {
	ID           uuid.UUID                   `json:"id"`
	TenantID     uuid.UUID                   `json:"tenant_id"`
	ReturnNo     string                      `json:"return_no"`
	SalesOrderID *uuid.UUID                  `json:"sales_order_id,omitempty"`
	CustomerID   uuid.UUID                   `json:"customer_id"`
	ReturnStatus int16                       `json:"return_status"`
	ReturnReason string                      `json:"return_reason"`
	CreatedBy    *uuid.UUID                  `json:"created_by,omitempty"`
	CreatedAt    time.Time                   `json:"created_at"`
	Details      []ReturnOrderDetailResponse `json:"details,omitempty"`
}

// NewHandler creates a new OMS Handler.
func NewHandler(
	getUC *usecase.GetOrdersUseCase,
	getOrderByIDUC *usecase.GetOrderByIDUseCase,
	createUC *usecase.CreateSalesOrderUseCase,
	getPurchaseOrdersUC *usecase.GetPurchaseOrdersUseCase,
	getPurchaseOrderByIDUC *usecase.GetPurchaseOrderByIDUseCase,
	createPurchaseOrderUC *usecase.CreatePurchaseOrderUseCase,
	confirmPurchaseOrderUC *usecase.ConfirmPurchaseOrderUseCase,
	listAllocationsUC *usecase.ListAllocationsUseCase,
	listStatusHistoryUC *usecase.ListOrderStatusHistoryUseCase,
	listReturnOrdersUC *usecase.ListReturnOrdersUseCase,
	getReturnOrderByIDUC *usecase.GetReturnOrderByIDUseCase,
) *Handler {
	return &Handler{
		getOrdersUC:            getUC,
		getOrderByIDUC:         getOrderByIDUC,
		createOrderUC:          createUC,
		getPurchaseOrdersUC:    getPurchaseOrdersUC,
		getPurchaseOrderByIDUC: getPurchaseOrderByIDUC,
		createPurchaseOrderUC:  createPurchaseOrderUC,
		confirmPurchaseOrderUC: confirmPurchaseOrderUC,
		listAllocationsUC:      listAllocationsUC,
		listStatusHistoryUC:    listStatusHistoryUC,
		listReturnOrdersUC:     listReturnOrdersUC,
		getReturnOrderByIDUC:   getReturnOrderByIDUC,
	}
}

func toSalesOrderResponse(order *domain.SalesOrder) SalesOrderResponse {
	details := make([]SalesOrderDetailResponse, 0, len(order.Details))
	for _, line := range order.Details {
		details = append(details, SalesOrderDetailResponse{
			ID:             line.ID,
			TenantID:       line.TenantID,
			SalesOrderID:   line.SalesOrderID,
			LineNo:         line.LineNo,
			ProductID:      line.ProductID,
			OrderedQty:     line.OrderedQty,
			AllocatedQty:   line.AllocatedQty,
			ShippedQty:     line.ShippedQty,
			BackorderQty:   line.BackorderQty,
			LineStatus:     int16(line.LineStatus),
			UnitPrice:      line.UnitPrice,
			TaxAmount:      line.TaxAmount,
			DiscountAmount: line.DiscountAmount,
			CreatedAt:      line.CreatedAt,
		})
	}
	return SalesOrderResponse{
		ID:                order.ID,
		TenantID:          order.TenantID,
		OrderNo:           order.OrderNo,
		CustomerID:        order.CustomerID,
		OrderStatus:       int16(order.OrderStatus),
		OrderDate:         order.OrderDate,
		RequestedShipDate: order.RequestedShipDate,
		PriorityLevel:     int16(order.PriorityLevel),
		InvoiceStatus:     int16(order.InvoiceStatus),
		PaymentStatus:     int16(order.PaymentStatus),
		SLADeadline:       order.SLADeadline,
		OrderType:         order.OrderType,
		CreatedBy:         order.CreatedBy,
		CreatedAt:         order.CreatedAt,
		Details:           details,
	}
}

func toPurchaseOrderResponse(order *domain.PurchaseOrder) PurchaseOrderResponse {
	details := make([]PurchaseOrderDetailResponse, 0, len(order.Details))
	for _, line := range order.Details {
		details = append(details, PurchaseOrderDetailResponse{
			ID:              line.ID,
			TenantID:        line.TenantID,
			PurchaseOrderID: line.PurchaseOrderID,
			LineNo:          line.LineNo,
			ProductID:       line.ProductID,
			OrderedQty:      line.OrderedQty,
			ReceivedQty:     line.ReceivedQty,
			LineStatus:      int16(line.LineStatus),
		})
	}
	return PurchaseOrderResponse{
		ID:                  order.ID,
		TenantID:            order.TenantID,
		PONo:                order.PONo,
		SupplierID:          order.SupplierID,
		POStatus:            int16(order.POStatus),
		OrderDate:           order.OrderDate,
		ExpectedArrivalDate: order.ExpectedArrivalDate,
		CreatedBy:           order.CreatedBy,
		CreatedAt:           order.CreatedAt,
		Details:             details,
	}
}

func toAllocationResponse(row *domain.Allocation) AllocationResponse {
	var strategy *int16
	if row.AllocationStrategy != nil {
		value := int16(*row.AllocationStrategy)
		strategy = &value
	}
	return AllocationResponse{
		ID:                 row.ID,
		TenantID:           row.TenantID,
		SalesOrderID:       row.SalesOrderID,
		ProductID:          row.ProductID,
		WarehouseID:        row.WarehouseID,
		AllocatedQty:       row.AllocatedQty,
		AllocationStatus:   int16(row.AllocationStatus),
		AllocationStrategy: strategy,
		AllocationPriority: row.AllocationPriority,
		AllocatedAt:        row.AllocatedAt,
	}
}

func toStatusHistoryResponse(row *domain.OrderStatusHistory) OrderStatusHistoryResponse {
	return OrderStatusHistoryResponse{
		ID:           row.ID,
		TenantID:     row.TenantID,
		SalesOrderID: row.SalesOrderID,
		OldStatus:    row.OldStatus,
		NewStatus:    row.NewStatus,
		Remarks:      row.Remarks,
		ChangedBy:    row.ChangedBy,
		ChangedAt:    row.ChangedAt,
	}
}

func toReturnOrderResponse(order *domain.ReturnOrder) ReturnOrderResponse {
	details := make([]ReturnOrderDetailResponse, 0, len(order.Details))
	for _, line := range order.Details {
		var condition *int16
		if line.ReturnCondition != nil {
			value := int16(*line.ReturnCondition)
			condition = &value
		}
		details = append(details, ReturnOrderDetailResponse{
			ID:                 line.ID,
			TenantID:           line.TenantID,
			ReturnOrderID:      line.ReturnOrderID,
			SalesOrderDetailID: line.SalesOrderDetailID,
			ProductID:          line.ProductID,
			ReturnQty:          line.ReturnQty,
			ReceivedQty:        line.ReceivedQty,
			ReturnCondition:    condition,
			LineStatus:         int16(line.LineStatus),
		})
	}
	return ReturnOrderResponse{
		ID:           order.ID,
		TenantID:     order.TenantID,
		ReturnNo:     order.ReturnNo,
		SalesOrderID: order.SalesOrderID,
		CustomerID:   order.CustomerID,
		ReturnStatus: int16(order.ReturnStatus),
		ReturnReason: order.ReturnReason,
		CreatedBy:    order.CreatedBy,
		CreatedAt:    order.CreatedAt,
		Details:      details,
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
	dtos := make([]SalesOrderResponse, 0, len(out.Orders))
	for _, order := range out.Orders {
		dtos = append(dtos, toSalesOrderResponse(order))
	}
	response.Paginated(c, "orders retrieved", dtos, pagination.NewMeta(page, out.Total))
}

func (h *Handler) GetOrderByID(c *gin.Context) {
	orderID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, map[string]string{"id": "invalid uuid"})
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	order, err := h.getOrderByIDUC.Execute(ctx, tenantID, orderID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "order retrieved", toSalesOrderResponse(order))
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
	dtos := make([]PurchaseOrderResponse, 0, len(out.Orders))
	for _, order := range out.Orders {
		dtos = append(dtos, toPurchaseOrderResponse(order))
	}
	response.Paginated(c, "purchase orders retrieved", dtos, pagination.NewMeta(page, out.Total))
}

func (h *Handler) GetPurchaseOrderByID(c *gin.Context) {
	orderID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, map[string]string{"id": "invalid uuid"})
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	order, err := h.getPurchaseOrderByIDUC.Execute(ctx, tenantID, orderID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "purchase order retrieved", toPurchaseOrderResponse(order))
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

func (h *Handler) ConfirmPurchaseOrder(c *gin.Context) {
	orderID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, map[string]string{"id": "invalid uuid"})
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	if err := h.confirmPurchaseOrderUC.Execute(ctx, usecase.ConfirmPurchaseOrderInput{
		TenantID:        tenantID,
		PurchaseOrderID: orderID,
		ConfirmedBy:     &userID,
	}); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "purchase order confirmed", gin.H{"purchase_order_id": orderID})
}

func (h *Handler) ListAllocations(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	var salesOrderIDPtr *uuid.UUID
	if raw := c.Query("sales_order_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			response.ValidationError(c, map[string]string{"sales_order_id": "invalid uuid"})
			return
		}
		salesOrderIDPtr = &parsed
	}

	var warehouseIDPtr *uuid.UUID
	if raw := c.Query("warehouse_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			response.ValidationError(c, map[string]string{"warehouse_id": "invalid uuid"})
			return
		}
		warehouseIDPtr = &parsed
	}

	var statusPtr *domain.AllocationStatus
	if raw := c.Query("status"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			response.ValidationError(c, map[string]string{"status": "must be an integer"})
			return
		}
		status := domain.AllocationStatus(parsed)
		statusPtr = &status
	}

	out, err := h.listAllocationsUC.Execute(ctx, usecase.ListAllocationsInput{
		TenantID:     tenantID,
		Limit:        page.Limit,
		Offset:       page.Offset(),
		SalesOrderID: salesOrderIDPtr,
		WarehouseID:  warehouseIDPtr,
		Status:       statusPtr,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	dtos := make([]AllocationResponse, 0, len(out.Rows))
	for _, row := range out.Rows {
		dtos = append(dtos, toAllocationResponse(row))
	}
	response.Paginated(c, "allocations retrieved", dtos, pagination.NewMeta(page, out.Total))
}

func (h *Handler) ListOrderStatusHistory(c *gin.Context) {
	orderID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, map[string]string{"id": "invalid uuid"})
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	rows, err := h.listStatusHistoryUC.Execute(ctx, tenantID, orderID)
	if err != nil {
		response.Error(c, err)
		return
	}
	dtos := make([]OrderStatusHistoryResponse, 0, len(rows))
	for _, row := range rows {
		dtos = append(dtos, toStatusHistoryResponse(row))
	}
	response.OK(c, "order status history retrieved", dtos)
}

func (h *Handler) ListReturnOrders(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	var statusPtr *domain.ReturnStatus
	if raw := c.Query("status"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			response.ValidationError(c, map[string]string{"status": "must be an integer"})
			return
		}
		status := domain.ReturnStatus(parsed)
		statusPtr = &status
	}

	out, err := h.listReturnOrdersUC.Execute(ctx, usecase.ListReturnOrdersInput{
		TenantID: tenantID,
		Limit:    page.Limit,
		Offset:   page.Offset(),
		Status:   statusPtr,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	dtos := make([]ReturnOrderResponse, 0, len(out.Rows))
	for _, row := range out.Rows {
		dtos = append(dtos, toReturnOrderResponse(row))
	}
	response.Paginated(c, "return orders retrieved", dtos, pagination.NewMeta(page, out.Total))
}

func (h *Handler) GetReturnOrderByID(c *gin.Context) {
	returnID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, map[string]string{"id": "invalid uuid"})
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	order, err := h.getReturnOrderByIDUC.Execute(ctx, tenantID, returnID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "return order retrieved", toReturnOrderResponse(order))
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
		oms.GET("/orders/:id",
			middleware.RequirePermission(rbac.Of(rbac.ModuleOMS, rbac.ActionRead)),
			h.GetOrderByID,
		)
		oms.GET("/orders/:id/status-history",
			middleware.RequirePermission(rbac.Of(rbac.ModuleOMS, rbac.ActionRead)),
			h.ListOrderStatusHistory,
		)
		oms.POST("/orders",
			middleware.RequirePermission(rbac.Of(rbac.ModuleOMS, rbac.ActionCreate)),
			h.CreateOrder,
		)
		oms.GET("/purchase-orders",
			middleware.RequirePermission(rbac.Of(rbac.ModuleOMS, rbac.ActionRead)),
			h.GetPurchaseOrders,
		)
		oms.GET("/purchase-orders/:id",
			middleware.RequirePermission(rbac.Of(rbac.ModuleOMS, rbac.ActionRead)),
			h.GetPurchaseOrderByID,
		)
		oms.POST("/purchase-orders",
			middleware.RequirePermission(rbac.Of(rbac.ModuleOMS, rbac.ActionCreate)),
			h.CreatePurchaseOrder,
		)
		oms.POST("/purchase-orders/:id/confirm",
			middleware.RequirePermission(rbac.Of(rbac.ModuleOMS, rbac.ActionApprove)),
			h.ConfirmPurchaseOrder,
		)
		oms.GET("/allocations",
			middleware.RequirePermission(rbac.Of(rbac.ModuleOMS, rbac.ActionRead)),
			h.ListAllocations,
		)
		oms.GET("/returns",
			middleware.RequirePermission(rbac.Of(rbac.ModuleOMS, rbac.ActionRead)),
			h.ListReturnOrders,
		)
		oms.GET("/returns/:id",
			middleware.RequirePermission(rbac.Of(rbac.ModuleOMS, rbac.ActionRead)),
			h.GetReturnOrderByID,
		)
	}
}
