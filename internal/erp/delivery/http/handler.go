package http

import (
	"context"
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
	erpPerm := rbac.Permission("erp.view")
	writePerm := rbac.Permission("erp.configure")

	legacy := rg.Group("/erp")
	legacy.Use(authMw, middleware.TenantScope())
	{
		legacy.GET("/types", middleware.RequirePermission(erpPerm), h.Types)
		legacy.GET("/feature-flag", middleware.RequirePermission(erpPerm), h.FeatureFlag)
		legacy.PUT("/feature-flag", middleware.RequirePermission(writePerm), h.SaveFeatureFlag)
		legacy.GET("/connections", middleware.RequirePermission(erpPerm), h.Connections)
		legacy.POST("/connections", middleware.RequirePermission(writePerm), h.SaveConnection)
		legacy.PUT("/connections/:id", middleware.RequirePermission(writePerm), h.SaveConnection)
		legacy.POST("/connections/:id/test", middleware.RequirePermission(writePerm), h.TestConnection)
		legacy.GET("/mappings", middleware.RequirePermission(erpPerm), h.Mappings)
		legacy.PUT("/mappings", middleware.RequirePermission(writePerm), h.SaveMapping)
		legacy.GET("/scheduler", middleware.RequirePermission(erpPerm), h.Schedulers)
		legacy.PUT("/scheduler", middleware.RequirePermission(writePerm), h.SaveScheduler)
		legacy.GET("/logs/sync", middleware.RequirePermission(erpPerm), h.SyncLogs)
		legacy.GET("/logs/payloads", middleware.RequirePermission(erpPerm), h.PayloadLogs)
		legacy.GET("/logs/errors", middleware.RequirePermission(erpPerm), h.Errors)
		legacy.GET("/retry-queue", middleware.RequirePermission(erpPerm), h.RetryQueue)
		legacy.POST("/retry-queue/:id/retry", middleware.RequirePermission(writePerm), h.RetryError)
		legacy.GET("/health", middleware.RequirePermission(erpPerm), h.Health)
	}

	integration := rg.Group("/integration/erp")
	integration.Use(authMw, middleware.TenantScope())
	{
		integration.GET("/adapters", middleware.RequirePermission(erpPerm), h.Types)
		integration.POST("/test-connection", middleware.RequirePermission(writePerm), h.TestConnection)
		integration.POST("/purchase-orders/pull", middleware.RequirePermission(writePerm), h.PullPurchaseOrders)
		integration.POST("/delivery-orders/pull", middleware.RequirePermission(writePerm), h.PullDeliveryOrders)
		integration.POST("/goods-receipts/push", middleware.RequirePermission(writePerm), h.PushGoodsReceipt)
		integration.POST("/pod/push", middleware.RequirePermission(writePerm), h.PushPOD)
		integration.GET("/sync-logs", middleware.RequirePermission(erpPerm), h.SyncLogs)
		integration.GET("/payload-logs", middleware.RequirePermission(erpPerm), h.PayloadLogs)
		integration.GET("/errors", middleware.RequirePermission(erpPerm), h.Errors)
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
	SyncMode           string            `json:"sync_mode"`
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

type connectionResponse struct {
	ID                 uuid.UUID               `json:"id"`
	TenantID           uuid.UUID               `json:"tenant_id"`
	ERPType            domain.ERPType          `json:"erp_type"`
	ConnectionName     string                  `json:"connection_name"`
	BaseURL            string                  `json:"base_url"`
	CompanyDatabase    string                  `json:"company_database"`
	Username           string                  `json:"username"`
	AuthenticationMode string                  `json:"authentication_mode"`
	SSLEnabled         bool                    `json:"ssl"`
	SSLCompat          bool                    `json:"ssl_enabled"`
	TimeoutSeconds     int                     `json:"timeout_seconds"`
	RetryPolicy        map[string]any          `json:"retry_policy"`
	SyncMode           string                  `json:"sync_mode"`
	Enabled            bool                    `json:"enabled"`
	MockMode           bool                    `json:"mock_mode"`
	EndpointMapping    map[string]string       `json:"endpoint_mapping"`
	FieldMapping       map[string]any          `json:"field_mapping"`
	PayloadTemplate    map[string]any          `json:"payload_template"`
	ObjectMapping      map[string]string       `json:"object_mapping"`
	LastTestResult     map[string]any          `json:"last_test_result"`
	ConnectionStatus   domain.ConnectionStatus `json:"connection_status"`
	LastSuccess        *time.Time              `json:"last_success,omitempty"`
	LastFailure        *time.Time              `json:"last_failure,omitempty"`
	LastError          string                  `json:"last_failure_reason,omitempty"`
	CreatedAt          time.Time               `json:"created_at"`
	UpdatedAt          time.Time               `json:"updated_at"`
}

func (h *Handler) Types(c *gin.Context) {
	rows, err := h.service.ListERPTypes(shared.ContextFromGin(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	out := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		out = append(out, gin.H{"id": row.ID, "type_code": row.ERPCode, "erp_code": row.ERPCode, "type_name": row.ERPName, "erp_name": row.ERPName, "adapter_key": row.AdapterKey, "is_active": row.IsActive})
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
	erpType := normalizeERPType(req.ERPType)
	flag, err := h.service.SaveFeatureFlag(shared.ContextFromGin(c), tenantID, req.Enabled, erpType, currentUserID(c))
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
	out := make([]connectionResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, newConnectionResponse(row))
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
		SSLEnabled: ssl, TimeoutSeconds: req.TimeoutSeconds, RetryPolicy: req.RetryPolicy, MockMode: req.MockMode,
		EndpointMapping: req.EndpointMapping, FieldMapping: req.FieldMapping, PayloadTemplate: req.PayloadTemplate,
		ObjectMapping: req.ObjectMapping, Enabled: req.Enabled, UserID: currentUserID(c),
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP connection saved", newConnectionResponse(*conn))
}

func (h *Handler) TestConnection(c *gin.Context) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	erpType := erpTypeFromQuery(c)
	if erpType == domain.ERPTypeMock {
		if v := c.Query("connection_erp_type"); v != "" {
			erpType = normalizeERPType(v)
		}
	}
	result, err := h.service.TestConnection(shared.ContextFromGin(c), tenantID, erpType)
	if err != nil && result == nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP connection tested", result)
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
		out = append(out, gin.H{"id": row.ID, "tenant_id": row.TenantID, "erp_type": row.ERPType, "object_type": row.ObjectType, "local_object": row.LocalObjectType, "erp_object": row.ERPObjectType, "field_mapping": rawObject(row.FieldMapping), "transform_rules": rawObject(row.TransformRules), "enabled": row.Enabled})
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
	row, err := h.service.SaveMapping(shared.ContextFromGin(c), &domain.ObjectMapping{TenantID: tenantID, ERPType: normalizeERPType(req.ERPType), ObjectType: req.ObjectType, LocalObjectType: req.LocalObject, ERPObjectType: req.ERPObject, FieldMapping: mustRaw(req.FieldMapping), TransformRules: mustRaw(req.TransformRules), Enabled: req.Enabled})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP mapping saved", gin.H{"id": row.ID, "tenant_id": row.TenantID, "erp_type": row.ERPType, "object_type": row.ObjectType, "local_object": row.LocalObjectType, "erp_object": row.ERPObjectType, "field_mapping": rawObject(row.FieldMapping), "transform_rules": rawObject(row.TransformRules), "enabled": row.Enabled})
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
		out = append(out, gin.H{"id": row.ID, "tenant_id": row.TenantID, "erp_type": row.ERPType, "job_code": row.JobName, "object_type": row.ObjectType, "sync_mode": strings.ToUpper(string(row.SyncMode)), "cron_expression": row.CronExpression, "enabled": row.Enabled, "status": row.LastStatus, "last_run_at": row.LastRunAt, "next_run_at": row.NextRunAt})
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
	row, err := h.service.SaveScheduler(shared.ContextFromGin(c), &domain.Scheduler{TenantID: tenantID, ERPType: normalizeERPType(req.ERPType), JobName: req.JobCode, ObjectType: req.ObjectType, SyncDirection: "inbound", SyncMode: domain.SyncMode(strings.ToLower(req.SyncMode)), CronExpression: req.CronExpression, Enabled: req.Enabled, LastStatus: "IDLE"})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP scheduler saved", gin.H{"id": row.ID, "tenant_id": row.TenantID, "erp_type": row.ERPType, "job_code": row.JobName, "object_type": row.ObjectType, "sync_mode": strings.ToUpper(string(row.SyncMode)), "cron_expression": row.CronExpression, "enabled": row.Enabled, "status": row.LastStatus})
}

func (h *Handler) PullPurchaseOrders(c *gin.Context) {
	h.operation(c, func(ctx context.Context, tenant uuid.UUID, erp domain.ERPType) (any, error) {
		return h.service.PullPurchaseOrders(ctx, tenant, erp)
	})
}

func (h *Handler) PullDeliveryOrders(c *gin.Context) {
	h.operation(c, func(ctx context.Context, tenant uuid.UUID, erp domain.ERPType) (any, error) {
		return h.service.PullDeliveryOrders(ctx, tenant, erp)
	})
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
	h.operation(c, func(ctx context.Context, tenant uuid.UUID, erp domain.ERPType) (any, error) {
		return h.service.PushGoodsReceipt(ctx, tenant, erp, req)
	})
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
	h.operation(c, func(ctx context.Context, tenant uuid.UUID, erp domain.ERPType) (any, error) {
		return h.service.PushProofOfDelivery(ctx, tenant, erp, req)
	})
}

func (h *Handler) operation(c *gin.Context, fn func(context.Context, uuid.UUID, domain.ERPType) (any, error)) {
	tenantID, err := tenantID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	ctx := shared.ContextFromGin(c)
	result, err := fn(ctx, tenantID, erpTypeFromQuery(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP operation completed", result)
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

func (h *Handler) RetryError(c *gin.Context) {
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
	if err := h.service.RetryError(shared.ContextFromGin(c), tenantID, id); err != nil {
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

func erpTypeFromQuery(c *gin.Context) domain.ERPType {
	if v := c.Query("adapter_type"); v != "" {
		return normalizeERPType(v)
	}
	if v := c.Query("erp_type"); v != "" {
		return normalizeERPType(v)
	}
	var body struct {
		AdapterType string `json:"adapter_type"`
		ERPType     string `json:"erp_type"`
	}
	if c.Request.Body != nil && c.Request.ContentLength == 0 {
		_ = json.NewDecoder(c.Request.Body).Decode(&body)
	}
	if body.AdapterType != "" {
		return normalizeERPType(body.AdapterType)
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

func newConnectionResponse(conn domain.Connection) connectionResponse {
	return connectionResponse{
		ID: conn.ID, TenantID: conn.TenantID, ERPType: conn.ERPType, ConnectionName: conn.ConnectionName,
		BaseURL: conn.BaseURL, CompanyDatabase: conn.CompanyDatabase, Username: conn.Username,
		AuthenticationMode: strings.ToUpper(string(conn.AuthenticationMode)), SSLEnabled: conn.SSLEnabled, SSLCompat: conn.SSLEnabled,
		TimeoutSeconds: conn.TimeoutSeconds, RetryPolicy: rawObject(conn.RetryPolicy), SyncMode: strings.ToUpper(string(domain.SyncModeManual)),
		Enabled: conn.Enabled, MockMode: conn.MockMode, EndpointMapping: decodeStringMap(conn.EndpointMapping),
		FieldMapping: rawObject(conn.FieldMapping), PayloadTemplate: rawObject(conn.PayloadTemplate), ObjectMapping: decodeStringMap(conn.ObjectMapping),
		LastTestResult: rawObject(conn.LastTestResult), ConnectionStatus: conn.ConnectionStatus, LastSuccess: conn.LastSuccess,
		LastFailure: conn.LastFailure, LastError: conn.LastError, CreatedAt: conn.CreatedAt, UpdatedAt: conn.UpdatedAt,
	}
}

func decodeStringMap(raw []byte) map[string]string {
	out := map[string]string{}
	_ = json.Unmarshal(raw, &out)
	return out
}
package http

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/erp/domain"
	"github.com/rifqyar/wms-backend/internal/erp/usecase"
	"github.com/rifqyar/wms-backend/internal/shared"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
)

type Handler struct {
	service usecase.Service
}

func NewHandler(service usecase.Service) *Handler {
	return &Handler{service: service}
}

func RegisterRoutes(rg *gin.RouterGroup, h *Handler, authMw gin.HandlerFunc) {
	erp := rg.Group("/erp")
	erp.Use(authMw, middleware.TenantScope())
	{
		erp.GET("/types", middleware.RequirePermission(rbac.PermissionERPView), h.ListERPTypes)
		erp.GET("/feature-flag", middleware.RequirePermission(rbac.PermissionERPView), h.GetFeatureFlag)
		erp.PUT("/feature-flag", middleware.RequirePermission(rbac.PermissionERPConfigure), h.SaveFeatureFlag)
		erp.GET("/connections", middleware.RequirePermission(rbac.PermissionERPView), h.ListConnections)
		erp.POST("/connections", middleware.RequirePermission(rbac.PermissionERPConfigure), h.CreateConnection)
		erp.PUT("/connections/:id", middleware.RequirePermission(rbac.PermissionERPConfigure), h.UpdateConnection)
		erp.POST("/connections/:id/test", middleware.RequirePermission(rbac.PermissionERPConfigure), h.TestConnection)
		erp.GET("/mappings", middleware.RequirePermission(rbac.PermissionERPMapping), h.ListMappings)
		erp.PUT("/mappings", middleware.RequirePermission(rbac.PermissionERPMapping), h.SaveMapping)
		erp.GET("/scheduler", middleware.RequirePermission(rbac.PermissionERPScheduler), h.ListSchedulers)
		erp.PUT("/scheduler", middleware.RequirePermission(rbac.PermissionERPScheduler), h.SaveScheduler)
		erp.GET("/logs/sync", middleware.RequirePermission(rbac.PermissionERPLogs), h.ListSyncLogs)
		erp.GET("/logs/errors", middleware.RequirePermission(rbac.PermissionERPLogs), h.ListErrorLogs)
		erp.GET("/logs/payloads", middleware.RequirePermission(rbac.PermissionERPLogs), h.ListPayloadLogs)
		erp.GET("/retry-queue", middleware.RequirePermission(rbac.PermissionERPRetry), h.ListRetryQueue)
		erp.POST("/retry-queue/:id/retry", middleware.RequirePermission(rbac.PermissionERPRetry), h.RetryJob)
		erp.GET("/health", middleware.RequirePermission(rbac.PermissionERPHealth), h.Health)
	}
}

type featureFlagRequest struct {
	TenantID string `json:"tenant_id"`
	Enabled  bool   `json:"enabled"`
	ERPType  string `json:"erp_type"`
}

type connectionRequest struct {
	TenantID           string          `json:"tenant_id"`
	ERPType            string          `json:"erp_type"`
	ConnectionName     string          `json:"connection_name"`
	BaseURL            string          `json:"base_url"`
	CompanyDatabase    string          `json:"company_database"`
	Username           string          `json:"username"`
	PasswordSecret     string          `json:"password_secret"`
	Password           string          `json:"password"`
	AuthenticationMode string          `json:"authentication_mode"`
	SSL                bool            `json:"ssl"`
	TimeoutSeconds     int             `json:"timeout_seconds"`
	RetryPolicy        json.RawMessage `json:"retry_policy"`
	SyncMode           string          `json:"sync_mode"`
	Enabled            bool            `json:"enabled"`
}

type mappingRequest struct {
	TenantID       string          `json:"tenant_id"`
	ConnectionID   *uuid.UUID      `json:"connection_id"`
	ERPType        string          `json:"erp_type"`
	ObjectType     string          `json:"object_type"`
	LocalObject    string          `json:"local_object"`
	ERPObject      string          `json:"erp_object"`
	FieldMapping   json.RawMessage `json:"field_mapping"`
	TransformRules json.RawMessage `json:"transform_rules"`
	Enabled        *bool           `json:"enabled"`
}

type schedulerRequest struct {
	TenantID       string     `json:"tenant_id"`
	ConnectionID   *uuid.UUID `json:"connection_id"`
	JobCode        string     `json:"job_code"`
	ObjectType     string     `json:"object_type"`
	SyncMode       string     `json:"sync_mode"`
	CronExpression string     `json:"cron_expression"`
	Enabled        *bool      `json:"enabled"`
	NextRunAt      *time.Time `json:"next_run_at"`
}

func (h *Handler) ListERPTypes(c *gin.Context) {
	rows, err := h.service.ListERPTypes(shared.ContextFromGin(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP types retrieved successfully", rows)
}

func (h *Handler) GetFeatureFlag(c *gin.Context) {
	tenantID, err := tenantIDFromRequest(c, c.Query("tenant_id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	flag, err := h.service.GetFeatureFlag(shared.ContextFromGin(c), tenantID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP feature flag retrieved successfully", flag)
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
	flag, err := h.service.SaveFeatureFlag(shared.ContextFromGin(c), usecase.SaveFeatureFlagInput{
		TenantID:  tenantID,
		Enabled:   req.Enabled,
		ERPType:   req.ERPType,
		ChangedBy: currentUserID(c),
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP feature flag saved successfully", flag)
}

func (h *Handler) ListConnections(c *gin.Context) {
	tenantID, err := tenantIDFromRequest(c, c.Query("tenant_id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	rows, err := h.service.ListConnections(shared.ContextFromGin(c), tenantID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP connections retrieved successfully", maskConnections(rows))
}

func (h *Handler) CreateConnection(c *gin.Context) {
	req, ok := bindConnection(c)
	if !ok {
		return
	}
	input, err := connectionInputFromRequest(c, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	conn, err := h.service.SaveConnection(shared.ContextFromGin(c), input)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "ERP connection created successfully", maskConnection(conn))
}

func (h *Handler) UpdateConnection(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid connection id"))
		return
	}
	req, ok := bindConnection(c)
	if !ok {
		return
	}
	input, err := connectionInputFromRequest(c, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	conn, err := h.service.UpdateConnection(shared.ContextFromGin(c), input.TenantID, id, input)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP connection updated successfully", maskConnection(conn))
}

func (h *Handler) TestConnection(c *gin.Context) {
	tenantID, err := tenantIDFromRequest(c, c.Query("tenant_id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid connection id"))
		return
	}
	result, err := h.service.TestConnection(shared.ContextFromGin(c), tenantID, id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP connection test completed", result)
}

func (h *Handler) ListMappings(c *gin.Context) {
	tenantID, err := tenantIDFromRequest(c, c.Query("tenant_id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	rows, err := h.service.ListMappings(shared.ContextFromGin(c), tenantID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP mappings retrieved successfully", rows)
}

func (h *Handler) SaveMapping(c *gin.Context) {
	var req mappingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid request body"))
		return
	}
	tenantID, err := tenantIDFromRequest(c, req.TenantID)
	if err != nil {
		response.Error(c, err)
		return
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	row, err := h.service.SaveMapping(shared.ContextFromGin(c), usecase.SaveMappingInput{
		TenantID:       tenantID,
		ConnectionID:   req.ConnectionID,
		ERPType:        req.ERPType,
		ObjectType:     req.ObjectType,
		LocalObject:    req.LocalObject,
		ERPObject:      req.ERPObject,
		FieldMapping:   []byte(req.FieldMapping),
		TransformRules: []byte(req.TransformRules),
		Enabled:        enabled,
		UserID:         currentUserID(c),
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP mapping saved successfully", row)
}

func (h *Handler) ListSchedulers(c *gin.Context) {
	tenantID, err := tenantIDFromRequest(c, c.Query("tenant_id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	rows, err := h.service.ListSchedulers(shared.ContextFromGin(c), tenantID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP scheduler retrieved successfully", rows)
}

func (h *Handler) SaveScheduler(c *gin.Context) {
	var req schedulerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid request body"))
		return
	}
	tenantID, err := tenantIDFromRequest(c, req.TenantID)
	if err != nil {
		response.Error(c, err)
		return
	}
	enabled := false
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	row, err := h.service.SaveScheduler(shared.ContextFromGin(c), usecase.SaveSchedulerInput{
		TenantID:       tenantID,
		ConnectionID:   req.ConnectionID,
		JobCode:        req.JobCode,
		ObjectType:     req.ObjectType,
		SyncMode:       req.SyncMode,
		CronExpression: req.CronExpression,
		Enabled:        enabled,
		NextRunAt:      req.NextRunAt,
		UserID:         currentUserID(c),
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP scheduler saved successfully", row)
}

func (h *Handler) ListSyncLogs(c *gin.Context) {
	tenantID, err := tenantIDFromRequest(c, c.Query("tenant_id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	rows, err := h.service.ListSyncLogs(shared.ContextFromGin(c), tenantID, limitFromQuery(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP sync logs retrieved successfully", rows)
}

func (h *Handler) ListErrorLogs(c *gin.Context) {
	tenantID, err := tenantIDFromRequest(c, c.Query("tenant_id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	rows, err := h.service.ListErrorLogs(shared.ContextFromGin(c), tenantID, limitFromQuery(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP error logs retrieved successfully", rows)
}

func (h *Handler) ListPayloadLogs(c *gin.Context) {
	tenantID, err := tenantIDFromRequest(c, c.Query("tenant_id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	rows, err := h.service.ListPayloadLogs(shared.ContextFromGin(c), tenantID, limitFromQuery(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP payload logs retrieved successfully", rows)
}

func (h *Handler) ListRetryQueue(c *gin.Context) {
	tenantID, err := tenantIDFromRequest(c, c.Query("tenant_id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	rows, err := h.service.ListRetryQueue(shared.ContextFromGin(c), tenantID, limitFromQuery(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP retry queue retrieved successfully", rows)
}

func (h *Handler) RetryJob(c *gin.Context) {
	tenantID, err := tenantIDFromRequest(c, c.Query("tenant_id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	jobID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid retry job id"))
		return
	}
	if err := h.service.RetryJob(shared.ContextFromGin(c), tenantID, jobID); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP retry job queued successfully", gin.H{"id": jobID})
}

func (h *Handler) Health(c *gin.Context) {
	tenantID, err := tenantIDFromRequest(c, c.Query("tenant_id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	health, err := h.service.Health(shared.ContextFromGin(c), tenantID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ERP health retrieved successfully", health)
}

func bindConnection(c *gin.Context) (connectionRequest, bool) {
	var req connectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid request body"))
		return req, false
	}
	return req, true
}

func connectionInputFromRequest(c *gin.Context, req connectionRequest) (usecase.SaveConnectionInput, error) {
	tenantID, err := tenantIDFromRequest(c, req.TenantID)
	if err != nil {
		return usecase.SaveConnectionInput{}, err
	}
	password := req.PasswordSecret
	if password == "" {
		password = req.Password
	}
	return usecase.SaveConnectionInput{
		TenantID:           tenantID,
		ERPType:            req.ERPType,
		ConnectionName:     req.ConnectionName,
		BaseURL:            req.BaseURL,
		CompanyDatabase:    req.CompanyDatabase,
		Username:           req.Username,
		PasswordSecret:     password,
		AuthenticationMode: req.AuthenticationMode,
		SSL:                req.SSL,
		TimeoutSeconds:     req.TimeoutSeconds,
		RetryPolicy:        []byte(req.RetryPolicy),
		SyncMode:           req.SyncMode,
		Enabled:            req.Enabled,
		UserID:             currentUserID(c),
	}, nil
}

func tenantIDFromRequest(c *gin.Context, raw string) (uuid.UUID, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		raw = middleware.GetTenantID(c)
	}
	if raw == "" {
		return uuid.Nil, apperr.ErrBadRequest("tenant_id is required")
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, apperr.ErrBadRequest("invalid tenant_id")
	}
	principal := middleware.GetPrincipal(c)
	if !principal.IsSuperAdmin() && principal.TenantID != id.String() {
		return uuid.Nil, apperr.ErrTenantViolation()
	}
	return id, nil
}

func currentUserID(c *gin.Context) *uuid.UUID {
	raw := c.GetString("user_id")
	if raw == "" {
		raw = middleware.GetPrincipal(c).UserID
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil
	}
	return &id
}

func limitFromQuery(c *gin.Context) int {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	return limit
}

func maskConnection(conn *domain.ERPConnection) *domain.ERPConnection {
	if conn == nil {
		return nil
	}
	copy := *conn
	if copy.PasswordSecret != "" {
		copy.PasswordSecret = "********"
	}
	return &copy
}