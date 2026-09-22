package http

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/erp/adapter"
	"github.com/rifqyar/wms-backend/internal/erp/domain"
	"github.com/rifqyar/wms-backend/internal/erp/usecase"
	"github.com/rifqyar/wms-backend/internal/shared"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
)

type Handler struct {
	service *usecase.Service
}

func NewHandler(service *usecase.Service) *Handler {
	return &Handler{service: service}
}

func RegisterRoutes(rg *gin.RouterGroup, h *Handler, authMw gin.HandlerFunc) {
	viewPerm := rbac.PermissionIntegrationERPView
	configurePerm := rbac.PermissionIntegrationERPConfigure
	syncPerm := rbac.PermissionIntegrationERPSync
	retryPerm := rbac.PermissionIntegrationERPRetry
	replayPerm := rbac.PermissionIntegrationERPReplay
	reconcilePerm := rbac.PermissionIntegrationERPReconcile
	conflictResolvePerm := rbac.PermissionIntegrationERPConflictResolve
	payloadPerm := rbac.PermissionIntegrationERPPayloadView
	healthPerm := rbac.PermissionIntegrationERPHealthView

	legacy := rg.Group("/erp")
	legacy.Use(authMw, middleware.TenantScope())
	{
		legacy.GET("/types", middleware.RequirePermission(viewPerm), h.Types)
		legacy.GET("/feature-flag", middleware.RequirePermission(viewPerm), h.FeatureFlag)
		legacy.PUT("/feature-flag", middleware.RequirePermission(configurePerm), h.SaveFeatureFlag)
		legacy.GET("/connections", middleware.RequirePermission(viewPerm), h.Connections)
		legacy.POST("/connections", middleware.RequirePermission(configurePerm), h.SaveConnection)
		legacy.PUT("/connections/:id", middleware.RequirePermission(configurePerm), h.SaveConnection)
		legacy.POST("/connections/:id/test", middleware.RequirePermission(configurePerm), h.TestConnection)
		legacy.GET("/mappings", middleware.RequirePermission(viewPerm), h.Mappings)
		legacy.PUT("/mappings", middleware.RequirePermission(configurePerm), h.SaveMapping)
		legacy.GET("/scheduler", middleware.RequirePermission(viewPerm), h.Schedulers)
		legacy.PUT("/scheduler", middleware.RequirePermission(configurePerm), h.SaveScheduler)
		legacy.GET("/logs/sync", middleware.RequirePermission(viewPerm), h.SyncLogs)
		legacy.GET("/logs/payloads", middleware.RequirePermission(payloadPerm), h.PayloadLogs)
		legacy.GET("/logs/errors", middleware.RequirePermission(viewPerm), h.Errors)
		legacy.GET("/retry-queue", middleware.RequirePermission(viewPerm), h.RetryQueue)
		legacy.POST("/retry-queue/:id/retry", middleware.RequirePermission(retryPerm), h.RetryJob)
		legacy.GET("/health", middleware.RequirePermission(healthPerm), h.Health)
		legacy.GET("/metrics", middleware.RequirePermission(healthPerm), h.Metrics)
	}

	integration := rg.Group("/integration/erp")
	integration.Use(authMw, middleware.TenantScope())
	{
		integration.GET("/adapters", middleware.RequirePermission(viewPerm), h.Types)
		integration.POST("/test-connection", middleware.RequirePermission(configurePerm), h.TestConnection)
		integration.POST("/purchase-orders/pull", middleware.RequirePermission(syncPerm), h.PullPurchaseOrders)
		integration.GET("/purchase-orders/imported", middleware.RequirePermission(viewPerm), h.PurchaseOrders)
		integration.GET("/purchase-orders/:id/mapping", middleware.RequirePermission(viewPerm), h.PurchaseOrderMapping)
		integration.POST("/delivery-orders/pull", middleware.RequirePermission(syncPerm), h.PullDeliveryOrders)
		integration.GET("/delivery-orders/imported", middleware.RequirePermission(viewPerm), h.DeliveryOrders)
		integration.GET("/delivery-orders/:id/mapping", middleware.RequirePermission(viewPerm), h.DeliveryOrderMapping)
		integration.POST("/goods-receipts/:receiving_id/push", middleware.RequirePermission(syncPerm), h.PushGoodsReceiptByReceiving)
		integration.GET("/goods-receipts", middleware.RequirePermission(viewPerm), h.GoodsReceipts)
		integration.GET("/goods-receipts/:id/status", middleware.RequirePermission(viewPerm), h.GoodsReceiptStatus)
		integration.POST("/goods-receipts/push", middleware.RequirePermission(syncPerm), h.PushGoodsReceipt)
		integration.GET("/pod", middleware.RequirePermission(viewPerm), h.PODPostings)
		integration.GET("/pod/:shipment_id/status", middleware.RequirePermission(viewPerm), h.PODStatus)
		integration.POST("/pod/:shipment_id/push", middleware.RequirePermission(syncPerm), h.PushPODByShipment)
		integration.POST("/pod-manual/push", middleware.RequirePermission(syncPerm), h.PushPOD)
		integration.GET("/sync-logs", middleware.RequirePermission(viewPerm), h.SyncLogs)
		integration.GET("/checkpoints", middleware.RequirePermission(viewPerm), h.SyncCheckpoints)
		integration.GET("/sync-settings", middleware.RequirePermission(viewPerm), h.SyncSettings)
		integration.PUT("/sync-settings", middleware.RequirePermission(configurePerm), h.SaveSyncSetting)
		integration.GET("/payload-logs", middleware.RequirePermission(payloadPerm), h.PayloadLogs)
		integration.GET("/errors", middleware.RequirePermission(viewPerm), h.Errors)
		integration.GET("/metrics", middleware.RequirePermission(healthPerm), h.Metrics)
		integration.GET("/retry-queue", middleware.RequirePermission(viewPerm), h.RetryQueue)
		integration.POST("/retry-queue/:id/retry", middleware.RequirePermission(retryPerm), h.RetryJob)
		integration.POST("/retry-queue/:id/replay", middleware.RequirePermission(replayPerm), h.ReplayJob)
		integration.POST("/errors/:id/retry", middleware.RequirePermission(retryPerm), h.RetryError)
		integration.POST("/reconciliation/run", middleware.RequirePermission(reconcilePerm), h.RunReconciliation)
		integration.POST("/reconciliation/documents/:id/run", middleware.RequirePermission(reconcilePerm), h.RunDocumentReconciliation)
		integration.GET("/reconciliation", middleware.RequirePermission(viewPerm), h.Reconciliation)
		integration.GET("/reconciliation/:id", middleware.RequirePermission(viewPerm), h.ReconciliationDetail)
		integration.POST("/reconciliation/:id/resolve", middleware.RequirePermission(reconcilePerm), h.ResolveReconciliation)
		integration.POST("/reconciliation/:id/retry", middleware.RequirePermission(reconcilePerm), h.RetryReconciliation)
		integration.POST("/conflicts/detect", middleware.RequirePermission(reconcilePerm), h.DetectConflicts)
		integration.POST("/conflicts/documents/:id/detect", middleware.RequirePermission(reconcilePerm), h.DetectDocumentConflicts)
		integration.GET("/conflicts", middleware.RequirePermission(viewPerm), h.Conflicts)
		integration.GET("/conflicts/:id", middleware.RequirePermission(viewPerm), h.ConflictDetail)
		integration.GET("/conflicts/:id/audit", middleware.RequirePermission(viewPerm), h.ConflictAudit)
		integration.POST("/conflicts/:id/resolve", middleware.RequirePermission(conflictResolvePerm), h.ResolveConflict)
	}
}

type featureFlagRequest struct {
	TenantID string `json:"tenant_id"`
	Enabled  bool   `json:"enabled"`
	ERPType  string `json:"erp_type"`
}

type connectionRequest struct {
	TenantID           string            `json:"tenant_id"`
	ERPType            string            `json:"erp_type"`
	ConnectionName     string            `json:"connection_name"`
	BaseURL            string            `json:"base_url"`
	CompanyDatabase    string            `json:"company_database"`
	Username           string            `json:"username"`
	PasswordSecret     string            `json:"password_secret"`
	AuthenticationMode string            `json:"authentication_mode"`
	SSLEnabled         *bool             `json:"ssl"`
	TimeoutSeconds     int               `json:"timeout_seconds"`
	RetryPolicy        map[string]any    `json:"retry_policy"`
	Enabled            bool              `json:"enabled"`
	MockMode           bool              `json:"mock_mode"`
	EndpointMapping    map[string]string `json:"endpoint_mapping"`
	FieldMapping       map[string]any    `json:"field_mapping"`
	PayloadTemplate    map[string]any    `json:"payload_template"`
	ObjectMapping      map[string]string `json:"object_mapping"`
}

type mappingRequest struct {
	TenantID       string         `json:"tenant_id"`
	ERPType        string         `json:"erp_type"`
	ObjectType     string         `json:"object_type"`
	LocalObject    string         `json:"local_object"`
	ERPObject      string         `json:"erp_object"`
	FieldMapping   map[string]any `json:"field_mapping"`
	TransformRules map[string]any `json:"transform_rules"`
	Enabled        bool           `json:"enabled"`
}

type schedulerRequest struct {
	TenantID       string `json:"tenant_id"`
	ERPType        string `json:"erp_type"`
	JobCode        string `json:"job_code"`
	ObjectType     string `json:"object_type"`
	SyncMode       string `json:"sync_mode"`
	CronExpression string `json:"cron_expression"`
	Enabled        bool   `json:"enabled"`
}

type reconciliationRunRequest struct {
	TenantID    string `json:"tenant_id"`
	ERPType     string `json:"erp_type"`
	WarehouseID string `json:"warehouse_id"`
	Scope       string `json:"scope"`
}

type reconciliationResolveRequest struct {
	Notes string `json:"notes"`
}

type conflictResolveRequest struct {
	Status             string `json:"status"`
	ResolutionStrategy string `json:"resolution_strategy"`
	Notes              string `json:"notes"`
}

type replayJobRequest struct {
	Reason string `json:"reason"`
}

type syncSettingRequest struct {
	TenantID                string `json:"tenant_id"`
	WarehouseID             string `json:"warehouse_id"`
	ERPType                 string `json:"erp_type"`
	ObjectType              string `json:"object_type"`
	SyncBatchSize           int    `json:"sync_batch_size"`
	SyncOverlapMinutes      int    `json:"sync_overlap_minutes"`
	SyncTimeoutSeconds      int    `json:"sync_timeout_seconds"`
	SyncMaxPages            int    `json:"sync_max_pages"`
	SyncObjectEnabled       bool   `json:"sync_object_enabled"`
	CancellationSyncPolicy  string `json:"cancellation_sync_policy"`
	ManualFullResyncAllowed bool   `json:"manual_full_resync_allowed"`
}

func (h *Handler) Types(c *gin.Context) {
	rows, err := h.service.ListERPTypes(shared.ContextFromGin(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	out := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		out = append(out, gin.H{
			"id": row.ID, "type_code": row.ERPCode, "erp_code": row.ERPCode,
			"type_name": row.ERPName, "erp_name": row.ERPName,
			"adapter_key": row.AdapterKey, "is_active": row.IsActive,
		})
	}
	response.OK(c, "ERP adapters retrieved", out)
}

func (h *Handler) FeatureFlag(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	flag, err := h.service.GetFeatureFlag(shared.ContextFromGin(c), tenantID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP feature flag retrieved", flag)
}

func (h *Handler) SaveFeatureFlag(c *gin.Context) {
	var req featureFlagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid request body"))
		return
	}
	tenantID, err := tenantIDFromRequest(c, req.TenantID)
	if err != nil {
		response.Error(c, err)
		return
	}
	flag, err := h.service.SaveFeatureFlag(shared.ContextFromGin(c), tenantID, req.Enabled, normalizeERPType(req.ERPType), currentUserID(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP feature flag saved", flag)
}

func (h *Handler) Connections(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	rows, err := h.service.ListConnections(shared.ContextFromGin(c), tenantID)
	if err != nil {
		response.Error(c, err)
		return
	}
	out := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		out = append(out, connectionResponse(row))
	}
	response.OK(c, "ERP connections retrieved", out)
}

func (h *Handler) SaveConnection(c *gin.Context) {
	var req connectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid request body"))
		return
	}
	tenantID, err := tenantIDFromRequest(c, req.TenantID)
	if err != nil {
		response.Error(c, err)
		return
	}
	ssl := true
	if req.SSLEnabled != nil {
		ssl = *req.SSLEnabled
	}
	conn, err := h.service.SaveConnection(shared.ContextFromGin(c), usecase.SaveConnectionInput{
		TenantID: tenantID, ERPType: normalizeERPType(req.ERPType), ConnectionName: req.ConnectionName,
		BaseURL: req.BaseURL, CompanyDatabase: req.CompanyDatabase, Username: req.Username,
		PasswordSecret: req.PasswordSecret, AuthenticationMode: normalizeAuth(req.AuthenticationMode),
		SSLEnabled: ssl, TimeoutSeconds: req.TimeoutSeconds, RetryPolicy: req.RetryPolicy,
		MockMode: req.MockMode, EndpointMapping: req.EndpointMapping, FieldMapping: req.FieldMapping,
		PayloadTemplate: req.PayloadTemplate, ObjectMapping: req.ObjectMapping, Enabled: req.Enabled, UserID: currentUserID(c),
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP connection saved", connectionResponse(*conn))
}

func (h *Handler) TestConnection(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	result, err := h.service.TestConnection(shared.ContextFromGin(c), tenantID, erpTypeFromQuery(c))
	if err != nil && result == nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP connection tested", result)
}

func (h *Handler) PullPurchaseOrders(c *gin.Context) {
	tenantID, erpType, ok := operationScope(c)
	if !ok {
		return
	}
	result, err := h.service.PullPurchaseOrders(shared.ContextFromGin(c), tenantID, erpType)
	respondOperation(c, result, err)
}

func (h *Handler) PullDeliveryOrders(c *gin.Context) {
	tenantID, erpType, ok := operationScope(c)
	if !ok {
		return
	}
	result, err := h.service.PullDeliveryOrders(shared.ContextFromGin(c), tenantID, erpType)
	respondOperation(c, result, err)
}

func (h *Handler) PushGoodsReceipt(c *gin.Context) {
	var req adapter.GoodsReceipt
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid goods receipt payload"))
		return
	}
	if req.PostingDate.IsZero() {
		req.PostingDate = time.Now().UTC()
	}
	tenantID, erpType, ok := operationScope(c)
	if !ok {
		return
	}
	result, err := h.service.PushGoodsReceipt(shared.ContextFromGin(c), tenantID, erpType, req)
	respondOperation(c, result, err)
}

func (h *Handler) PushGoodsReceiptByReceiving(c *gin.Context) {
	receivingID, err := uuid.Parse(c.Param("receiving_id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid receiving id"))
		return
	}
	tenantID, erpType, ok := operationScope(c)
	if !ok {
		return
	}
	result, err := h.service.PushGoodsReceiptByReceiving(shared.ContextFromGin(c), tenantID, erpType, receivingID, warehouseIDFromContext(c))
	respondOperation(c, result, err)
}

func (h *Handler) GoodsReceipts(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	rows, err := h.service.ListGoodsReceipts(shared.ContextFromGin(c), tenantID, limit(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP goods receipts retrieved", rows)
}

func (h *Handler) PurchaseOrders(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	rows, err := h.service.ListPurchaseOrders(shared.ContextFromGin(c), tenantID, limit(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP purchase orders retrieved", rows)
}

func (h *Handler) PurchaseOrderMapping(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid purchase order import id"))
		return
	}
	row, err := h.service.GetPurchaseOrderMapping(shared.ContextFromGin(c), tenantID, id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP purchase order mapping retrieved", row)
}

func (h *Handler) DeliveryOrders(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	rows, err := h.service.ListDeliveryOrders(shared.ContextFromGin(c), tenantID, limit(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP delivery orders retrieved", rows)
}

func (h *Handler) DeliveryOrderMapping(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid delivery order import id"))
		return
	}
	row, err := h.service.GetDeliveryOrderMapping(shared.ContextFromGin(c), tenantID, id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP delivery order mapping retrieved", row)
}

func (h *Handler) GoodsReceiptStatus(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid receiving id"))
		return
	}
	row, err := h.service.GetGoodsReceiptStatus(shared.ContextFromGin(c), tenantID, id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP goods receipt status retrieved", row)
}

func (h *Handler) PushPOD(c *gin.Context) {
	var req adapter.ProofOfDelivery
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid proof of delivery payload"))
		return
	}
	if req.DeliveredAt.IsZero() {
		req.DeliveredAt = time.Now().UTC()
	}
	tenantID, erpType, ok := operationScope(c)
	if !ok {
		return
	}
	result, err := h.service.PushProofOfDelivery(shared.ContextFromGin(c), tenantID, erpType, req)
	respondOperation(c, result, err)
}

func (h *Handler) PushPODByShipment(c *gin.Context) {
	shipmentID, err := uuid.Parse(c.Param("shipment_id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid shipment id"))
		return
	}
	tenantID, erpType, ok := operationScope(c)
	if !ok {
		return
	}
	result, err := h.service.PushProofOfDeliveryByShipment(shared.ContextFromGin(c), tenantID, erpType, shipmentID, warehouseIDFromContext(c))
	respondOperation(c, result, err)
}

func (h *Handler) PODPostings(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	rows, err := h.service.ListProofOfDeliveries(shared.ContextFromGin(c), tenantID, limit(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP POD postings retrieved", rows)
}

func (h *Handler) PODStatus(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	id, err := uuid.Parse(c.Param("shipment_id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid shipment id"))
		return
	}
	row, err := h.service.GetProofOfDeliveryStatus(shared.ContextFromGin(c), tenantID, id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP POD status retrieved", row)
}

func (h *Handler) Mappings(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	rows, err := h.service.ListMappings(shared.ContextFromGin(c), tenantID, erpTypeFromQuery(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	out := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		out = append(out, mappingResponse(row))
	}
	response.OK(c, "ERP mappings retrieved", out)
}

func (h *Handler) SaveMapping(c *gin.Context) {
	var req mappingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid mapping payload"))
		return
	}
	tenantID, err := tenantIDFromRequest(c, req.TenantID)
	if err != nil {
		response.Error(c, err)
		return
	}
	row, err := h.service.SaveMapping(shared.ContextFromGin(c), &domain.ObjectMapping{
		TenantID: tenantID, ERPType: normalizeERPType(req.ERPType), ObjectType: req.ObjectType,
		LocalObjectType: req.LocalObject, ERPObjectType: req.ERPObject, FieldMapping: mustRaw(req.FieldMapping),
		TransformRules: mustRaw(req.TransformRules), Enabled: req.Enabled,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP mapping saved", mappingResponse(*row))
}

func (h *Handler) Schedulers(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	rows, err := h.service.ListSchedulers(shared.ContextFromGin(c), tenantID, erpTypeFromQuery(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	out := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		out = append(out, schedulerResponse(row))
	}
	response.OK(c, "ERP schedulers retrieved", out)
}

func (h *Handler) SaveScheduler(c *gin.Context) {
	var req schedulerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid scheduler payload"))
		return
	}
	tenantID, err := tenantIDFromRequest(c, req.TenantID)
	if err != nil {
		response.Error(c, err)
		return
	}
	row, err := h.service.SaveScheduler(shared.ContextFromGin(c), &domain.Scheduler{
		TenantID: tenantID, ERPType: normalizeERPType(req.ERPType), JobName: req.JobCode,
		ObjectType: req.ObjectType, SyncDirection: "inbound", SyncMode: domain.SyncMode(strings.ToLower(req.SyncMode)),
		CronExpression: req.CronExpression, Enabled: req.Enabled, LastStatus: "IDLE",
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP scheduler saved", schedulerResponse(*row))
}

func (h *Handler) SyncLogs(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	rows, err := h.service.ListSyncLogs(shared.ContextFromGin(c), tenantID, limit(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP sync logs retrieved", rows)
}

func (h *Handler) PayloadLogs(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	rows, err := h.service.ListPayloadLogs(shared.ContextFromGin(c), tenantID, limit(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP payload logs retrieved", rows)
}

func (h *Handler) Errors(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	rows, err := h.service.ListErrorLogs(shared.ContextFromGin(c), tenantID, limit(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP errors retrieved", rows)
}

func (h *Handler) RetryQueue(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	rows, err := h.service.ListRetryQueue(shared.ContextFromGin(c), tenantID, limit(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP retry queue retrieved", rows)
}

func (h *Handler) RetryJob(c *gin.Context)   { h.retry(c, false) }
func (h *Handler) RetryError(c *gin.Context) { h.retry(c, true) }

func (h *Handler) retry(c *gin.Context, fromError bool) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid retry id"))
		return
	}
	if fromError {
		err = h.service.RetryError(shared.ContextFromGin(c), tenantID, id)
	} else {
		err = h.service.RetryJob(shared.ContextFromGin(c), tenantID, id)
	}
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP retry queued", gin.H{"id": id})
}

func (h *Handler) ReplayJob(c *gin.Context) {
	var req replayJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid replay payload"))
		return
	}
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid replay job id"))
		return
	}
	job, err := h.service.ReplayJob(shared.ContextFromGin(c), tenantID, id, req.Reason, currentUserID(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP replay queued", job)
}

func (h *Handler) Health(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	health, err := h.service.Health(shared.ContextFromGin(c), tenantID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP health retrieved", health)
}

func (h *Handler) Metrics(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	metrics, err := h.service.GetOperationalMetrics(shared.ContextFromGin(c), tenantID, erpTypeFromQuery(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP operational metrics retrieved", metrics)
}

func (h *Handler) SyncCheckpoints(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	rows, err := h.service.ListSyncCheckpoints(shared.ContextFromGin(c), tenantID, erpTypeFromQuery(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP sync checkpoints retrieved", rows)
}

func (h *Handler) SyncSettings(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	rows, err := h.service.ListSyncSettings(shared.ContextFromGin(c), tenantID, erpTypeFromQuery(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP sync settings retrieved", rows)
}

func (h *Handler) SaveSyncSetting(c *gin.Context) {
	var req syncSettingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid sync setting payload"))
		return
	}
	tenantID, err := tenantIDFromRequest(c, req.TenantID)
	if err != nil {
		response.Error(c, err)
		return
	}
	warehouseID, err := optionalUUID(req.WarehouseID)
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid warehouse id"))
		return
	}
	setting, err := h.service.SaveSyncSetting(shared.ContextFromGin(c), &domain.SyncSetting{
		TenantID:                tenantID,
		WarehouseID:             warehouseID,
		AdapterType:             normalizeERPType(req.ERPType),
		ObjectType:              req.ObjectType,
		SyncBatchSize:           req.SyncBatchSize,
		SyncOverlapMinutes:      req.SyncOverlapMinutes,
		SyncTimeoutSeconds:      req.SyncTimeoutSeconds,
		SyncMaxPages:            req.SyncMaxPages,
		SyncObjectEnabled:       req.SyncObjectEnabled,
		CancellationSyncPolicy:  req.CancellationSyncPolicy,
		ManualFullResyncAllowed: req.ManualFullResyncAllowed,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP sync setting saved", setting)
}

func (h *Handler) RunReconciliation(c *gin.Context) {
	var req reconciliationRunRequest
	_ = c.ShouldBindJSON(&req)
	tenantID, err := tenantIDFromRequest(c, req.TenantID)
	if err != nil {
		response.Error(c, err)
		return
	}
	warehouseID, err := optionalUUID(req.WarehouseID)
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid warehouse id"))
		return
	}
	erpType := erpTypeFromQuery(c)
	if req.ERPType != "" {
		erpType = normalizeERPType(req.ERPType)
	}
	result, err := h.service.RunReconciliation(shared.ContextFromGin(c), usecase.ReconciliationRunInput{
		TenantID:    tenantID,
		ERPType:     erpType,
		WarehouseID: warehouseID,
		Scope:       defaultString(req.Scope, "MANUAL"),
		UserID:      currentUserID(c),
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP reconciliation completed", result)
}

func (h *Handler) RunDocumentReconciliation(c *gin.Context) {
	documentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid document id"))
		return
	}
	tenantID, erpType, ok := operationScope(c)
	if !ok {
		return
	}
	result, err := h.service.RunReconciliation(shared.ContextFromGin(c), usecase.ReconciliationRunInput{
		TenantID:   tenantID,
		ERPType:    erpType,
		DocumentID: &documentID,
		Scope:      "DOCUMENT",
		UserID:     currentUserID(c),
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP document reconciliation completed", result)
}

func (h *Handler) Reconciliation(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	runID, err := optionalUUID(c.Query("run_id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid run id"))
		return
	}
	result, err := h.service.ListReconciliation(shared.ContextFromGin(c), tenantID, runID, reconciliationStatuses(c.Query("status")), limit(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP reconciliation retrieved", result)
}

func (h *Handler) ReconciliationDetail(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid reconciliation id"))
		return
	}
	row, err := h.service.GetReconciliationItem(shared.ContextFromGin(c), tenantID, id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP reconciliation detail retrieved", row)
}

func (h *Handler) ResolveReconciliation(c *gin.Context) {
	var req reconciliationResolveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid resolution payload"))
		return
	}
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid reconciliation id"))
		return
	}
	if err := h.service.ResolveReconciliationItem(shared.ContextFromGin(c), tenantID, id, req.Notes, currentUserID(c)); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP reconciliation item resolved", gin.H{"id": id})
}

func (h *Handler) RetryReconciliation(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid reconciliation id"))
		return
	}
	result, err := h.service.RetryReconciliationItem(shared.ContextFromGin(c), tenantID, id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP reconciliation retry completed", result)
}

func (h *Handler) DetectConflicts(c *gin.Context) {
	var req reconciliationRunRequest
	_ = c.ShouldBindJSON(&req)
	tenantID, err := tenantIDFromRequest(c, req.TenantID)
	if err != nil {
		response.Error(c, err)
		return
	}
	warehouseID, err := optionalUUID(req.WarehouseID)
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid warehouse id"))
		return
	}
	erpType := erpTypeFromQuery(c)
	if req.ERPType != "" {
		erpType = normalizeERPType(req.ERPType)
	}
	result, err := h.service.RunConflictDetection(shared.ContextFromGin(c), usecase.ConflictDetectionInput{
		TenantID:    tenantID,
		ERPType:     erpType,
		WarehouseID: warehouseID,
		UserID:      currentUserID(c),
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP conflict detection completed", result)
}

func (h *Handler) DetectDocumentConflicts(c *gin.Context) {
	documentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid document id"))
		return
	}
	tenantID, erpType, ok := operationScope(c)
	if !ok {
		return
	}
	result, err := h.service.RunConflictDetection(shared.ContextFromGin(c), usecase.ConflictDetectionInput{
		TenantID:   tenantID,
		ERPType:    erpType,
		DocumentID: &documentID,
		UserID:     currentUserID(c),
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP document conflict detection completed", result)
}

func (h *Handler) Conflicts(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	result, err := h.service.ListConflicts(shared.ContextFromGin(c), tenantID, conflictStatuses(c.Query("status")), limit(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP conflicts retrieved", result)
}

func (h *Handler) ConflictDetail(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid conflict id"))
		return
	}
	row, err := h.service.GetConflict(shared.ContextFromGin(c), tenantID, id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP conflict detail retrieved", row)
}

func (h *Handler) ConflictAudit(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid conflict id"))
		return
	}
	rows, err := h.service.ListConflictAudit(shared.ContextFromGin(c), tenantID, id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP conflict audit retrieved", rows)
}

func (h *Handler) ResolveConflict(c *gin.Context) {
	var req conflictResolveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid conflict resolution payload"))
		return
	}
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid conflict id"))
		return
	}
	err = h.service.ResolveConflict(
		shared.ContextFromGin(c),
		tenantID,
		id,
		domain.ConflictStatus(strings.ToUpper(strings.TrimSpace(req.Status))),
		domain.ConflictResolutionStrategy(strings.ToUpper(strings.TrimSpace(req.ResolutionStrategy))),
		req.Notes,
		currentUserID(c),
	)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP conflict resolved", gin.H{"id": id})
}

func operationScope(c *gin.Context) (uuid.UUID, domain.ERPType, bool) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return uuid.Nil, "", false
	}
	return tenantID, erpTypeFromQuery(c), true
}

func respondOperation(c *gin.Context, result any, err error) {
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP operation completed", result)
}

func tenantID(c *gin.Context) (uuid.UUID, error) {
	return tenantIDFromRequest(c, c.Query("tenant_id"))
}

func tenantIDFromRequest(c *gin.Context, raw string) (uuid.UUID, error) {
	contextTenant := middleware.GetTenantID(c)
	principal := middleware.GetPrincipal(c)
	if raw == "" {
		raw = contextTenant
	}
	if raw == "" {
		return uuid.Nil, apperr.ErrTenantViolation()
	}
	if contextTenant != "" && !principal.IsSuperAdmin() && raw != contextTenant {
		return uuid.Nil, apperr.ErrTenantViolation()
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, apperr.ErrBadRequest("invalid tenant id")
	}
	return id, nil
}

func currentUserID(c *gin.Context) *uuid.UUID {
	raw := c.GetString("user_id")
	if raw == "" {
		return nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil
	}
	return &id
}

func warehouseIDFromContext(c *gin.Context) *uuid.UUID {
	raw := c.GetString(middleware.CtxWarehouseID)
	if raw == "" {
		raw = c.GetHeader(middleware.HeaderWarehouseID)
	}
	if raw == "" {
		return nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil
	}
	return &id
}

func erpTypeFromQuery(c *gin.Context) domain.ERPType {
	if v := c.Query("adapter_type"); v != "" {
		return normalizeERPType(v)
	}
	if v := c.Query("erp_type"); v != "" {
		return normalizeERPType(v)
	}
	return domain.ERPTypeMock
}

func normalizeERPType(v string) domain.ERPType {
	switch strings.ToUpper(strings.TrimSpace(v)) {
	case "SAP_BUSINESS_ONE", "SAPB1", "SAP_B1":
		return domain.ERPTypeSAPB1
	case "GENERIC_REST", "GENERIC_REST_ERP":
		return domain.ERPTypeGenericREST
	case "MOCK", "MOCK_ERP", "":
		return domain.ERPTypeMock
	default:
		return domain.ERPType(v)
	}
}

func normalizeAuth(v string) domain.AuthMode {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "service_layer", "service layer":
		return domain.AuthModeServiceLayer
	case "oauth2":
		return domain.AuthModeOAuth2
	case "api_key", "api key":
		return domain.AuthModeAPIKey
	case "bearer":
		return domain.AuthModeBearer
	case "basic":
		return domain.AuthModeBasic
	default:
		return domain.AuthModeNone
	}
}

func limit(c *gin.Context) int {
	n, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	return n
}

func optionalUUID(raw string) (*uuid.UUID, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func reconciliationStatuses(raw string) []domain.ReconciliationStatus {
	if strings.TrimSpace(raw) == "" || strings.EqualFold(raw, "ALL") {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]domain.ReconciliationStatus, 0, len(parts))
	for _, part := range parts {
		if v := strings.TrimSpace(part); v != "" {
			out = append(out, domain.ReconciliationStatus(strings.ToUpper(v)))
		}
	}
	return out
}

func conflictStatuses(raw string) []domain.ConflictStatus {
	if strings.TrimSpace(raw) == "" || strings.EqualFold(raw, "ALL") {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]domain.ConflictStatus, 0, len(parts))
	for _, part := range parts {
		if v := strings.TrimSpace(part); v != "" {
			out = append(out, domain.ConflictStatus(strings.ToUpper(v)))
		}
	}
	return out
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}

func mustRaw(v any) []byte {
	if v == nil {
		return []byte("{}")
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return []byte("{}")
	}
	return raw
}

func rawObject(raw []byte) map[string]any {
	out := map[string]any{}
	_ = json.Unmarshal(raw, &out)
	return out
}

func mappingResponse(row domain.ObjectMapping) gin.H {
	return gin.H{
		"id": row.ID, "tenant_id": row.TenantID, "erp_type": row.ERPType, "object_type": row.ObjectType,
		"local_object": row.LocalObjectType, "erp_object": row.ERPObjectType,
		"field_mapping": rawObject(row.FieldMapping), "transform_rules": rawObject(row.TransformRules), "enabled": row.Enabled,
	}
}

func connectionResponse(row domain.Connection) gin.H {
	return gin.H{
		"id": row.ID, "tenant_id": row.TenantID, "erp_type": row.ERPType,
		"connection_name": row.ConnectionName, "base_url": row.BaseURL, "company_database": row.CompanyDatabase,
		"username": row.Username, "authentication_mode": strings.ToUpper(string(row.AuthenticationMode)),
		"ssl": row.SSLEnabled, "ssl_enabled": row.SSLEnabled, "timeout_seconds": row.TimeoutSeconds,
		"retry_policy": rawObject(row.RetryPolicy), "sync_mode": "MANUAL", "enabled": row.Enabled,
		"mock_mode": row.MockMode, "endpoint_mapping": rawObject(row.EndpointMapping), "field_mapping": rawObject(row.FieldMapping),
		"payload_template": rawObject(row.PayloadTemplate), "object_mapping": rawObject(row.ObjectMapping),
		"last_test_result": rawObject(row.LastTestResult), "connection_status": row.ConnectionStatus,
		"last_success": row.LastSuccess, "last_failure": row.LastFailure, "last_failure_reason": row.LastError,
		"last_error": row.LastError, "created_at": row.CreatedAt, "updated_at": row.UpdatedAt,
	}
}

func schedulerResponse(row domain.Scheduler) gin.H {
	return gin.H{
		"id": row.ID, "tenant_id": row.TenantID, "erp_type": row.ERPType, "job_code": row.JobName,
		"object_type": row.ObjectType, "sync_mode": strings.ToUpper(string(row.SyncMode)),
		"cron_expression": row.CronExpression, "enabled": row.Enabled, "status": row.LastStatus,
		"last_run_at": row.LastRunAt, "next_run_at": row.NextRunAt,
	}
}
