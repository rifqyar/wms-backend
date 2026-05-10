package http

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/internal/task/usecase"
	"github.com/rifqyar/wms-backend/pkg/response"
)

// UpsertWorkerProfile godoc
// @Summary Create or update worker profile
// @Description Upserts a worker's skills, availability, and fatigue limits.
// @Tags Labor
// @Accept json
// @Produce json
// @Param body body usecase.UpsertWorkerProfileInput true "Worker profile data"
// @Success 200 {object} response.Envelope
// @Router /api/v1/tasks/workers [post]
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

// TriggerOptimization godoc
// @Summary Manually trigger task optimization
// @Description Forces a waveless engine optimization cycle for the warehouse.
// @Tags Tasks
// @Accept json
// @Produce json
// @Success 200 {object} response.Envelope
// @Router /api/v1/tasks/optimize [post]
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

// CompleteTaskWithLabor godoc
// @Summary Complete task with labor tracking
// @Description Marks a task as completed and updates worker fatigue/productivity.
// @Tags Tasks
// @Accept json
// @Produce json
// @Param id path string true "Task ID"
// @Success 200 {object} response.Envelope
// @Router /api/v1/tasks/{id}/complete [post]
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
