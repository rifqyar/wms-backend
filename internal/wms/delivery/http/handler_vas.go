package http

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/internal/wms/usecase"
	"github.com/rifqyar/wms-backend/pkg/response"
)

// CreateVASOrder handles POST /api/v1/wms/vas/orders
func (h *Handler) CreateVASOrder(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	var req usecase.CreateVASOrderInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	req.TenantID = tenantID
	req.WarehouseID = warehouseID
	req.UserID = userID

	out, err := h.createVASOrderUC.Execute(ctx, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "VAS order created", out)
}

// StartVASTask handles POST /api/v1/wms/vas/tasks/:id/start
func (h *Handler) StartVASTask(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	var req struct {
		WorkstationBinID uuid.UUID `json:"workstation_bin_id" validate:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	err = h.startVASTaskUC.Execute(ctx, usecase.StartVASTaskInput{
		TenantID:         tenantID,
		WarehouseID:      warehouseID,
		TaskID:           taskID,
		WorkstationBinID: req.WorkstationBinID,
		UserID:           userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "VAS task started", nil)
}

// CompleteVASTask handles POST /api/v1/wms/vas/tasks/:id/complete
func (h *Handler) CompleteVASTask(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	var req struct {
		ConsumedMaterials []usecase.ConsumedMaterialInput `json:"consumed_materials"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	err = h.completeVASTaskUC.Execute(ctx, usecase.CompleteVASTaskInput{
		TenantID:          tenantID,
		WarehouseID:       warehouseID,
		TaskID:            taskID,
		ConsumedMaterials: req.ConsumedMaterials,
		UserID:            userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "VAS task completed", nil)
}

// ExecuteKitting handles POST /api/v1/wms/vas/kitting/execute
func (h *Handler) ExecuteKitting(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	var req usecase.ExecuteKittingInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	req.TenantID = tenantID
	req.WarehouseID = warehouseID
	req.UserID = userID

	err := h.executeKittingUC.Execute(ctx, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Kitting executed", nil)
}
