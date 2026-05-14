package http

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/internal/wms/usecase"
	"github.com/rifqyar/wms-backend/pkg/response"
)

// ---- Generate Putaway (POST /api/v1/wms/inbounds/:id/putaway/generate) ----

func (h *Handler) GeneratePutaway(c *gin.Context) {
	inboundID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	input := usecase.GeneratePutawayInput{
		TenantID:        tenantID,
		WarehouseID:     warehouseID,
		InboundHeaderID: inboundID,
		CreatedBy:       &userID,
	}

	out, err := h.generatePutawayUC.Execute(ctx, input)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "Putaway tasks generated", out)
}

// ---- Start Putaway Task (POST /api/v1/wms/putaway/tasks/:id/start) ----

func (h *Handler) StartPutawayTask(c *gin.Context) {
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	input := usecase.StartPutawayInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		TaskID:      taskID,
		UserID:      userID,
	}

	if err := h.startPutawayUC.Execute(ctx, input); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Putaway task started", nil)
}

// ---- Confirm Putaway Task (POST /api/v1/wms/putaway/tasks/:id/confirm) ----

type ConfirmPutawayRequest struct {
	TargetBinID string `json:"target_bin_id" binding:"required,uuid"`
}

func (h *Handler) ConfirmPutawayTask(c *gin.Context) {
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	var req ConfirmPutawayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))
	targetBinID, _ := uuid.Parse(req.TargetBinID)

	input := usecase.ConfirmPutawayInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		TaskID:      taskID,
		TargetBinID: targetBinID,
		UserID:      userID,
	}

	if err := h.confirmPutawayUC.Execute(ctx, input); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Putaway task completed", nil)
}

// ---- List Putaway Tasks (GET /api/v1/wms/putaway/tasks) ----

func (h *Handler) ListPutawayTasks(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	tasks, err := h.listPutawayTasksUC.Execute(ctx, tenantID, warehouseID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Putaway tasks retrieved", toTaskListResponse(tasks))
}
