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

func maskConnections(connections []domain.ERPConnection) []domain.ERPConnection {
	masked := make([]domain.ERPConnection, len(connections))
	for i := range connections {
		masked[i] = connections[i]
		if masked[i].PasswordSecret != "" {
			masked[i].PasswordSecret = "********"
		}
	}
	return masked
}
