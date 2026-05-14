package http

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/internal/wms/usecase"
	"github.com/rifqyar/wms-backend/pkg/response"
)

// ---- Start QC (POST /api/v1/wms/inbounds/:id/qc/start) ----

func (h *Handler) StartQC(c *gin.Context) {
	inboundID, err := uuid.Parse(c.Param("id"))
	fmt.Println(inboundID)
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	input := usecase.StartQCInput{
		TenantID:        tenantID,
		WarehouseID:     warehouseID,
		InboundHeaderID: inboundID,
	}

	if err := h.startQCUC.Execute(ctx, input); err != nil {
		fmt.Println(err)
		response.Error(c, err)
		return
	}

	response.OK(c, "QC started", nil)
}

// ---- Process QC Request Payload ----

type ProcessQCRequest struct {
	ProductID string  `json:"product_id" binding:"required,uuid"`
	Qty       float64 `json:"qty" binding:"required,gt=0"`
}

// ---- Pass QC (POST /api/v1/wms/inbounds/:id/qc/pass) ----

func (h *Handler) PassQC(c *gin.Context) {
	inboundID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	var req ProcessQCRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	productID, _ := uuid.Parse(req.ProductID)

	input := usecase.ProcessQCInput{
		TenantID:        tenantID,
		WarehouseID:     warehouseID,
		InboundHeaderID: inboundID,
		ProductID:       productID,
		Qty:             req.Qty,
	}

	if err := h.passQCUC.Execute(ctx, input); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "QC passed", nil)
}

// ---- Fail QC (POST /api/v1/wms/inbounds/:id/qc/fail) ----

func (h *Handler) FailQC(c *gin.Context) {
	inboundID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	var req ProcessQCRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	productID, _ := uuid.Parse(req.ProductID)

	input := usecase.ProcessQCInput{
		TenantID:        tenantID,
		WarehouseID:     warehouseID,
		InboundHeaderID: inboundID,
		ProductID:       productID,
		Qty:             req.Qty,
	}

	if err := h.failQCUC.Execute(ctx, input); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "QC failed", nil)
}

// ---- Reject QC (POST /api/v1/wms/inbounds/:id/reject) ----

func (h *Handler) RejectQC(c *gin.Context) {
	inboundID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	var req ProcessQCRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	productID, _ := uuid.Parse(req.ProductID)

	input := usecase.ProcessQCInput{
		TenantID:        tenantID,
		WarehouseID:     warehouseID,
		InboundHeaderID: inboundID,
		ProductID:       productID,
		Qty:             req.Qty,
	}

	if err := h.rejectQCUC.Execute(ctx, input); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "stock rejected and quarantined", nil)
}
