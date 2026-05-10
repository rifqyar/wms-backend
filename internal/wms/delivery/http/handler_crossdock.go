package http

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/internal/wms/usecase"
	"github.com/rifqyar/wms-backend/pkg/response"
)

// ---- POST /api/v1/wms/inbounds/:id/crossdock/evaluate ----

func (h *Handler) EvaluateCrossDock(c *gin.Context) {
	inboundID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	out, err := h.evaluateCrossDockUC.Execute(ctx, usecase.EvaluateCrossDockInput{
		TenantID:        tenantID,
		WarehouseID:     warehouseID,
		InboundHeaderID: inboundID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "cross-dock evaluation completed", out)
}

// ---- POST /api/v1/wms/crossdock/tasks/:id/execute ----

func (h *Handler) ExecuteCrossDock(c *gin.Context) {
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	if err := h.executeCrossDockUC.Execute(ctx, usecase.ExecuteCrossDockInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		TaskID:      taskID,
		UserID:      userID,
	}); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "cross-dock executed successfully", nil)
}
