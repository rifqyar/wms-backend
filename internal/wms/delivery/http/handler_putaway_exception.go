package http

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/internal/wms/usecase"
	"github.com/rifqyar/wms-backend/pkg/response"
)

type BinDeniedRequest struct {
	ReasonCode string `json:"reason_code" validate:"required"`
	Remarks    string `json:"remarks"`
}

// BinDenied handles POST /api/v1/wms/putaway/tasks/:id/bin-denied
func (h *Handler) BinDenied(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	var req BinDeniedRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	out, err := h.reportBinDeniedUC.Execute(ctx, usecase.ReportBinDeniedInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		TaskID:      taskID,
		UserID:      userID,
		ReasonCode:  req.ReasonCode,
		Remarks:     req.Remarks,
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Bin denied and task recalculated", out)
}

// RecalculatePutaway handles POST /api/v1/wms/putaway/tasks/:id/recalculate
func (h *Handler) RecalculatePutaway(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	out, err := h.recalculatePutawayUC.Execute(ctx, usecase.RecalculatePutawayInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		TaskID:      taskID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Putaway recalculated", out)
}

// GetAlternativeBins handles GET /api/v1/wms/putaway/tasks/:id/alternatives
func (h *Handler) GetAlternativeBins(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	limit := 5
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	out, err := h.getAlternativeBinsUC.Execute(ctx, usecase.GetAlternativeBinsInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		TaskID:      taskID,
		Limit:       limit,
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Alternative bins retrieved", out)
}
