package http

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/internal/task/domain"
	"github.com/rifqyar/wms-backend/internal/task/usecase"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
)

// Handler holds all Task Orchestration HTTP handlers.
type Handler struct {
	getQueueUC   *usecase.GetTaskQueueUseCase
	assignTaskUC *usecase.AssignTaskUseCase
	startTaskUC  *usecase.StartTaskUseCase
	completeUC   *usecase.CompleteTaskUseCase
	failTaskUC   *usecase.FailTaskUseCase

	// Phase 12.4
	upsertWorkerUC      *usecase.UpsertWorkerProfileUseCase
	triggerOptUC        *usecase.TriggerOptimizationUseCase
	completeTaskLaborUC *usecase.CompleteTaskWithLaborUseCase
	timeoutScannerUC    *usecase.TaskTimeoutScannerUseCase
}

// NewHandler creates a new Task Handler.
func NewHandler(
	getQueueUC *usecase.GetTaskQueueUseCase,
	assignTaskUC *usecase.AssignTaskUseCase,
	startTaskUC *usecase.StartTaskUseCase,
	completeUC *usecase.CompleteTaskUseCase,
	failTaskUC *usecase.FailTaskUseCase,
	upsertWorkerUC *usecase.UpsertWorkerProfileUseCase,
	triggerOptUC *usecase.TriggerOptimizationUseCase,
	completeTaskLaborUC *usecase.CompleteTaskWithLaborUseCase,
	timeoutScannerUC *usecase.TaskTimeoutScannerUseCase,
) *Handler {
	return &Handler{
		getQueueUC:          getQueueUC,
		assignTaskUC:        assignTaskUC,
		startTaskUC:         startTaskUC,
		completeUC:          completeUC,
		failTaskUC:          failTaskUC,
		upsertWorkerUC:      upsertWorkerUC,
		triggerOptUC:        triggerOptUC,
		completeTaskLaborUC: completeTaskLaborUC,
		timeoutScannerUC:    timeoutScannerUC,
	}
}

// RegisterRoutes attaches Task Orchestration routes to the router group.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtMw gin.HandlerFunc) {
	tasks := rg.Group("/tasks")
	tasks.Use(jwtMw, middleware.TenantScope(), middleware.WarehouseScope(""))
	{
		tasks.GET("/queue",
			middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionRead)),
			h.GetTaskQueue,
		)
		tasks.POST("/:id/assign",
			middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
			h.AssignTask,
		)
		tasks.POST("/:id/start",
			middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
			h.StartTask,
		)
		tasks.POST("/:id/complete",
			middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
			h.CompleteTaskWithLabor, // Overrides legacy CompleteTask
		)
		tasks.POST("/:id/fail",
			middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
			h.FailTask,
		)
		tasks.POST("/workers",
			middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionCreate)),
			h.UpsertWorkerProfile,
		)
		tasks.POST("/optimize",
			middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
			h.TriggerOptimization,
		)
		tasks.POST("/maintenance/scan-timeouts",
			middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
			h.ScanTimeouts,
		)
	}
}

// ---- GET /api/v1/tasks/queue ----

func (h *Handler) GetTaskQueue(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	var taskType *domain.TaskType
	if tt := c.Query("task_type"); tt != "" {
		if v, err := strconv.Atoi(tt); err == nil {
			t := domain.TaskType(int16(v))
			taskType = &t
		}
	}

	tasks, err := h.getQueueUC.Execute(ctx, tenantID, warehouseID, taskType)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "task queue retrieved", tasks)
}

// ---- POST /api/v1/tasks/:id/assign ----

type AssignTaskRequest struct {
	UserID string `json:"user_id" binding:"required,uuid"`
}

func (h *Handler) AssignTask(c *gin.Context) {
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	var req AssignTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID, _ := uuid.Parse(req.UserID)

	if err := h.assignTaskUC.Execute(ctx, usecase.AssignTaskInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		TaskID:      taskID,
		UserID:      userID,
	}); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "task assigned", nil)
}

// ---- POST /api/v1/tasks/:id/start ----

func (h *Handler) StartTask(c *gin.Context) {
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	if err := h.startTaskUC.Execute(ctx, usecase.StartTaskInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		TaskID:      taskID,
		UserID:      userID,
	}); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "task started", nil)
}

// ---- POST /api/v1/tasks/:id/complete ----

func (h *Handler) CompleteTask(c *gin.Context) {
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	out, err := h.completeUC.Execute(ctx, usecase.CompleteTaskInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		TaskID:      taskID,
		UserID:      userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "task completed", out)
}

// ---- POST /api/v1/tasks/:id/fail ----

type FailTaskRequest struct {
	Reason string `json:"reason" binding:"required"`
}

func (h *Handler) FailTask(c *gin.Context) {
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	var req FailTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	if err := h.failTaskUC.Execute(ctx, usecase.FailTaskInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		TaskID:      taskID,
		UserID:      userID,
		Reason:      req.Reason,
	}); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "task failure recorded", nil)
}
