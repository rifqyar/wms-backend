// Package http contains OMS HTTP handlers and route registration.
package http

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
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
	getOrdersUC             *usecase.GetOrdersUseCase
	getOrderByIDUC          *usecase.GetOrderByIDUseCase
	createOrderUC           *usecase.CreateSalesOrderUseCase
	updateOrderUC           *usecase.UpdateSalesOrderUseCase
	orderWorkflowUC         *usecase.SalesOrderWorkflowUseCase
	allocateOrderUC         *usecase.AllocateSalesOrderUseCase
	getPurchaseOrdersUC     *usecase.GetPurchaseOrdersUseCase
	getPurchaseOrderByIDUC  *usecase.GetPurchaseOrderByIDUseCase
	createPurchaseOrderUC   *usecase.CreatePurchaseOrderUseCase
	confirmPurchaseOrderUC  *usecase.ConfirmPurchaseOrderUseCase
	listAllocationsUC       *usecase.ListAllocationsUseCase
	listStatusHistoryUC     *usecase.ListOrderStatusHistoryUseCase
	listReturnOrdersUC      *usecase.ListReturnOrdersUseCase
	getReturnOrderByIDUC    *usecase.GetReturnOrderByIDUseCase
	createRMAUC             *usecase.CreateRMAUseCase
	approveRMAUC            *usecase.ApproveRMAUseCase
	rejectRMAUC             *usecase.RejectRMAUseCase
	cancelRMAUC             *usecase.CancelRMAUseCase
	receiveRMAUC            *usecase.ReceiveRMAUseCase
	inspectRMAUC            *usecase.InspectRMAUseCase
	applyDispositionUC      *usecase.ApplyDispositionUseCase
	billingUC               *usecase.BillingUseCase
	generateCreditMemoUC    *usecase.GenerateCreditMemoFromRMAUseCase
	creditMemoStatusUC      *usecase.CreditMemoStatusUpdateUseCase
	getCreditMemoUC         *usecase.GetCreditMemoUseCase
	generateReplacementSOUC *usecase.GenerateReplacementSOUseCase
	submitRMAForApprovalUC  *usecase.SubmitRMAForApprovalUseCase
	shipRMAUC               *usecase.ShipRMAUseCase
	addRMANoteUC            *usecase.AddRMANoteUseCase
	listRMANotesUC          *usecase.ListRMANotesUseCase
	listRMAStatusHistoryUC  *usecase.ListRMAStatusHistoryUseCase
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
	DeliveredQty   float64   `json:"delivered_qty"`
	CancelledQty   float64   `json:"cancelled_qty"`
	RemainingQty   float64   `json:"remaining_qty"`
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
	WarehouseID       *uuid.UUID                 `json:"warehouse_id,omitempty"`
	OrderNo           string                     `json:"order_no"`
	CustomerID        uuid.UUID                  `json:"customer_id"`
	CustomerCode      string                     `json:"customer_code"`
	SoldToID          *uuid.UUID                 `json:"sold_to_id,omitempty"`
	SoldToCode        string                     `json:"sold_to_code,omitempty"`
	ShipToID          *uuid.UUID                 `json:"ship_to_id,omitempty"`
	ShipToCode        string                     `json:"ship_to_code,omitempty"`
	BillToID          *uuid.UUID                 `json:"bill_to_id,omitempty"`
	BillToCode        string                     `json:"bill_to_code,omitempty"`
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
	UnitPrice       float64   `json:"unit_price"`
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
	ID                 uuid.UUID  `json:"id"`
	TenantID           uuid.UUID  `json:"tenant_id"`
	SalesOrderID       uuid.UUID  `json:"sales_order_id"`
	SalesOrderDetailID *uuid.UUID `json:"sales_order_detail_id,omitempty"`
	ProductID          uuid.UUID  `json:"product_id"`
	WarehouseID        uuid.UUID  `json:"warehouse_id"`
	AllocatedQty       float64    `json:"allocated_qty"`
	BackorderQty       float64    `json:"backorder_qty"`
	AllocationStatus   int16      `json:"allocation_status"`
	AllocationStrategy *int16     `json:"allocation_strategy,omitempty"`
	AllocationPriority *int       `json:"allocation_priority,omitempty"`
	OutboundHeaderID   *uuid.UUID `json:"outbound_header_id,omitempty"`
	AllocatedAt        time.Time  `json:"allocated_at"`
}

type AllocateSalesOrderLineResponse struct {
	LineID       uuid.UUID `json:"line_id"`
	ProductID    uuid.UUID `json:"product_id"`
	OrderedQty   float64   `json:"ordered_qty"`
	AllocatedQty float64   `json:"allocated_qty"`
	BackorderQty float64   `json:"backorder_qty"`
	LineStatus   int16     `json:"line_status"`
}

type AllocateSalesOrderResponse struct {
	OrderID          uuid.UUID                        `json:"order_id"`
	OrderNo          string                           `json:"order_no"`
	OrderStatus      int16                            `json:"order_status"`
	OutboundHeaderID *uuid.UUID                       `json:"outbound_header_id,omitempty"`
	Lines            []AllocateSalesOrderLineResponse `json:"lines"`
	HardAllocation   bool                             `json:"hard_allocation"`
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
	OrderedQty         float64    `json:"ordered_qty"`
	ShippedQty         float64    `json:"shipped_qty"`
	ReturnedQty        float64    `json:"returned_qty"`
	ReceivedQty        float64    `json:"received_qty"`
	AcceptedQty        float64    `json:"accepted_qty"`
	RejectedQty        float64    `json:"rejected_qty"`
	DispositionCode    *int16     `json:"disposition_code,omitempty"`
	ReasonCode         *int16     `json:"reason_code,omitempty"`
	ReturnCondition    *int16     `json:"return_condition,omitempty"`
	LineStatus         int16      `json:"line_status"`
}

type ReturnOrderResponse struct {
	ID             uuid.UUID                   `json:"id"`
	TenantID       uuid.UUID                   `json:"tenant_id"`
	ReturnNo       string                      `json:"return_no"`
	ReturnType     int16                       `json:"return_type"`
	CustomerID     uuid.UUID                   `json:"customer_id"`
	SalesOrderID   *uuid.UUID                  `json:"sales_order_id,omitempty"`
	ShipmentID     *uuid.UUID                  `json:"shipment_id,omitempty"`
	ReasonCode     int16                       `json:"reason_code"`
	ReturnStatus   int16                       `json:"return_status"`
	TrackingNumber string                      `json:"tracking_number,omitempty"`
	Carrier        string                      `json:"carrier,omitempty"`
	RequestedAt    *time.Time                  `json:"requested_at,omitempty"`
	ApprovedAt     *time.Time                  `json:"approved_at,omitempty"`
	ShippedAt      *time.Time                  `json:"shipped_at,omitempty"`
	ReceivedAt     *time.Time                  `json:"received_at,omitempty"`
	CompletedAt    *time.Time                  `json:"completed_at,omitempty"`
	ReturnReason   string                      `json:"return_reason"`
	CreatedBy      *uuid.UUID                  `json:"created_by,omitempty"`
	CreatedAt      time.Time                   `json:"created_at"`
	Details        []ReturnOrderDetailResponse `json:"details,omitempty"`
}

// NewHandler creates a new OMS Handler.
func NewHandler(
	getUC *usecase.GetOrdersUseCase,
	getOrderByIDUC *usecase.GetOrderByIDUseCase,
	createUC *usecase.CreateSalesOrderUseCase,
	updateUC *usecase.UpdateSalesOrderUseCase,
	workflowUC *usecase.SalesOrderWorkflowUseCase,
	allocateUC *usecase.AllocateSalesOrderUseCase,
	getPurchaseOrdersUC *usecase.GetPurchaseOrdersUseCase,
	getPurchaseOrderByIDUC *usecase.GetPurchaseOrderByIDUseCase,
	createPurchaseOrderUC *usecase.CreatePurchaseOrderUseCase,
	confirmPurchaseOrderUC *usecase.ConfirmPurchaseOrderUseCase,
	listAllocationsUC *usecase.ListAllocationsUseCase,
	listStatusHistoryUC *usecase.ListOrderStatusHistoryUseCase,
	listReturnOrdersUC *usecase.ListReturnOrdersUseCase,
	getReturnOrderByIDUC *usecase.GetReturnOrderByIDUseCase,
	createRMAUC *usecase.CreateRMAUseCase,
	approveRMAUC *usecase.ApproveRMAUseCase,
	rejectRMAUC *usecase.RejectRMAUseCase,
	cancelRMAUC *usecase.CancelRMAUseCase,
	receiveRMAUC *usecase.ReceiveRMAUseCase,
	inspectRMAUC *usecase.InspectRMAUseCase,
	applyDispositionUC *usecase.ApplyDispositionUseCase,
	billingUC *usecase.BillingUseCase,
	generateCreditMemoUC *usecase.GenerateCreditMemoFromRMAUseCase,
	creditMemoStatusUC *usecase.CreditMemoStatusUpdateUseCase,
	getCreditMemoUC *usecase.GetCreditMemoUseCase,
	generateReplacementSOUC *usecase.GenerateReplacementSOUseCase,
	submitRMAForApprovalUC *usecase.SubmitRMAForApprovalUseCase,
	shipRMAUC *usecase.ShipRMAUseCase,
	addRMANoteUC *usecase.AddRMANoteUseCase,
	listRMANotesUC *usecase.ListRMANotesUseCase,
	listRMAStatusHistoryUC *usecase.ListRMAStatusHistoryUseCase,
) *Handler {
	return &Handler{
		getOrdersUC:             getUC,
		getOrderByIDUC:          getOrderByIDUC,
		createOrderUC:           createUC,
		updateOrderUC:           updateUC,
		orderWorkflowUC:         workflowUC,
		allocateOrderUC:         allocateUC,
		getPurchaseOrdersUC:     getPurchaseOrdersUC,
		getPurchaseOrderByIDUC:  getPurchaseOrderByIDUC,
		createPurchaseOrderUC:   createPurchaseOrderUC,
		confirmPurchaseOrderUC:  confirmPurchaseOrderUC,
		listAllocationsUC:       listAllocationsUC,
		listStatusHistoryUC:     listStatusHistoryUC,
		listReturnOrdersUC:      listReturnOrdersUC,
		getReturnOrderByIDUC:    getReturnOrderByIDUC,
		createRMAUC:             createRMAUC,
		approveRMAUC:            approveRMAUC,
		rejectRMAUC:             rejectRMAUC,
		cancelRMAUC:             cancelRMAUC,
		receiveRMAUC:            receiveRMAUC,
		inspectRMAUC:            inspectRMAUC,
		applyDispositionUC:      applyDispositionUC,
		billingUC:               billingUC,
		generateCreditMemoUC:    generateCreditMemoUC,
		creditMemoStatusUC:      creditMemoStatusUC,
		getCreditMemoUC:         getCreditMemoUC,
		generateReplacementSOUC: generateReplacementSOUC,
		submitRMAForApprovalUC:  submitRMAForApprovalUC,
		shipRMAUC:               shipRMAUC,
		addRMANoteUC:            addRMANoteUC,
		listRMANotesUC:          listRMANotesUC,
		listRMAStatusHistoryUC:  listRMAStatusHistoryUC,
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
			DeliveredQty:   line.DeliveredQty,
			CancelledQty:   line.CancelledQty,
			RemainingQty:   line.RemainingQty(),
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
		WarehouseID:       order.WarehouseID,
		OrderNo:           order.OrderNo,
		CustomerID:        order.CustomerID,
		CustomerCode:      order.CustomerCode,
		SoldToID:          order.SoldToID,
		SoldToCode:        order.SoldToCode,
		ShipToID:          order.ShipToID,
		ShipToCode:        order.ShipToCode,
		BillToID:          order.BillToID,
		BillToCode:        order.BillToCode,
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
			UnitPrice:       line.UnitPrice,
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
		SalesOrderDetailID: row.SalesOrderDetailID,
		ProductID:          row.ProductID,
		WarehouseID:        row.WarehouseID,
		AllocatedQty:       row.AllocatedQty,
		BackorderQty:       row.BackorderQty,
		AllocationStatus:   int16(row.AllocationStatus),
		AllocationStrategy: strategy,
		AllocationPriority: row.AllocationPriority,
		OutboundHeaderID:   row.OutboundHeaderID,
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
		var dispositionCode *int16
		if line.DispositionCode != nil {
			value := int16(*line.DispositionCode)
			dispositionCode = &value
		}
		var reasonCode *int16
		if line.ReasonCode != nil {
			value := int16(*line.ReasonCode)
			reasonCode = &value
		}
		details = append(details, ReturnOrderDetailResponse{
			ID:                 line.ID,
			TenantID:           line.TenantID,
			ReturnOrderID:      line.ReturnOrderID,
			SalesOrderDetailID: line.SalesOrderDetailID,
			ProductID:          line.ProductID,
			OrderedQty:         line.OrderedQty,
			ShippedQty:         line.ShippedQty,
			ReturnedQty:        line.ReturnedQty,
			ReceivedQty:        line.ReceivedQty,
			AcceptedQty:        line.AcceptedQty,
			RejectedQty:        line.RejectedQty,
			DispositionCode:    dispositionCode,
			ReasonCode:         reasonCode,
			ReturnCondition:    condition,
			LineStatus:         int16(line.LineStatus),
		})
	}
	return ReturnOrderResponse{
		ID:             order.ID,
		TenantID:       order.TenantID,
		ReturnNo:       order.ReturnNo,
		ReturnType:     int16(order.ReturnType),
		CustomerID:     order.CustomerID,
		SalesOrderID:   order.SalesOrderID,
		ShipmentID:     order.ShipmentID,
		ReasonCode:     int16(order.ReasonCode),
		ReturnStatus:   int16(order.ReturnStatus),
		TrackingNumber: order.TrackingNumber,
		Carrier:        order.Carrier,
		RequestedAt:    order.RequestedAt,
		ApprovedAt:     order.ApprovedAt,
		ShippedAt:      order.ShippedAt,
		ReceivedAt:     order.ReceivedAt,
		CompletedAt:    order.CompletedAt,
		ReturnReason:   order.ReturnReason,
		CreatedBy:      order.CreatedBy,
		CreatedAt:      order.CreatedAt,
		Details:        details,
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
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	order, err := h.getOrderByIDUC.ExecuteByRef(ctx, tenantID, c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "order retrieved", toSalesOrderResponse(order))
}

// CreateOrderLineRequest represents a single order line.
type CreateOrderLineRequest struct {
	ProductCode string  `json:"product_code" validate:"omitempty"`
	SKUCode     string  `json:"sku_code"      validate:"omitempty"`
	ProductID   string  `json:"product_id"    validate:"omitempty,uuid"`
	Quantity    float64 `json:"quantity"      validate:"required,positive_qty"`
	UnitPrice   float64 `json:"unit_price"    validate:"required,min=0"`
	Discount    float64 `json:"discount"      validate:"omitempty,min=0"`
	TaxAmount   float64 `json:"tax_amount"    validate:"omitempty,min=0"`
}

// CreateOrderRequest is the POST /oms/orders request body.
type CreateOrderRequest struct {
	CustomerCode      string                   `json:"customer_code"       validate:"omitempty"`
	CustomerID        string                   `json:"customer_id"         validate:"omitempty,uuid"`
	WarehouseCode     string                   `json:"warehouse_code"      validate:"omitempty"`
	WarehouseID       string                   `json:"warehouse_id"        validate:"omitempty,uuid"`
	SoldToCode        string                   `json:"sold_to_code"        validate:"omitempty"`
	SoldToID          string                   `json:"sold_to_id"          validate:"omitempty,uuid"`
	ShipToCode        string                   `json:"ship_to_code"        validate:"omitempty"`
	ShipToID          string                   `json:"ship_to_id"          validate:"omitempty,uuid"`
	BillToCode        string                   `json:"bill_to_code"        validate:"omitempty"`
	BillToID          string                   `json:"bill_to_id"          validate:"omitempty,uuid"`
	PriorityLevel     *int16                   `json:"priority_level"      validate:"omitempty,min=1,max=4"`
	DeliveryAddress   json.RawMessage          `json:"delivery_address"    validate:"omitempty"`
	BillingAddress    json.RawMessage          `json:"billing_address"     validate:"omitempty"`
	RequestedShipDate *time.Time               `json:"requested_ship_date" validate:"omitempty"`
	SLADeadline       *time.Time               `json:"sla_deadline"        validate:"omitempty"`
	Lines             []CreateOrderLineRequest `json:"lines"               validate:"omitempty,dive"`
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
	if req.CustomerCode == "" && req.CustomerID == "" {
		response.ValidationError(c, map[string]string{"customer_code": "customer_code is required"})
		return
	}
	if len(req.Lines) == 0 {
		response.ValidationError(c, map[string]string{"lines": "at least one line is required"})
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	var customerID *uuid.UUID
	if req.CustomerID != "" {
		parsed, _ := uuid.Parse(req.CustomerID)
		customerID = &parsed
	}
	var warehouseID *uuid.UUID
	if req.WarehouseID != "" {
		parsed, _ := uuid.Parse(req.WarehouseID)
		warehouseID = &parsed
	}
	var soldToID *uuid.UUID
	if req.SoldToID != "" {
		parsed, _ := uuid.Parse(req.SoldToID)
		soldToID = &parsed
	}
	var shipToID *uuid.UUID
	if req.ShipToID != "" {
		parsed, _ := uuid.Parse(req.ShipToID)
		shipToID = &parsed
	}
	var billToID *uuid.UUID
	if req.BillToID != "" {
		parsed, _ := uuid.Parse(req.BillToID)
		billToID = &parsed
	}
	var priority *domain.PriorityLevel
	if req.PriorityLevel != nil {
		value := domain.PriorityLevel(*req.PriorityLevel)
		priority = &value
	}

	lines := make([]usecase.CreateSalesOrderLineInput, len(req.Lines))
	for i, l := range req.Lines {
		var productID *uuid.UUID
		if l.ProductID != "" {
			parsed, _ := uuid.Parse(l.ProductID)
			productID = &parsed
		}
		productCode := l.ProductCode
		if productCode == "" {
			productCode = l.SKUCode
		}
		if productCode == "" && productID == nil {
			response.ValidationError(c, map[string]string{"product_code": "product_code is required for every line"})
			return
		}
		lines[i] = usecase.CreateSalesOrderLineInput{
			ProductID:   productID,
			ProductCode: productCode,
			Quantity:    l.Quantity,
			UnitPrice:   l.UnitPrice,
			Discount:    l.Discount,
			TaxAmount:   l.TaxAmount,
		}
	}

	out, err := h.createOrderUC.Execute(ctx, usecase.CreateSalesOrderInput{
		TenantID:          tenantID,
		WarehouseID:       warehouseID,
		WarehouseCode:     req.WarehouseCode,
		CustomerID:        customerID,
		CustomerCode:      req.CustomerCode,
		SoldToID:          soldToID,
		SoldToCode:        req.SoldToCode,
		ShipToID:          shipToID,
		ShipToCode:        req.ShipToCode,
		BillToID:          billToID,
		BillToCode:        req.BillToCode,
		RequestedShipDate: req.RequestedShipDate,
		SLADeadline:       req.SLADeadline,
		PriorityLevel:     priority,
		DeliveryAddress:   rawJSONOrNil(req.DeliveryAddress),
		BillingAddress:    rawJSONOrNil(req.BillingAddress),
		Lines:             lines,
		CreatedBy:         &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "order created", gin.H{"order_no": out.OrderNo, "order_id": out.OrderID})
}

func rawJSONOrNil(raw json.RawMessage) []byte {
	if len(raw) == 0 {
		return nil
	}
	return []byte(raw)
}

// UpdateOrder handles PUT /api/v1/oms/sales-orders/:id.
func (h *Handler) UpdateOrder(c *gin.Context) {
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

	var customerID *uuid.UUID
	if req.CustomerID != "" {
		parsed, _ := uuid.Parse(req.CustomerID)
		customerID = &parsed
	}
	var warehouseID *uuid.UUID
	if req.WarehouseID != "" {
		parsed, _ := uuid.Parse(req.WarehouseID)
		warehouseID = &parsed
	}
	var soldToID *uuid.UUID
	if req.SoldToID != "" {
		parsed, _ := uuid.Parse(req.SoldToID)
		soldToID = &parsed
	}
	var shipToID *uuid.UUID
	if req.ShipToID != "" {
		parsed, _ := uuid.Parse(req.ShipToID)
		shipToID = &parsed
	}
	var billToID *uuid.UUID
	if req.BillToID != "" {
		parsed, _ := uuid.Parse(req.BillToID)
		billToID = &parsed
	}
	var priority *domain.PriorityLevel
	if req.PriorityLevel != nil {
		value := domain.PriorityLevel(*req.PriorityLevel)
		priority = &value
	}

	var lines []usecase.CreateSalesOrderLineInput
	if req.Lines != nil {
		lines = make([]usecase.CreateSalesOrderLineInput, len(req.Lines))
		for i, l := range req.Lines {
			var productID *uuid.UUID
			if l.ProductID != "" {
				parsed, _ := uuid.Parse(l.ProductID)
				productID = &parsed
			}
			productCode := l.ProductCode
			if productCode == "" {
				productCode = l.SKUCode
			}
			if productCode == "" && productID == nil {
				response.ValidationError(c, map[string]string{"product_code": "product_code is required for every line"})
				return
			}
			lines[i] = usecase.CreateSalesOrderLineInput{
				ProductID:   productID,
				ProductCode: productCode,
				Quantity:    l.Quantity,
				UnitPrice:   l.UnitPrice,
				Discount:    l.Discount,
				TaxAmount:   l.TaxAmount,
			}
		}
	}

	order, err := h.updateOrderUC.Execute(ctx, usecase.UpdateSalesOrderInput{
		TenantID:          tenantID,
		OrderRef:          c.Param("id"),
		WarehouseID:       warehouseID,
		WarehouseCode:     req.WarehouseCode,
		CustomerID:        customerID,
		CustomerCode:      req.CustomerCode,
		SoldToID:          soldToID,
		SoldToCode:        req.SoldToCode,
		ShipToID:          shipToID,
		ShipToCode:        req.ShipToCode,
		BillToID:          billToID,
		BillToCode:        req.BillToCode,
		RequestedShipDate: req.RequestedShipDate,
		SLADeadline:       req.SLADeadline,
		PriorityLevel:     priority,
		DeliveryAddress:   rawJSONOrNil(req.DeliveryAddress),
		BillingAddress:    rawJSONOrNil(req.BillingAddress),
		Lines:             lines,
		UpdatedBy:         &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "order updated", toSalesOrderResponse(order))
}

type SalesOrderActionRequest struct {
	Reason string `json:"reason" validate:"omitempty"`
}

type SalesOrderHoldRequest struct {
	HoldType string `json:"hold_type" validate:"required"`
	Reason   string `json:"reason"    validate:"required"`
}

func (h *Handler) SubmitOrder(c *gin.Context) {
	h.runOrderWorkflow(c, func(ctx context.Context, input usecase.SalesOrderWorkflowInput) (*domain.SalesOrder, error) {
		return h.orderWorkflowUC.Submit(ctx, input)
	}, "order submitted")
}

func (h *Handler) ApproveOrder(c *gin.Context) {
	h.runOrderWorkflow(c, func(ctx context.Context, input usecase.SalesOrderWorkflowInput) (*domain.SalesOrder, error) {
		return h.orderWorkflowUC.Approve(ctx, input)
	}, "order approved")
}

func (h *Handler) CancelOrder(c *gin.Context) {
	h.runOrderWorkflow(c, func(ctx context.Context, input usecase.SalesOrderWorkflowInput) (*domain.SalesOrder, error) {
		return h.orderWorkflowUC.Cancel(ctx, input)
	}, "order cancelled")
}

func (h *Handler) HoldOrder(c *gin.Context) {
	var req SalesOrderHoldRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}
	holdType, ok := parseHoldType(req.HoldType)
	if !ok {
		response.ValidationError(c, map[string]string{"hold_type": "unsupported hold type"})
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))
	order, err := h.orderWorkflowUC.PlaceHold(ctx, usecase.SalesOrderHoldInput{
		TenantID: tenantID,
		OrderRef: c.Param("id"),
		UserID:   &userID,
		HoldType: holdType,
		Reason:   req.Reason,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "order placed on hold", toSalesOrderResponse(order))
}

func (h *Handler) ReleaseHold(c *gin.Context) {
	h.runOrderWorkflow(c, func(ctx context.Context, input usecase.SalesOrderWorkflowInput) (*domain.SalesOrder, error) {
		return h.orderWorkflowUC.ReleaseHold(ctx, input)
	}, "order hold released")
}

func parseHoldType(raw string) (domain.HoldType, bool) {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "CREDIT_HOLD", "CREDIT":
		return domain.HoldTypeCredit, true
	case "FRAUD_HOLD", "FRAUD":
		return domain.HoldTypeFraud, true
	case "COMPLIANCE_HOLD", "COMPLIANCE":
		return domain.HoldTypeCompliance, true
	case "CUSTOMER_SERVICE_HOLD", "CUSTOMER_SERVICE":
		return domain.HoldTypeCustomerService, true
	case "INVENTORY_HOLD", "INVENTORY":
		return domain.HoldTypeInventory, true
	case "MANUAL_REVIEW_HOLD", "MANUAL_HOLD", "MANUAL":
		return domain.HoldTypeManual, true
	default:
		return 0, false
	}
}

func (h *Handler) runOrderWorkflow(
	c *gin.Context,
	fn func(context.Context, usecase.SalesOrderWorkflowInput) (*domain.SalesOrder, error),
	successMessage string,
) {
	var req SalesOrderActionRequest
	if c.Request.Body != nil && c.Request.ContentLength > 0 {
		_ = c.ShouldBindJSON(&req)
	}
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))
	order, err := fn(ctx, usecase.SalesOrderWorkflowInput{
		TenantID: tenantID,
		OrderRef: c.Param("id"),
		UserID:   &userID,
		Reason:   req.Reason,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, successMessage, toSalesOrderResponse(order))
}

type AllocateSalesOrderRequest struct {
	WarehouseCode string `json:"warehouse_code" validate:"omitempty"`
	WarehouseID   string `json:"warehouse_id"   validate:"omitempty,uuid"`
	Strategy      *int16 `json:"strategy"       validate:"omitempty,min=1,max=3"`
}

func (h *Handler) AllocateOrder(c *gin.Context) {
	var req AllocateSalesOrderRequest
	if c.Request.Body != nil && c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, err)
			return
		}
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	var warehouseID *uuid.UUID
	if req.WarehouseID != "" {
		parsed, _ := uuid.Parse(req.WarehouseID)
		warehouseID = &parsed
	}
	var strategy *domain.AllocationStrategy
	if req.Strategy != nil {
		value := domain.AllocationStrategy(*req.Strategy)
		strategy = &value
	}

	out, err := h.allocateOrderUC.Execute(ctx, usecase.AllocateSalesOrderInput{
		TenantID:      tenantID,
		OrderRef:      c.Param("id"),
		WarehouseID:   warehouseID,
		WarehouseCode: req.WarehouseCode,
		Strategy:      strategy,
		AllocatedBy:   &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	lines := make([]AllocateSalesOrderLineResponse, 0, len(out.Lines))
	for _, line := range out.Lines {
		lines = append(lines, AllocateSalesOrderLineResponse{
			LineID:       line.LineID,
			ProductID:    line.ProductID,
			OrderedQty:   line.OrderedQty,
			AllocatedQty: line.AllocatedQty,
			BackorderQty: line.BackorderQty,
			LineStatus:   int16(line.LineStatus),
		})
	}
	response.OK(c, "order soft allocated", AllocateSalesOrderResponse{
		OrderID:          out.OrderID,
		OrderNo:          out.OrderNo,
		OrderStatus:      int16(out.OrderStatus),
		OutboundHeaderID: out.OutboundHeaderID,
		Lines:            lines,
		HardAllocation:   false,
	})
}

type CreatePurchaseOrderLineRequest struct {
	ProductID string  `json:"product_id" validate:"required,uuid"`
	Quantity  float64 `json:"quantity"   validate:"required,positive_qty"`
	UnitPrice float64 `json:"unit_price" validate:"omitempty,min=0"`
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
			UnitPrice: l.UnitPrice,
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
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	order, err := h.getOrderByIDUC.ExecuteByRef(ctx, tenantID, c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	rows, err := h.listStatusHistoryUC.Execute(ctx, tenantID, order.ID)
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

	var statusPtr *domain.RMALifecycle
	if raw := c.Query("status"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			response.ValidationError(c, map[string]string{"status": "must be an integer"})
			return
		}
		status := domain.RMALifecycle(parsed)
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

type CreateRMALineRequest struct {
	SalesOrderDetailID string  `json:"sales_order_detail_id" validate:"omitempty,uuid"`
	ProductID          string  `json:"product_id"              validate:"required,uuid"`
	ReturnedQty        float64 `json:"returned_qty"            validate:"required,positive_qty"`
	ReasonCode         *int16  `json:"reason_code"             validate:"omitempty,min=1"`
}

type CreateRMARequest struct {
	ReturnType   string                 `json:"return_type"    validate:"omitempty"`
	CustomerID   string                 `json:"customer_id"   validate:"required,uuid"`
	SalesOrderID string                 `json:"sales_order_id" validate:"omitempty,uuid"`
	ShipmentID   string                 `json:"shipment_id"   validate:"omitempty,uuid"`
	ReasonCode   int16                  `json:"reason_code"    validate:"omitempty,min=1"`
	Reason       string                 `json:"reason"         validate:"omitempty"`
	Lines        []CreateRMALineRequest `json:"lines"          validate:"required,min=1,dive"`
}

func (h *Handler) CreateRMA(c *gin.Context) {
	var req CreateRMARequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}
	if len(req.Lines) == 0 {
		response.ValidationError(c, map[string]string{"lines": "at least one line is required"})
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	customerID, _ := uuid.Parse(req.CustomerID)

	var returnType domain.ReturnType = domain.ReturnTypeCustomer
	if req.ReturnType != "" {
		switch strings.ToUpper(strings.TrimSpace(req.ReturnType)) {
		case "CUSTOMER":
			returnType = domain.ReturnTypeCustomer
		case "SUPPLIER":
			returnType = domain.ReturnTypeSupplier
		case "WARRANTY":
			returnType = domain.ReturnTypeWarranty
		case "DAMAGED":
			returnType = domain.ReturnTypeDamaged
		case "WRONG_ITEM":
			returnType = domain.ReturnTypeWrongItem
		case "OVER_SHIPMENT":
			returnType = domain.ReturnTypeOverShipment
		default:
			response.ValidationError(c, map[string]string{"return_type": "unsupported return type"})
			return
		}
	}

	var salesOrderID *uuid.UUID
	if req.SalesOrderID != "" {
		parsed, _ := uuid.Parse(req.SalesOrderID)
		salesOrderID = &parsed
	}
	var shipmentID *uuid.UUID
	if req.ShipmentID != "" {
		parsed, _ := uuid.Parse(req.ShipmentID)
		shipmentID = &parsed
	}

	lines := make([]usecase.CreateRMALineInput, len(req.Lines))
	for i, l := range req.Lines {
		productID, _ := uuid.Parse(l.ProductID)
		var salesOrderDetailID *uuid.UUID
		if l.SalesOrderDetailID != "" {
			parsed, _ := uuid.Parse(l.SalesOrderDetailID)
			salesOrderDetailID = &parsed
		}
		var reasonCode *domain.ReasonCode
		if l.ReasonCode != nil {
			rc := domain.ReasonCode(*l.ReasonCode)
			reasonCode = &rc
		}
		lines[i] = usecase.CreateRMALineInput{
			SalesOrderDetailID: salesOrderDetailID,
			ProductID:          productID,
			ReturnedQty:        l.ReturnedQty,
			ReasonCode:         reasonCode,
		}
	}

	out, err := h.createRMAUC.Execute(ctx, usecase.CreateRMAInput{
		TenantID:     tenantID,
		ReturnType:   returnType,
		CustomerID:   customerID,
		SalesOrderID: salesOrderID,
		ShipmentID:   shipmentID,
		ReasonCode:   domain.ReasonCode(req.ReasonCode),
		Reason:       req.Reason,
		Lines:        lines,
		CreatedBy:    &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "RMA created", gin.H{"return_id": out.ReturnOrderID, "return_no": out.ReturnNo})
}

type RMAActionRequest struct {
	Reason string `json:"reason" validate:"omitempty"`
}

func (h *Handler) ApproveRMA(c *gin.Context) {
	returnID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		responseValidationError(c, "id", "invalid uuid")
		return
	}
	var req RMAActionRequest
	if c.Request.Body != nil && c.Request.ContentLength > 0 {
		_ = c.ShouldBindJSON(&req)
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	order, err := h.approveRMAUC.Execute(ctx, usecase.ApproveRMAInput{
		TenantID:   tenantID,
		ReturnID:   returnID,
		ApprovedBy: &userID,
		Reason:     req.Reason,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "RMA approved", toReturnOrderResponse(order))
}

func (h *Handler) RejectRMA(c *gin.Context) {
	returnID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		responseValidationError(c, "id", "invalid uuid")
		return
	}
	var req RMAActionRequest
	if c.Request.Body != nil && c.Request.ContentLength > 0 {
		_ = c.ShouldBindJSON(&req)
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	order, err := h.rejectRMAUC.Execute(ctx, usecase.RejectRMAInput{
		TenantID:   tenantID,
		ReturnID:   returnID,
		RejectedBy: &userID,
		Reason:     req.Reason,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "RMA rejected", toReturnOrderResponse(order))
}

func (h *Handler) CancelRMA(c *gin.Context) {
	returnID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		responseValidationError(c, "id", "invalid uuid")
		return
	}
	var req RMAActionRequest
	if c.Request.Body != nil && c.Request.ContentLength > 0 {
		_ = c.ShouldBindJSON(&req)
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	order, err := h.cancelRMAUC.Execute(ctx, usecase.CancelRMAInput{
		TenantID:    tenantID,
		ReturnID:    returnID,
		CancelledBy: &userID,
		Reason:      req.Reason,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "RMA cancelled", toReturnOrderResponse(order))
}

func responseValidationError(c *gin.Context, field, msg string) {
	response.ValidationError(c, map[string]string{field: msg})
}

type ReceiveRMALineRequest struct {
	ReturnOrderDetailID string  `json:"return_order_detail_id" validate:"required,uuid"`
	ReceivedQty         float64 `json:"received_qty"            validate:"required,min=0"`
}

type ReceiveRMARequest struct {
	Lines []ReceiveRMALineRequest `json:"lines" validate:"required,min=1,dive"`
}

func (h *Handler) ReceiveRMA(c *gin.Context) {
	returnID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		responseValidationError(c, "id", "invalid uuid")
		return
	}
	var req ReceiveRMARequest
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

	lines := make([]usecase.ReceiveRMALineInput, len(req.Lines))
	for i, l := range req.Lines {
		detailID, _ := uuid.Parse(l.ReturnOrderDetailID)
		lines[i] = usecase.ReceiveRMALineInput{
			ReturnOrderDetailID: detailID,
			ReceivedQty:         l.ReceivedQty,
		}
	}

	order, err := h.receiveRMAUC.Execute(ctx, usecase.ReceiveRMAInput{
		TenantID: tenantID,
		ReturnID: returnID,
		Lines:    lines,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "RMA received", toReturnOrderResponse(order))
}

type InspectRMALineRequest struct {
	ReturnOrderDetailID string  `json:"return_order_detail_id" validate:"required,uuid"`
	AcceptedQty         float64 `json:"accepted_qty"            validate:"min=0"`
	RejectedQty         float64 `json:"rejected_qty"            validate:"min=0"`
}

type InspectRMARequest struct {
	Lines []InspectRMALineRequest `json:"lines" validate:"required,min=1,dive"`
}

func (h *Handler) InspectRMA(c *gin.Context) {
	returnID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		responseValidationError(c, "id", "invalid uuid")
		return
	}
	var req InspectRMARequest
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

	lines := make([]usecase.InspectRMALineInput, len(req.Lines))
	for i, l := range req.Lines {
		detailID, _ := uuid.Parse(l.ReturnOrderDetailID)
		lines[i] = usecase.InspectRMALineInput{
			ReturnOrderDetailID: detailID,
			AcceptedQty:         l.AcceptedQty,
			RejectedQty:         l.RejectedQty,
		}
	}

	order, err := h.inspectRMAUC.Execute(ctx, usecase.InspectRMAInput{
		TenantID: tenantID,
		ReturnID: returnID,
		Lines:    lines,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "RMA inspected", toReturnOrderResponse(order))
}

type DispositionLineRequest struct {
	ReturnOrderDetailID string `json:"return_order_detail_id" validate:"required,uuid"`
	DispositionCode     int16  `json:"disposition_code"         validate:"required,min=1"`
}

type ApplyDispositionRequest struct {
	WarehouseID string                   `json:"warehouse_id" validate:"required,uuid"`
	Lines       []DispositionLineRequest `json:"lines"        validate:"required,min=1,dive"`
}

func (h *Handler) ApplyDisposition(c *gin.Context) {
	returnID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		responseValidationError(c, "id", "invalid uuid")
		return
	}
	var req ApplyDispositionRequest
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
	warehouseID, _ := uuid.Parse(req.WarehouseID)

	lines := make([]usecase.DispositionLineInput, len(req.Lines))
	for i, l := range req.Lines {
		detailID, _ := uuid.Parse(l.ReturnOrderDetailID)
		lines[i] = usecase.DispositionLineInput{
			ReturnOrderDetailID: detailID,
			DispositionCode:     domain.DispositionCode(l.DispositionCode),
		}
	}

	out, err := h.applyDispositionUC.Execute(ctx, usecase.ApplyDispositionInput{
		TenantID:    tenantID,
		ReturnID:    returnID,
		WarehouseID: warehouseID,
		Lines:       lines,
		PerformedBy: &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	type DispositionResultLine struct {
		DetailID        uuid.UUID `json:"detail_id"`
		ProductID       uuid.UUID `json:"product_id"`
		DispositionCode int16     `json:"disposition_code"`
		AcceptedQty     float64   `json:"accepted_qty"`
		MovementPosted  bool      `json:"movement_posted"`
	}
	resultLines := make([]DispositionResultLine, 0, len(out.Dispositions))
	for _, r := range out.Dispositions {
		resultLines = append(resultLines, DispositionResultLine{
			DetailID:        r.DetailID,
			ProductID:       r.ProductID,
			DispositionCode: int16(r.DispositionCode),
			AcceptedQty:     r.AcceptedQty,
			MovementPosted:  r.MovementPosted,
		})
	}
	response.OK(c, "disposition applied", gin.H{
		"return_id":     out.ReturnOrderID,
		"return_no":     out.ReturnNo,
		"return_status": int16(out.ReturnStatus),
		"dispositions":  resultLines,
	})
}

func (h *Handler) GenerateCreditMemo(c *gin.Context) {
	returnID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		responseValidationError(c, "id", "invalid uuid")
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	out, err := h.generateCreditMemoUC.Execute(ctx, usecase.GenerateCreditMemoInput{
		TenantID:  tenantID,
		ReturnID:  returnID,
		CreatedBy: &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "credit memo generated", gin.H{
		"credit_memo_id": out.CreditMemoID,
		"credit_memo_no": out.CreditMemoNo,
		"total_amount":   out.TotalAmount,
	})
}

func (h *Handler) ApproveCreditMemo(c *gin.Context) {
	ref := c.Param("id")
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	memo, err := h.creditMemoStatusUC.Approve(ctx, usecase.ApproveCreditMemoInput{
		TenantID:   tenantID,
		Ref:        ref,
		ApprovedBy: &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "credit memo approved", gin.H{
		"id":                 memo.ID,
		"credit_memo_no":     memo.CreditMemoNo,
		"credit_memo_status": string(memo.CreditMemoStatus),
	})
}

func (h *Handler) CancelCreditMemo(c *gin.Context) {
	ref := c.Param("id")
	var req RMAActionRequest
	if c.Request.Body != nil && c.Request.ContentLength > 0 {
		_ = c.ShouldBindJSON(&req)
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	memo, err := h.creditMemoStatusUC.Cancel(ctx, usecase.CancelCreditMemoInput{
		TenantID:    tenantID,
		Ref:         ref,
		CancelledBy: &userID,
		Reason:      req.Reason,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "credit memo cancelled", gin.H{
		"id":                 memo.ID,
		"credit_memo_no":     memo.CreditMemoNo,
		"credit_memo_status": string(memo.CreditMemoStatus),
	})
}

func (h *Handler) GetCreditMemo(c *gin.Context) {
	ref := c.Param("id")
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	memo, err := h.getCreditMemoUC.Execute(ctx, tenantID, ref)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "credit memo retrieved", gin.H{
		"id":                 memo.ID,
		"credit_memo_no":     memo.CreditMemoNo,
		"return_order_id":    memo.ReturnOrderID,
		"return_no":          memo.ReturnNo,
		"customer_id":        memo.CustomerID,
		"credit_memo_status": string(memo.CreditMemoStatus),
		"currency_code":      memo.CurrencyCode,
		"subtotal_amount":    memo.SubtotalAmount,
		"discount_amount":    memo.DiscountAmount,
		"tax_amount":         memo.TaxAmount,
		"total_amount":       memo.TotalAmount,
		"lines":              memo.Lines,
	})
}

func (h *Handler) GenerateReplacementSO(c *gin.Context) {
	returnID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		responseValidationError(c, "id", "invalid uuid")
		return
	}
	var req struct {
		WarehouseID string `json:"warehouse_id" validate:"omitempty,uuid"`
	}
	if c.Request.Body != nil && c.Request.ContentLength > 0 {
		_ = c.ShouldBindJSON(&req)
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	var warehouseID *uuid.UUID
	if req.WarehouseID != "" {
		parsed, _ := uuid.Parse(req.WarehouseID)
		warehouseID = &parsed
	}

	out, err := h.generateReplacementSOUC.Execute(ctx, usecase.GenerateReplacementSOInput{
		TenantID:    tenantID,
		ReturnID:    returnID,
		WarehouseID: warehouseID,
		CreatedBy:   &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "replacement sales order created", gin.H{
		"sales_order_id": out.SalesOrderID,
		"order_no":       out.OrderNo,
	})
}

func (h *Handler) SubmitRMAForApproval(c *gin.Context) {
	returnID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		responseValidationError(c, "id", "invalid uuid")
		return
	}
	var req RMAActionRequest
	if c.Request.Body != nil && c.Request.ContentLength > 0 {
		_ = c.ShouldBindJSON(&req)
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	order, err := h.submitRMAForApprovalUC.Execute(ctx, usecase.SubmitRMAForApprovalInput{
		TenantID:    tenantID,
		ReturnID:    returnID,
		SubmittedBy: &userID,
		Remarks:     req.Reason,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "RMA submitted for approval", toReturnOrderResponse(order))
}

type ShipRMARequest struct {
	TrackingNumber string `json:"tracking_number" validate:"omitempty"`
	Carrier        string `json:"carrier"         validate:"omitempty"`
}

func (h *Handler) ShipRMA(c *gin.Context) {
	returnID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		responseValidationError(c, "id", "invalid uuid")
		return
	}
	var req ShipRMARequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	order, err := h.shipRMAUC.Execute(ctx, usecase.ShipRMAInput{
		TenantID:       tenantID,
		ReturnID:       returnID,
		TrackingNumber: req.TrackingNumber,
		Carrier:        req.Carrier,
		ShippedBy:      &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "RMA marked as shipped/in-transit", toReturnOrderResponse(order))
}

type AddRMANoteRequest struct {
	NoteType string `json:"note_type" validate:"omitempty"`
	Content  string `json:"content"  validate:"required"`
}

func (h *Handler) AddRMANote(c *gin.Context) {
	returnID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		responseValidationError(c, "id", "invalid uuid")
		return
	}
	var req AddRMANoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	if req.Content == "" {
		response.ValidationError(c, map[string]string{"content": "content is required"})
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	note, err := h.addRMANoteUC.Execute(ctx, usecase.AddRMANoteInput{
		TenantID:  tenantID,
		ReturnID:  returnID,
		NoteType:  req.NoteType,
		Content:   req.Content,
		CreatedBy: &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "note added", gin.H{
		"id":              note.ID,
		"return_order_id": note.ReturnOrderID,
		"note_type":       note.NoteType,
		"content":         note.Content,
		"created_at":      note.CreatedAt,
	})
}

func (h *Handler) ListRMANotes(c *gin.Context) {
	returnID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		responseValidationError(c, "id", "invalid uuid")
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	notes, err := h.listRMANotesUC.Execute(ctx, tenantID, returnID)
	if err != nil {
		response.Error(c, err)
		return
	}
	type NoteResponse struct {
		ID            uuid.UUID  `json:"id"`
		ReturnOrderID uuid.UUID  `json:"return_order_id"`
		NoteType      string     `json:"note_type"`
		Content       string     `json:"content"`
		CreatedBy     *uuid.UUID `json:"created_by,omitempty"`
		CreatedAt     time.Time  `json:"created_at"`
	}
	dtos := make([]NoteResponse, 0, len(notes))
	for _, n := range notes {
		dtos = append(dtos, NoteResponse{
			ID:            n.ID,
			ReturnOrderID: n.ReturnOrderID,
			NoteType:      n.NoteType,
			Content:       n.Content,
			CreatedBy:     n.CreatedBy,
			CreatedAt:     n.CreatedAt,
		})
	}
	response.OK(c, "notes retrieved", dtos)
}

func (h *Handler) ListRMAStatusHistory(c *gin.Context) {
	returnID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		responseValidationError(c, "id", "invalid uuid")
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	history, err := h.listRMAStatusHistoryUC.Execute(ctx, tenantID, returnID)
	if err != nil {
		response.Error(c, err)
		return
	}
	type StatusHistoryResponse struct {
		ID            uuid.UUID  `json:"id"`
		ReturnOrderID uuid.UUID  `json:"return_order_id"`
		OldStatus     *int16     `json:"old_status,omitempty"`
		NewStatus     int16      `json:"new_status"`
		Remarks       string     `json:"remarks,omitempty"`
		ChangedBy     *uuid.UUID `json:"changed_by,omitempty"`
		ChangedAt     time.Time  `json:"changed_at"`
	}
	dtos := make([]StatusHistoryResponse, 0, len(history))
	for _, h := range history {
		var oldStatus *int16
		if h.OldStatus != nil {
			v := int16(*h.OldStatus)
			oldStatus = &v
		}
		dtos = append(dtos, StatusHistoryResponse{
			ID:            h.ID,
			ReturnOrderID: h.ReturnOrderID,
			OldStatus:     oldStatus,
			NewStatus:     int16(h.NewStatus),
			Remarks:       h.Remarks,
			ChangedBy:     h.ChangedBy,
			ChangedAt:     h.ChangedAt,
		})
	}
	response.OK(c, "status history retrieved", dtos)
}

// RegisterRoutes attaches OMS routes to the router group.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtMw gin.HandlerFunc) {
	oms := rg.Group("/oms")
	oms.Use(jwtMw, middleware.TenantScope())
	{
		oms.GET("/sales-orders",
			middleware.RequirePermission(rbac.PermissionSalesOrderView),
			h.GetOrders,
		)
		oms.GET("/sales-orders/:id",
			middleware.RequirePermission(rbac.PermissionSalesOrderView),
			h.GetOrderByID,
		)
		oms.PUT("/sales-orders/:id",
			middleware.RequirePermission(rbac.PermissionSalesOrderUpdate),
			h.UpdateOrder,
		)
		oms.POST("/sales-orders",
			middleware.RequirePermission(rbac.PermissionSalesOrderCreate),
			h.CreateOrder,
		)
		oms.POST("/sales-orders/:id/submit",
			middleware.RequirePermission(rbac.PermissionSalesOrderUpdate),
			h.SubmitOrder,
		)
		oms.POST("/sales-orders/:id/approve",
			middleware.RequirePermission(rbac.PermissionSalesOrderApprove),
			h.ApproveOrder,
		)
		oms.POST("/sales-orders/:id/allocate",
			middleware.RequirePermission(rbac.PermissionSalesOrderAllocate),
			middleware.RequireIdempotencyKey(),
			h.AllocateOrder,
		)
		oms.POST("/sales-orders/:id/hold",
			middleware.RequirePermission(rbac.PermissionSalesOrderHold),
			middleware.RequireIdempotencyKey(),
			h.HoldOrder,
		)
		oms.POST("/sales-orders/:id/release-hold",
			middleware.RequirePermission(rbac.PermissionSalesOrderReleaseHold),
			middleware.RequireIdempotencyKey(),
			h.ReleaseHold,
		)
		oms.POST("/sales-orders/:id/cancel",
			middleware.RequirePermission(rbac.PermissionSalesOrderCancel),
			middleware.RequireIdempotencyKey(),
			h.CancelOrder,
		)
		oms.GET("/sales-orders/:id/status-history",
			middleware.RequirePermission(rbac.PermissionSalesOrderView),
			h.ListOrderStatusHistory,
		)
		oms.GET("/orders",
			middleware.RequirePermission(rbac.PermissionSalesOrderView),
			h.GetOrders,
		)
		oms.GET("/orders/:id",
			middleware.RequirePermission(rbac.PermissionSalesOrderView),
			h.GetOrderByID,
		)
		oms.GET("/orders/:id/status-history",
			middleware.RequirePermission(rbac.PermissionSalesOrderView),
			h.ListOrderStatusHistory,
		)
		oms.POST("/orders",
			middleware.RequirePermission(rbac.PermissionSalesOrderCreate),
			h.CreateOrder,
		)
		oms.PUT("/orders/:id",
			middleware.RequirePermission(rbac.PermissionSalesOrderUpdate),
			h.UpdateOrder,
		)
		oms.POST("/orders/:id/submit",
			middleware.RequirePermission(rbac.PermissionSalesOrderUpdate),
			h.SubmitOrder,
		)
		oms.POST("/orders/:id/approve",
			middleware.RequirePermission(rbac.PermissionSalesOrderApprove),
			h.ApproveOrder,
		)
		oms.POST("/orders/:id/allocate",
			middleware.RequirePermission(rbac.PermissionSalesOrderAllocate),
			middleware.RequireIdempotencyKey(),
			h.AllocateOrder,
		)
		oms.POST("/orders/:id/hold",
			middleware.RequirePermission(rbac.PermissionSalesOrderHold),
			middleware.RequireIdempotencyKey(),
			h.HoldOrder,
		)
		oms.POST("/orders/:id/release-hold",
			middleware.RequirePermission(rbac.PermissionSalesOrderReleaseHold),
			middleware.RequireIdempotencyKey(),
			h.ReleaseHold,
		)
		oms.POST("/orders/:id/cancel",
			middleware.RequirePermission(rbac.PermissionSalesOrderCancel),
			middleware.RequireIdempotencyKey(),
			h.CancelOrder,
		)
		oms.GET("/purchase-orders",
			middleware.RequirePermission(rbac.PermissionPurchaseOrderView),
			h.GetPurchaseOrders,
		)
		oms.GET("/purchase-orders/:id",
			middleware.RequirePermission(rbac.PermissionPurchaseOrderView),
			h.GetPurchaseOrderByID,
		)
		oms.POST("/purchase-orders",
			middleware.RequirePermission(rbac.PermissionPurchaseOrderCreate),
			h.CreatePurchaseOrder,
		)
		oms.POST("/purchase-orders/:id/confirm",
			middleware.RequirePermission(rbac.PermissionPurchaseOrderApprove),
			h.ConfirmPurchaseOrder,
		)
		oms.GET("/allocations",
			middleware.RequirePermission(rbac.PermissionAllocationView),
			h.ListAllocations,
		)
		oms.GET("/returns",
			middleware.RequirePermission(rbac.PermissionReturnView),
			h.ListReturnOrders,
		)
		oms.GET("/returns/:id",
			middleware.RequirePermission(rbac.PermissionReturnView),
			h.GetReturnOrderByID,
		)
		oms.POST("/returns",
			middleware.RequirePermission(rbac.PermissionReturnCreate),
			h.CreateRMA,
		)
		oms.POST("/returns/:id/approve",
			middleware.RequirePermission(rbac.PermissionReturnApprove),
			h.ApproveRMA,
		)
		oms.POST("/returns/:id/reject",
			middleware.RequirePermission(rbac.PermissionReturnApprove),
			h.RejectRMA,
		)
		oms.POST("/returns/:id/cancel",
			middleware.RequirePermission(rbac.PermissionReturnUpdate),
			h.CancelRMA,
		)
		oms.POST("/returns/:id/submit-for-approval",
			middleware.RequirePermission(rbac.PermissionReturnUpdate),
			h.SubmitRMAForApproval,
		)
		oms.POST("/returns/:id/ship",
			middleware.RequirePermission(rbac.PermissionReturnUpdate),
			h.ShipRMA,
		)
		oms.POST("/returns/:id/receive",
			middleware.RequirePermission(rbac.PermissionReturnUpdate),
			h.ReceiveRMA,
		)
		oms.POST("/returns/:id/inspect",
			middleware.RequirePermission(rbac.PermissionReturnUpdate),
			h.InspectRMA,
		)
		oms.POST("/returns/:id/disposition",
			middleware.RequirePermission(rbac.PermissionReturnUpdate),
			h.ApplyDisposition,
		)
		oms.POST("/returns/:id/credit-memo",
			middleware.RequirePermission(rbac.PermissionBillingARInvoiceGenerate),
			h.GenerateCreditMemo,
		)
		oms.POST("/returns/:id/replacement-order",
			middleware.RequirePermission(rbac.PermissionSalesOrderCreate),
			h.GenerateReplacementSO,
		)
		oms.POST("/returns/:id/notes",
			middleware.RequirePermission(rbac.PermissionReturnUpdate),
			h.AddRMANote,
		)
		oms.GET("/returns/:id/notes",
			middleware.RequirePermission(rbac.PermissionReturnView),
			h.ListRMANotes,
		)
		oms.GET("/returns/:id/status-history",
			middleware.RequirePermission(rbac.PermissionReturnView),
			h.ListRMAStatusHistory,
		)
		billing := oms.Group("/billing")
		{
			billing.POST("/ar/invoices/generate", middleware.RequirePermission(rbac.PermissionBillingARInvoiceGenerate), middleware.RequireIdempotencyKey(), h.GenerateARInvoice)
			billing.GET("/ar/invoices", middleware.RequirePermission(rbac.PermissionBillingARInvoiceView), h.ListARInvoices)
			billing.GET("/ar/invoices/:id", middleware.RequirePermission(rbac.PermissionBillingARInvoiceView), h.GetARInvoice)
			billing.GET("/ar/invoices/:id/events", middleware.RequirePermission(rbac.PermissionBillingARInvoiceView), h.ListARInvoiceEvents)
			billing.PUT("/ar/invoices/:id", middleware.RequireAnyPermission(rbac.PermissionBillingARInvoiceEdit, rbac.PermissionBillingARInvoiceTaxEdit, rbac.PermissionBillingARInvoiceDiscountEdit), h.EditARInvoice)
			billing.GET("/ar/invoices/:id/pdf", middleware.RequirePermission(rbac.PermissionBillingARInvoiceView), h.DownloadARInvoicePDF)
			billing.GET("/ar/invoices/:id/export/pdf", middleware.RequirePermission(rbac.PermissionBillingARInvoiceView), h.ExportARInvoicePDF)
			billing.POST("/ar/invoices/:id/regenerate-pdf", middleware.RequirePermission(rbac.PermissionBillingARInvoiceApprove), h.RegenerateARInvoicePDF)
			billing.POST("/ar/invoices/:id/approve", middleware.RequirePermission(rbac.PermissionBillingARInvoiceApprove), h.ApproveARInvoice)
			billing.POST("/ar/invoices/:id/cancel", middleware.RequirePermission(rbac.PermissionBillingARInvoiceCancel), h.CancelARInvoice)
			billing.POST("/ar/invoices/:id/mark-paid", middleware.RequirePermission(rbac.PermissionBillingARInvoiceMarkPaid), h.MarkARInvoicePaid)

			billing.POST("/ap/vendor-bills", middleware.RequirePermission(rbac.PermissionBillingAPBillCreate), h.CreateVendorBill)
			billing.GET("/ap/vendor-bills", middleware.RequirePermission(rbac.PermissionBillingAPBillView), h.ListVendorBills)
			billing.GET("/ap/vendor-bills/:id", middleware.RequirePermission(rbac.PermissionBillingAPBillView), h.GetVendorBill)
			billing.GET("/ap/vendor-bills/:id/export/pdf", middleware.RequirePermission(rbac.PermissionBillingAPBillView), h.ExportVendorBillPDF)
			billing.POST("/ap/vendor-bills/:id/match", middleware.RequirePermission(rbac.PermissionBillingAPBillMatch), h.MatchVendorBill)
			billing.POST("/ap/vendor-bills/:id/approve", middleware.RequirePermission(rbac.PermissionBillingAPBillApprove), h.ApproveVendorBill)
			billing.POST("/ap/vendor-bills/:id/reject", middleware.RequirePermission(rbac.PermissionBillingAPBillReject), h.RejectVendorBill)
			billing.POST("/ap/vendor-bills/:id/mark-paid", middleware.RequirePermission(rbac.PermissionBillingAPBillMarkPaid), h.MarkVendorBillPaid)

			billing.POST("/tax-rules", middleware.RequirePermission(rbac.PermissionBillingTaxRuleManage), h.CreateTaxRule)
			billing.GET("/tax-rules", middleware.RequirePermission(rbac.PermissionBillingTaxRuleManage), h.ListTaxRules)
			billing.PUT("/tax-rules/:id", middleware.RequirePermission(rbac.PermissionBillingTaxRuleManage), h.UpdateTaxRule)
			billing.POST("/discount-rules", middleware.RequirePermission(rbac.PermissionBillingDiscountRuleManage), h.CreateDiscountRule)
			billing.GET("/discount-rules", middleware.RequirePermission(rbac.PermissionBillingDiscountRuleManage), h.ListDiscountRules)
			billing.PUT("/discount-rules/:id", middleware.RequirePermission(rbac.PermissionBillingDiscountRuleManage), h.UpdateDiscountRule)
			billing.POST("/calculate", middleware.RequirePermission(rbac.PermissionBillingARInvoiceGenerate), h.CalculateInvoice)

			billing.POST("/ar/credit-memos/:id/approve", middleware.RequirePermission(rbac.PermissionBillingARInvoiceApprove), h.ApproveCreditMemo)
			billing.POST("/ar/credit-memos/:id/cancel", middleware.RequirePermission(rbac.PermissionBillingARInvoiceCancel), h.CancelCreditMemo)
			billing.GET("/ar/credit-memos/:id", middleware.RequirePermission(rbac.PermissionBillingARInvoiceView), h.GetCreditMemo)
		}
	}
}
