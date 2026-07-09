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
	viewPerm := rbac.Permission("erp.view")
	writePerm := rbac.Permission("erp.configure")

	legacy := rg.Group("/erp")
	legacy.Use(authMw, middleware.TenantScope())
	{
		legacy.GET("/types", middleware.RequirePermission(viewPerm), h.Types)
		legacy.GET("/feature-flag", middleware.RequirePermission(viewPerm), h.FeatureFlag)
		legacy.PUT("/feature-flag", middleware.RequirePermission(writePerm), h.SaveFeatureFlag)
		legacy.GET("/connections", middleware.RequirePermission(viewPerm), h.Connections)
		legacy.POST("/connections", middleware.RequirePermission(writePerm), h.SaveConnection)
		legacy.PUT("/connections/:id", middleware.RequirePermission(writePerm), h.SaveConnection)
		legacy.POST("/connections/:id/test", middleware.RequirePermission(writePerm), h.TestConnection)
		legacy.GET("/mappings", middleware.RequirePermission(viewPerm), h.Mappings)
		legacy.PUT("/mappings", middleware.RequirePermission(writePerm), h.SaveMapping)
		legacy.GET("/scheduler", middleware.RequirePermission(viewPerm), h.Schedulers)
		legacy.PUT("/scheduler", middleware.RequirePermission(writePerm), h.SaveScheduler)
		legacy.GET("/logs/sync", middleware.RequirePermission(viewPerm), h.SyncLogs)
		legacy.GET("/logs/payloads", middleware.RequirePermission(viewPerm), h.PayloadLogs)
		legacy.GET("/logs/errors", middleware.RequirePermission(viewPerm), h.Errors)
		legacy.GET("/retry-queue", middleware.RequirePermission(viewPerm), h.RetryQueue)
		legacy.POST("/retry-queue/:id/retry", middleware.RequirePermission(writePerm), h.RetryJob)
		legacy.GET("/health", middleware.RequirePermission(viewPerm), h.Health)
	}

	integration := rg.Group("/integration/erp")
	integration.Use(authMw, middleware.TenantScope())
	{
		integration.GET("/adapters", middleware.RequirePermission(viewPerm), h.Types)
		integration.POST("/test-connection", middleware.RequirePermission(writePerm), h.TestConnection)
		integration.POST("/purchase-orders/pull", middleware.RequirePermission(writePerm), h.PullPurchaseOrders)
		integration.GET("/purchase-orders/imported", middleware.RequirePermission(viewPerm), h.PurchaseOrders)
		integration.GET("/purchase-orders/:id/mapping", middleware.RequirePermission(viewPerm), h.PurchaseOrderMapping)
		integration.POST("/delivery-orders/pull", middleware.RequirePermission(writePerm), h.PullDeliveryOrders)
		integration.GET("/delivery-orders/imported", middleware.RequirePermission(viewPerm), h.DeliveryOrders)
		integration.GET("/delivery-orders/:id/mapping", middleware.RequirePermission(viewPerm), h.DeliveryOrderMapping)
		integration.POST("/goods-receipts/:receiving_id/push", middleware.RequirePermission(writePerm), h.PushGoodsReceiptByReceiving)
		integration.GET("/goods-receipts", middleware.RequirePermission(viewPerm), h.GoodsReceipts)
		integration.GET("/goods-receipts/:id/status", middleware.RequirePermission(viewPerm), h.GoodsReceiptStatus)
		integration.POST("/goods-receipts/push", middleware.RequirePermission(writePerm), h.PushGoodsReceipt)
		integration.GET("/pod", middleware.RequirePermission(viewPerm), h.PODPostings)
		integration.GET("/pod/:shipment_id/status", middleware.RequirePermission(viewPerm), h.PODStatus)
		integration.POST("/pod/:shipment_id/push", middleware.RequirePermission(writePerm), h.PushPODByShipment)
		integration.POST("/pod-manual/push", middleware.RequirePermission(writePerm), h.PushPOD)
		integration.GET("/sync-logs", middleware.RequirePermission(viewPerm), h.SyncLogs)
		integration.GET("/payload-logs", middleware.RequirePermission(viewPerm), h.PayloadLogs)
		integration.GET("/errors", middleware.RequirePermission(viewPerm), h.Errors)
		integration.POST("/errors/:id/retry", middleware.RequirePermission(writePerm), h.RetryError)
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
		err = h.service.RetryError(shared.ContextFromGin(c), tenantID, id)
	}
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP retry queued", gin.H{"id": id})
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
	if raw == "" {
		raw = middleware.GetTenantID(c)
	}
	if raw == "" {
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
