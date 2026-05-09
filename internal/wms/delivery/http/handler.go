//go:build ignore
// Package http contains WMS HTTP handlers and route registration.
package http

import (
	"time"

	"github.com/gin-gonic/gin"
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
func (h *Handler) GetInbound(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)
	status := domain.InboundStatus(c.Query("status"))

	out, err := h.getInboundUC.Execute(ctx, usecase.GetInboundInput{Page: page, Status: status})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "inbound shipments retrieved", out.Inbounds, pagination.NewMeta(page, out.Total))
}

// CreateInboundLineRequest represents a single inbound line.
type CreateInboundLineRequest struct {
	SKU         string     `json:"sku"          validate:"required"`
	ProductID   string     `json:"product_id"   validate:"required,uuid"`
	ProductName string     `json:"product_name" validate:"required"`
	ExpectedQty float64    `json:"expected_qty" validate:"required,positive_qty"`
	UOM         string     `json:"uom"          validate:"required"`
	LotNumber   string     `json:"lot_number"   validate:"omitempty,lot_serial"`
	ExpiryDate  *time.Time `json:"expiry_date"`
}

// CreateInboundRequest is the POST /wms/inbound request body.
type CreateInboundRequest struct {
	SupplierID      string                     `json:"supplier_id"       validate:"required,uuid"`
	SupplierName    string                     `json:"supplier_name"     validate:"required"`
	PurchaseOrderID string                     `json:"purchase_order_id" validate:"omitempty,uuid"`
	ExpectedDate    *time.Time                 `json:"expected_date"`
	DockDoor        string                     `json:"dock_door"`
	Notes           string                     `json:"notes"`
	Lines           []CreateInboundLineRequest `json:"lines"             validate:"required,min=1,dive"`
}

// CreateInbound handles POST /api/v1/wms/inbound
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
	lines := make([]usecase.CreateInboundLineInput, len(req.Lines))
	for i, l := range req.Lines {
		lines[i] = usecase.CreateInboundLineInput{
			SKU: l.SKU, ProductID: l.ProductID, ProductName: l.ProductName,
			ExpectedQty: l.ExpectedQty, UOM: l.UOM,
			LotNumber: l.LotNumber, ExpiryDate: l.ExpiryDate,
		}
	}

	out, err := h.createInboundUC.Execute(ctx, usecase.CreateInboundInput{
		SupplierID: req.SupplierID, SupplierName: req.SupplierName,
		PurchaseOrderID: req.PurchaseOrderID, ExpectedDate: req.ExpectedDate,
		DockDoor: req.DockDoor, Notes: req.Notes, Lines: lines,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "inbound shipment created", out.Inbound)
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

