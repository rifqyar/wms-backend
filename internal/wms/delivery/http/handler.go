// Package http contains WMS HTTP handlers and route registration.
package http

import (
	"time"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/usecase"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/pagination"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
	"github.com/rifqyar/wms-backend/pkg/validator"
)

// Handler holds all WMS HTTP handlers.
type Handler struct {
	getInboundUC    *usecase.GetInboundUseCase
	createInboundUC *usecase.CreateInboundUseCase
}

// NewHandler creates a new WMS Handler.
func NewHandler(getUC *usecase.GetInboundUseCase, createUC *usecase.CreateInboundUseCase) *Handler {
	return &Handler{getInboundUC: getUC, createInboundUC: createUC}
}

// GetInbound handles GET /api/v1/wms/inbound
// @Summary      Get Inbounds
// @Description  Get a paginated list of inbound shipments.
// @Tags         WMS
// @Accept       json
// @Produce      json
// @Param        status  query     int  false  "Inbound Status"
// @Param        limit   query     int  false  "Limit"
// @Param        offset  query     int  false  "Offset"
// @Success      200     {object}  response.Envelope
// @Security     BearerAuth
// @Router       /api/v1/wms/inbound [get]
func (h *Handler) GetInbound(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)
	
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	var statusPtr *domain.InboundStatus
	if s := c.Query("status"); s != "" {
		if parsed, err := strconv.Atoi(s); err == nil {
			status := domain.InboundStatus(parsed)
			statusPtr = &status
		}
	}

	out, err := h.getInboundUC.Execute(ctx, usecase.GetInboundInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		Limit:       page.Limit,
		Offset:      page.Offset(),
		Status:      statusPtr,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "inbound shipments retrieved", out.Inbounds, pagination.NewMeta(page, out.Total))
}

// CreateInboundLineRequest represents a single inbound line.
type CreateInboundLineRequest struct {
	ProductID   string     `json:"product_id"   validate:"required,uuid"`
	ExpectedQty float64    `json:"expected_qty" validate:"required,positive_qty"`
}

// CreateInboundRequest is the POST /wms/inbound request body.
type CreateInboundRequest struct {
	SupplierID      *string                    `json:"supplier_id"       validate:"omitempty,uuid"`
	PurchaseOrderID *string                    `json:"purchase_order_id" validate:"omitempty,uuid"`
	ExpectedDate    *time.Time                 `json:"expected_date"`
	DockDoorID      *string                    `json:"dock_door_id"      validate:"omitempty,uuid"`
	Lines           []CreateInboundLineRequest `json:"lines"             validate:"required,min=1,dive"`
}

// CreateInbound handles POST /api/v1/wms/inbound
// @Summary      Create Inbound
// @Description  Creates a new inbound shipment.
// @Tags         WMS
// @Accept       json
// @Produce      json
// @Param        body  body      CreateInboundRequest  true  "Inbound creation data"
// @Success      201   {object}  response.Envelope
// @Security     BearerAuth
// @Router       /api/v1/wms/inbound [post]
func (h *Handler) CreateInbound(c *gin.Context) {
	var req CreateInboundRequest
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
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	lines := make([]usecase.CreateInboundLineInput, len(req.Lines))
	for i, l := range req.Lines {
		prodUUID, _ := uuid.Parse(l.ProductID)
		lines[i] = usecase.CreateInboundLineInput{
			ProductID:   prodUUID,
			ExpectedQty: l.ExpectedQty,
		}
	}

	var suppPtr, poPtr, dockPtr *uuid.UUID
	if req.SupplierID != nil {
		if id, err := uuid.Parse(*req.SupplierID); err == nil {
			suppPtr = &id
		}
	}
	if req.PurchaseOrderID != nil {
		if id, err := uuid.Parse(*req.PurchaseOrderID); err == nil {
			poPtr = &id
		}
	}
	if req.DockDoorID != nil {
		if id, err := uuid.Parse(*req.DockDoorID); err == nil {
			dockPtr = &id
		}
	}

	out, err := h.createInboundUC.Execute(ctx, usecase.CreateInboundInput{
		TenantID:        tenantID,
		WarehouseID:     warehouseID,
		SupplierID:      suppPtr,
		PurchaseOrderID: poPtr,
		ExpectedDate:    req.ExpectedDate,
		DockDoorID:      dockPtr,
		Lines:           lines,
		CreatedBy:       &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "inbound shipment created", gin.H{"inbound_id": out.InboundID})
}

// RegisterRoutes attaches WMS routes to the router group.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtMw gin.HandlerFunc) {
	wms := rg.Group("/wms")
	wms.Use(jwtMw, middleware.TenantScope())
	{
		wms.GET("/inbound",
			middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionRead)),
			h.GetInbound,
		)
		wms.POST("/inbound",
			middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionCreate)),
			h.CreateInbound,
		)
	}
}
