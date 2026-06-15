package http

import (
	"encoding/json"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/forms/domain"
	"github.com/rifqyar/wms-backend/internal/forms/repository"
	"github.com/rifqyar/wms-backend/internal/forms/usecase"
	"github.com/rifqyar/wms-backend/internal/shared"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
)

type Handler struct {
	service usecase.FormService
}

func NewHandler(service usecase.FormService) *Handler {
	return &Handler{service: service}
}

func RegisterRoutes(rg *gin.RouterGroup, h *Handler, authMw gin.HandlerFunc) {
	forms := rg.Group("/forms")
	forms.Use(authMw, middleware.TenantScope())
	{
		forms.GET("/resolve", middleware.RequirePermission(rbac.PermissionFormsView), h.Resolve)
		forms.GET("", middleware.RequirePermission(rbac.PermissionFormsView), h.List)
		forms.POST("/submit", middleware.RequirePermission(rbac.PermissionFormsSubmit), h.Submit)
		forms.GET("/submissions/:reference_type/:reference_id", middleware.RequirePermission(rbac.PermissionFormsView), h.GetSubmissions)
		forms.GET("/:id", middleware.RequirePermission(rbac.PermissionFormsView), h.Get)
		forms.POST("", middleware.RequirePermission(rbac.PermissionFormsCreate), h.Create)
		forms.PUT("/:id", middleware.RequirePermission(rbac.PermissionFormsUpdate), h.Update)
		forms.POST("/:id/versions", middleware.RequirePermission(rbac.PermissionFormsVersionManage), h.CreateVersion)
		forms.POST("/:id/activate-version", middleware.RequirePermission(rbac.PermissionFormsActivate), h.ActivateVersion)
	}
}

type formRequest struct {
	TenantID           *uuid.UUID     `json:"tenant_id"`
	WarehouseID        *uuid.UUID     `json:"warehouse_id"`
	ProductID          *uuid.UUID     `json:"product_id"`
	CategoryID         *uuid.UUID     `json:"category_id"`
	IndustryType       string         `json:"industry_type"`
	ProcessType        string         `json:"process_type"`
	FormCode           string         `json:"form_code"`
	FormName           string         `json:"form_name"`
	ModuleCode         string         `json:"module_code"`
	AllowUnknownFields bool           `json:"allow_unknown_fields"`
	IsActive           *bool          `json:"is_active"`
	Fields             []fieldRequest `json:"fields"`
}

type createVersionRequest struct {
	VersionNo  int             `json:"version_no"`
	SchemaJSON json.RawMessage `json:"schema_json"`
	Fields     []fieldRequest  `json:"fields"`
}

type activateVersionRequest struct {
	VersionID uuid.UUID `json:"version_id"`
}

type submitRequest struct {
	WarehouseID   *uuid.UUID      `json:"warehouse_id"`
	FormID        uuid.UUID       `json:"form_id"`
	FormVersionID *uuid.UUID      `json:"form_version_id"`
	ProcessType   string          `json:"process_type"`
	ReferenceType string          `json:"reference_type"`
	ReferenceID   uuid.UUID       `json:"reference_id"`
	DynamicData   json.RawMessage `json:"dynamic_data"`
}

type fieldRequest struct {
	FieldKey        string          `json:"field_key"`
	FieldLabel      string          `json:"field_label"`
	FieldType       string          `json:"field_type"`
	IsRequired      bool            `json:"is_required"`
	SortOrder       int             `json:"sort_order"`
	DefaultValue    *string         `json:"default_value"`
	Placeholder     string          `json:"placeholder"`
	HelpText        string          `json:"help_text"`
	Options         json.RawMessage `json:"options"`
	ValidationRules json.RawMessage `json:"validation_rules"`
	VisibilityRules json.RawMessage `json:"visibility_rules"`
	Unit            string          `json:"unit"`
	GroupName       string          `json:"group_name"`
	SectionName     string          `json:"section_name"`
}

type formResponse struct {
	ID                 uuid.UUID           `json:"id"`
	TenantID           *uuid.UUID          `json:"tenant_id,omitempty"`
	WarehouseID        *uuid.UUID          `json:"warehouse_id,omitempty"`
	ProductID          *uuid.UUID          `json:"product_id,omitempty"`
	CategoryID         *uuid.UUID          `json:"category_id,omitempty"`
	IndustryType       domain.IndustryType `json:"industry_type"`
	ProcessType        domain.ProcessType  `json:"process_type"`
	FormCode           string              `json:"form_code"`
	FormName           string              `json:"form_name"`
	ModuleCode         string              `json:"module_code,omitempty"`
	CurrentVersion     int                 `json:"current_version"`
	ActiveVersionID    *uuid.UUID          `json:"active_version_id,omitempty"`
	AllowUnknownFields bool                `json:"allow_unknown_fields"`
	IsActive           bool                `json:"is_active"`
	ActiveVersion      *versionResponse    `json:"active_version,omitempty"`
	Versions           []versionResponse   `json:"versions,omitempty"`
}

type versionResponse struct {
	ID         uuid.UUID       `json:"id"`
	FormID     uuid.UUID       `json:"form_id"`
	VersionNo  int             `json:"version_no"`
	SchemaJSON json.RawMessage `json:"schema_json"`
	IsActive   bool            `json:"is_active"`
	Fields     []fieldResponse `json:"fields,omitempty"`
}

type fieldResponse struct {
	ID              uuid.UUID        `json:"id"`
	FieldKey        string           `json:"field_key"`
	FieldLabel      string           `json:"field_label"`
	FieldType       domain.FieldType `json:"field_type"`
	IsRequired      bool             `json:"is_required"`
	SortOrder       int              `json:"sort_order"`
	DefaultValue    *string          `json:"default_value,omitempty"`
	Placeholder     string           `json:"placeholder,omitempty"`
	HelpText        string           `json:"help_text,omitempty"`
	Options         json.RawMessage  `json:"options"`
	ValidationRules json.RawMessage  `json:"validation_rules"`
	VisibilityRules json.RawMessage  `json:"visibility_rules"`
	Unit            string           `json:"unit,omitempty"`
	GroupName       string           `json:"group_name,omitempty"`
	SectionName     string           `json:"section_name,omitempty"`
}

type submissionResponse struct {
	ID            uuid.UUID          `json:"id"`
	TenantID      uuid.UUID          `json:"tenant_id"`
	WarehouseID   *uuid.UUID         `json:"warehouse_id,omitempty"`
	FormID        uuid.UUID          `json:"form_id"`
	FormVersionID uuid.UUID          `json:"form_version_id"`
	ProcessType   domain.ProcessType `json:"process_type"`
	ReferenceType string             `json:"reference_type"`
	ReferenceID   uuid.UUID          `json:"reference_id"`
	DynamicData   json.RawMessage    `json:"dynamic_data"`
	SubmittedBy   *uuid.UUID         `json:"submitted_by,omitempty"`
	SubmittedAt   string             `json:"submitted_at"`
}

func (h *Handler) Resolve(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	input := usecase.ResolveFormInput{
		TenantID:     tenantID,
		WarehouseID:  parseOptionalUUIDQuery(c, "warehouse_id"),
		IndustryType: domain.IndustryType(strings.TrimSpace(c.Query("industry_type"))),
		ProcessType:  domain.ProcessType(strings.TrimSpace(c.Query("process_type"))),
		ProductID:    parseOptionalUUIDQuery(c, "product_id"),
		CategoryID:   parseOptionalUUIDQuery(c, "category_id"),
	}
	if input.WarehouseID == nil {
		if wid := shared.WarehouseIDFrom(ctx); !wid.IsZero() {
			id := wid.UUID()
			input.WarehouseID = &id
		}
	}

	form, err := h.service.Resolve(ctx, input)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Form resolved successfully", toFormResponse(form))
}

func (h *Handler) List(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	filter := repository.FormFilter{
		TenantID:     &tenantID,
		WarehouseID:  parseOptionalUUIDQuery(c, "warehouse_id"),
		IndustryType: domain.IndustryType(strings.TrimSpace(c.Query("industry_type"))),
		ProcessType:  domain.ProcessType(strings.TrimSpace(c.Query("process_type"))),
		ProductID:    parseOptionalUUIDQuery(c, "product_id"),
		CategoryID:   parseOptionalUUIDQuery(c, "category_id"),
		FormCode:     strings.TrimSpace(c.Query("form_code")),
	}
	if active := strings.TrimSpace(c.Query("is_active")); active != "" {
		val := active == "true" || active == "1"
		filter.IsActive = &val
	}

	forms, err := h.service.List(ctx, filter)
	if err != nil {
		response.Error(c, err)
		return
	}
	out := make([]formResponse, 0, len(forms))
	for _, form := range forms {
		out = append(out, toFormResponse(form))
	}
	response.OK(c, "Forms retrieved successfully", out)
}

func (h *Handler) Submit(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	var req submitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid request body"))
		return
	}
	warehouseID := req.WarehouseID
	if warehouseID == nil {
		if wid := shared.WarehouseIDFrom(ctx); !wid.IsZero() {
			id := wid.UUID()
			warehouseID = &id
		}
	}

	submission, err := h.service.Submit(ctx, usecase.SubmitFormInput{
		TenantID:      tenantID,
		WarehouseID:   warehouseID,
		FormID:        req.FormID,
		FormVersionID: req.FormVersionID,
		ProcessType:   domain.ProcessType(strings.TrimSpace(req.ProcessType)),
		ReferenceType: strings.TrimSpace(req.ReferenceType),
		ReferenceID:   req.ReferenceID,
		DynamicData:   []byte(req.DynamicData),
		SubmittedBy:   currentUserID(c),
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Form submitted successfully", toSubmissionResponse(submission))
}

func (h *Handler) GetSubmissions(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	referenceID, err := uuid.Parse(c.Param("reference_id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid reference id"))
		return
	}
	submissions, err := h.service.GetSubmissions(ctx, tenantID, c.Param("reference_type"), referenceID)
	if err != nil {
		response.Error(c, err)
		return
	}
	out := make([]submissionResponse, 0, len(submissions))
	for _, submission := range submissions {
		out = append(out, toSubmissionResponse(submission))
	}
	response.OK(c, "Form submissions retrieved successfully", out)
}

func (h *Handler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid form id"))
		return
	}
	form, err := h.service.Get(shared.ContextFromGin(c), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Form retrieved successfully", toFormResponse(form))
}

func (h *Handler) Create(c *gin.Context) {
	var req formRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid request body"))
		return
	}
	input := requestToSaveInput(c, req)
	form, err := h.service.Create(shared.ContextFromGin(c), input)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Form created successfully", toFormResponse(form))
}

func (h *Handler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid form id"))
		return
	}
	var req formRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid request body"))
		return
	}
	form, err := h.service.Update(shared.ContextFromGin(c), id, requestToSaveInput(c, req))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Form updated successfully", toFormResponse(form))
}

func (h *Handler) CreateVersion(c *gin.Context) {
	formID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid form id"))
		return
	}
	var req createVersionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid request body"))
		return
	}
	userID := currentUserID(c)
	version, err := h.service.CreateVersion(shared.ContextFromGin(c), formID, usecase.CreateVersionInput{
		VersionNo:  req.VersionNo,
		SchemaJSON: []byte(req.SchemaJSON),
		CreatedBy:  userID,
		Fields:     fieldsToInput(req.Fields),
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Form version created successfully", toVersionResponse(version))
}

func (h *Handler) ActivateVersion(c *gin.Context) {
	formID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid form id"))
		return
	}
	var req activateVersionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid request body"))
		return
	}
	form, err := h.service.ActivateVersion(shared.ContextFromGin(c), formID, req.VersionID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Form version activated successfully", toFormResponse(form))
}

func requestToSaveInput(c *gin.Context, req formRequest) usecase.SaveFormInput {
	tenantID := uuid.UUID(shared.MustTenantID(shared.ContextFromGin(c)))
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	userID := currentUserID(c)
	return usecase.SaveFormInput{
		TenantID:           &tenantID,
		WarehouseID:        req.WarehouseID,
		ProductID:          req.ProductID,
		CategoryID:         req.CategoryID,
		IndustryType:       domain.IndustryType(strings.TrimSpace(req.IndustryType)),
		ProcessType:        domain.ProcessType(strings.TrimSpace(req.ProcessType)),
		FormCode:           req.FormCode,
		FormName:           req.FormName,
		ModuleCode:         req.ModuleCode,
		AllowUnknownFields: req.AllowUnknownFields,
		IsActive:           isActive,
		CreatedBy:          userID,
		UpdatedBy:          userID,
		Fields:             fieldsToInput(req.Fields),
	}
}

func fieldsToInput(fields []fieldRequest) []usecase.FieldInput {
	out := make([]usecase.FieldInput, 0, len(fields))
	for _, field := range fields {
		out = append(out, usecase.FieldInput{
			FieldKey:        field.FieldKey,
			FieldLabel:      field.FieldLabel,
			FieldType:       domain.FieldType(strings.TrimSpace(field.FieldType)),
			IsRequired:      field.IsRequired,
			SortOrder:       field.SortOrder,
			DefaultValue:    field.DefaultValue,
			Placeholder:     field.Placeholder,
			HelpText:        field.HelpText,
			Options:         []byte(field.Options),
			ValidationRules: []byte(field.ValidationRules),
			VisibilityRules: []byte(field.VisibilityRules),
			Unit:            field.Unit,
			GroupName:       field.GroupName,
			SectionName:     field.SectionName,
		})
	}
	return out
}

func toFormResponse(form *domain.Form) formResponse {
	out := formResponse{
		ID:                 form.ID,
		TenantID:           form.TenantID,
		WarehouseID:        form.WarehouseID,
		ProductID:          form.ProductID,
		CategoryID:         form.CategoryID,
		IndustryType:       form.IndustryType,
		ProcessType:        form.ProcessType,
		FormCode:           form.FormCode,
		FormName:           form.FormName,
		ModuleCode:         form.ModuleCode,
		CurrentVersion:     form.CurrentVersion,
		ActiveVersionID:    form.ActiveVersionID,
		AllowUnknownFields: form.AllowUnknownFields,
		IsActive:           form.IsActive,
	}
	if form.ActiveVersion != nil {
		version := toVersionResponse(form.ActiveVersion)
		out.ActiveVersion = &version
	}
	for _, version := range form.Versions {
		out.Versions = append(out.Versions, toVersionResponse(&version))
	}
	return out
}

func toVersionResponse(version *domain.FormVersion) versionResponse {
	out := versionResponse{
		ID:         version.ID,
		FormID:     version.FormID,
		VersionNo:  version.VersionNo,
		SchemaJSON: safeRaw(version.SchemaJSON, []byte("{}")),
		IsActive:   version.IsActive,
	}
	for _, field := range version.Fields {
		out.Fields = append(out.Fields, toFieldResponse(&field))
	}
	return out
}

func toFieldResponse(field *domain.FormField) fieldResponse {
	return fieldResponse{
		ID:              field.ID,
		FieldKey:        field.FieldKey,
		FieldLabel:      field.FieldLabel,
		FieldType:       field.FieldType,
		IsRequired:      field.IsRequired,
		SortOrder:       field.SortOrder,
		DefaultValue:    field.DefaultValue,
		Placeholder:     field.Placeholder,
		HelpText:        field.HelpText,
		Options:         safeRaw(field.Options, []byte("[]")),
		ValidationRules: safeRaw(field.ValidationRules, []byte("{}")),
		VisibilityRules: safeRaw(field.VisibilityRules, []byte("{}")),
		Unit:            field.Unit,
		GroupName:       field.GroupName,
		SectionName:     field.SectionName,
	}
}

func toSubmissionResponse(submission *domain.FormSubmission) submissionResponse {
	return submissionResponse{
		ID:            submission.ID,
		TenantID:      submission.TenantID,
		WarehouseID:   submission.WarehouseID,
		FormID:        submission.FormID,
		FormVersionID: submission.FormVersionID,
		ProcessType:   submission.ProcessType,
		ReferenceType: submission.ReferenceType,
		ReferenceID:   submission.ReferenceID,
		DynamicData:   safeRaw(submission.DynamicData, []byte("{}")),
		SubmittedBy:   submission.SubmittedBy,
		SubmittedAt:   submission.SubmittedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func parseOptionalUUIDQuery(c *gin.Context, key string) *uuid.UUID {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil
	}
	return &id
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

func safeRaw(raw []byte, fallback []byte) json.RawMessage {
	if len(raw) == 0 || !json.Valid(raw) {
		return json.RawMessage(fallback)
	}
	return json.RawMessage(raw)
}
