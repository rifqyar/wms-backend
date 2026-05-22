package http

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/usecase"
	"github.com/rifqyar/wms-backend/pkg/pagination"
	"github.com/rifqyar/wms-backend/pkg/response"
)

type VASTaskResponse struct {
	ID               uuid.UUID  `json:"id"`
	TenantID         uuid.UUID  `json:"tenant_id"`
	VASOrderID       uuid.UUID  `json:"vas_order_id"`
	TaskID           uuid.UUID  `json:"task_id"`
	ActivityType     string     `json:"activity_type"`
	ProductID        uuid.UUID  `json:"product_id"`
	Qty              float64    `json:"qty"`
	WorkstationBinID *uuid.UUID `json:"workstation_bin_id,omitempty"`
	Status           int16      `json:"status"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type VASOrderResponse struct {
	ID            uuid.UUID         `json:"id"`
	TenantID      uuid.UUID         `json:"tenant_id"`
	WarehouseID   uuid.UUID         `json:"warehouse_id"`
	VASNo         string            `json:"vas_no"`
	ReferenceType *string           `json:"reference_type,omitempty"`
	ReferenceID   *uuid.UUID        `json:"reference_id,omitempty"`
	Status        int16             `json:"status"`
	CreatedBy     *uuid.UUID        `json:"created_by,omitempty"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
	Tasks         []VASTaskResponse `json:"tasks,omitempty"`
}

func toVASOrderResponse(order *domain.VASOrder) VASOrderResponse {
	tasks := make([]VASTaskResponse, 0, len(order.Tasks))
	for _, task := range order.Tasks {
		tasks = append(tasks, VASTaskResponse{
			ID:               task.ID,
			TenantID:         task.TenantID,
			VASOrderID:       task.VASOrderID,
			TaskID:           task.TaskID,
			ActivityType:     task.ActivityType,
			ProductID:        task.ProductID,
			Qty:              task.Qty,
			WorkstationBinID: task.WorkstationBinID,
			Status:           int16(task.Status),
			CreatedAt:        task.CreatedAt,
			UpdatedAt:        task.UpdatedAt,
		})
	}
	return VASOrderResponse{
		ID:            order.ID,
		TenantID:      order.TenantID,
		WarehouseID:   order.WarehouseID,
		VASNo:         order.VASNo,
		ReferenceType: order.ReferenceType,
		ReferenceID:   order.ReferenceID,
		Status:        int16(order.Status),
		CreatedBy:     order.CreatedBy,
		CreatedAt:     order.CreatedAt,
		UpdatedAt:     order.UpdatedAt,
		Tasks:         tasks,
	}
}

func (h *Handler) ListVASOrders(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	var statusPtr *domain.VASStatus
	if raw := c.Query("status"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			response.ValidationError(c, map[string]string{"status": "must be an integer"})
			return
		}
		status := domain.VASStatus(parsed)
		statusPtr = &status
	}

	out, err := h.listVASOrdersUC.Execute(ctx, usecase.ListVASOrdersInput{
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
	dtos := make([]VASOrderResponse, 0, len(out.Orders))
	for _, order := range out.Orders {
		dtos = append(dtos, toVASOrderResponse(order))
	}
	response.Paginated(c, "VAS orders retrieved", dtos, pagination.NewMeta(page, out.Total))
}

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

// GetOutboundVASStatus handles GET /api/v1/wms/outbound/:id/vas/status
func (h *Handler) GetOutboundVASStatus(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	outboundID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	out, err := h.getOutboundVASStatusUC.Execute(ctx, usecase.GetOutboundVASStatusInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		OutboundID:  outboundID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Outbound VAS status retrieved", out)
}

// WaiveOutboundVAS handles POST /api/v1/wms/outbound/:id/vas/waive
func (h *Handler) WaiveOutboundVAS(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	outboundID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	var req struct {
		ActivityType string `json:"activity_type"`
		Activity     string `json:"activity"`
		Reason       string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	activity := req.ActivityType
	if activity == "" {
		activity = req.Activity
	}

	out, err := h.waiveOutboundVASUC.Execute(ctx, usecase.WaiveOutboundVASInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		OutboundID:  outboundID,
		Activity:    activity,
		Reason:      req.Reason,
		UserID:      userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Outbound VAS waived", out)
}
