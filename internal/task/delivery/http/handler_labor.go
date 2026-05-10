package http

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/internal/task/usecase"
	"github.com/rifqyar/wms-backend/pkg/response"
)

// UpsertWorkerProfile handles POST /api/v1/task/workers
func (h *Handler) UpsertWorkerProfile(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	var req usecase.UpsertWorkerProfileInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	req.TenantID = tenantID
	req.WarehouseID = warehouseID

	if err := h.upsertWorkerUC.Execute(ctx, req); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Worker profile updated", nil)
}

// TriggerOptimization handles POST /api/v1/task/optimize
func (h *Handler) TriggerOptimization(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	req := usecase.OptimizeQueueInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
	}

	if err := h.triggerOptUC.Execute(ctx, req); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Optimization cycle complete", nil)
}

// CompleteTaskWithLabor handles POST /api/v1/task/:id/complete
// This overrides the original complete task to include labor tracking.
func (h *Handler) CompleteTaskWithLabor(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	if err := h.completeTaskLaborUC.Execute(ctx, taskID, userID); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Task completed and labor updated", nil)
}
