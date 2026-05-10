package http

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/internal/wms/usecase"
	"github.com/rifqyar/wms-backend/pkg/response"
)

// UpdateCongestion handles POST /api/v1/wms/slotting/congestion
func (h *Handler) UpdateCongestion(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	var req usecase.UpdateCongestionInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	req.TenantID = tenantID
	req.WarehouseID = warehouseID

	if err := h.updateCongestionUC.Execute(ctx, req); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Congestion updated", nil)
}

// GetCongestion handles GET /api/v1/wms/slotting/congestion
func (h *Handler) GetCongestion(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	out, err := h.getCongestionUC.Execute(ctx, usecase.GetCongestionInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Congestion map retrieved", out)
}

// UpsertProductSlotting handles POST /api/v1/wms/slotting/product-attributes
func (h *Handler) UpsertProductSlotting(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	var req usecase.UpsertProductSlottingInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	req.TenantID = tenantID

	if err := h.upsertProductSlottingUC.Execute(ctx, req); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Product slotting attributes updated", nil)
}
