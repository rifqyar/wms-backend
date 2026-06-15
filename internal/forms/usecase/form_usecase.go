package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/forms/domain"
	"github.com/rifqyar/wms-backend/internal/forms/repository"
	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/shared"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type FormService interface {
	Resolve(ctx context.Context, input ResolveFormInput) (*domain.Form, error)
	List(ctx context.Context, filter repository.FormFilter) ([]*domain.Form, error)
	Get(ctx context.Context, id uuid.UUID) (*domain.Form, error)
	Create(ctx context.Context, input SaveFormInput) (*domain.Form, error)
	Update(ctx context.Context, id uuid.UUID, input SaveFormInput) (*domain.Form, error)
	CreateVersion(ctx context.Context, formID uuid.UUID, input CreateVersionInput) (*domain.FormVersion, error)
	ActivateVersion(ctx context.Context, formID, versionID uuid.UUID) (*domain.Form, error)
	Submit(ctx context.Context, input SubmitFormInput) (*domain.FormSubmission, error)
	GetSubmissions(ctx context.Context, tenantID uuid.UUID, referenceType string, referenceID uuid.UUID) ([]*domain.FormSubmission, error)
}

type ResolveFormInput struct {
	TenantID     uuid.UUID
	WarehouseID  *uuid.UUID
	IndustryType domain.IndustryType
	ProcessType  domain.ProcessType
	ProductID    *uuid.UUID
	CategoryID   *uuid.UUID
}

type SaveFormInput struct {
	TenantID           *uuid.UUID
	WarehouseID        *uuid.UUID
	ProductID          *uuid.UUID
	CategoryID         *uuid.UUID
	IndustryType       domain.IndustryType
	ProcessType        domain.ProcessType
	FormCode           string
	FormName           string
	ModuleCode         string
	AllowUnknownFields bool
	IsActive           bool
	CreatedBy          *uuid.UUID
	UpdatedBy          *uuid.UUID
	Fields             []FieldInput
}

type CreateVersionInput struct {
	VersionNo  int
	SchemaJSON []byte
	CreatedBy  *uuid.UUID
	Fields     []FieldInput
}

type SubmitFormInput struct {
	TenantID      uuid.UUID
	WarehouseID   *uuid.UUID
	FormID        uuid.UUID
	FormVersionID *uuid.UUID
	ProcessType   domain.ProcessType
	ReferenceType string
	ReferenceID   uuid.UUID
	DynamicData   []byte
	SubmittedBy   *uuid.UUID
}

type FieldInput struct {
	FieldKey        string
	FieldLabel      string
	FieldType       domain.FieldType
	IsRequired      bool
	SortOrder       int
	DefaultValue    *string
	Placeholder     string
	HelpText        string
	Options         []byte
	ValidationRules []byte
	VisibilityRules []byte
	Unit            string
	GroupName       string
	SectionName     string
}

type formService struct {
	repo repository.FormRepository
	uow  transaction.UnitOfWork
	log  *zap.Logger
}

func NewFormService(repo repository.FormRepository, uow transaction.UnitOfWork, log *zap.Logger) FormService {
	if log == nil {
		log = zap.NewNop()
	}
	return &formService{repo: repo, uow: uow, log: log}
}

func (s *formService) Resolve(ctx context.Context, input ResolveFormInput) (*domain.Form, error) {
	if input.TenantID == uuid.Nil {
		return nil, apperr.ErrBadRequest("tenant_id is required")
	}
	if input.ProcessType == "" {
		return nil, apperr.ErrBadRequest("process_type is required")
	}
	if input.IndustryType == "" {
		input.IndustryType = domain.IndustryGeneral
	}

	candidates, err := s.repo.FindResolutionCandidates(ctx, repository.ResolutionFilter(input))
	if err != nil {
		return nil, err
	}
	var best *domain.Form
	bestScore := -1
	for _, candidate := range candidates {
		score := resolutionScore(candidate, input)
		if score > bestScore {
			best = candidate
			bestScore = score
		}
	}
	if best == nil || best.ActiveVersion == nil {
		return nil, apperr.ErrNotFound("form")
	}
	return best, nil
}

func (s *formService) List(ctx context.Context, filter repository.FormFilter) ([]*domain.Form, error) {
	return s.repo.ListForms(ctx, filter)
}

func (s *formService) Get(ctx context.Context, id uuid.UUID) (*domain.Form, error) {
	if id == uuid.Nil {
		return nil, apperr.ErrBadRequest("form id is required")
	}
	form, err := s.repo.FindFormByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := authorizeFormView(ctx, form); err != nil {
		return nil, err
	}
	return form, nil
}

func (s *formService) Create(ctx context.Context, input SaveFormInput) (*domain.Form, error) {
	if err := validateFormInput(input, true); err != nil {
		return nil, err
	}
	form := &domain.Form{
		ID:                 uuid.New(),
		TenantID:           input.TenantID,
		WarehouseID:        input.WarehouseID,
		ProductID:          input.ProductID,
		CategoryID:         input.CategoryID,
		IndustryType:       defaultIndustry(input.IndustryType),
		ProcessType:        input.ProcessType,
		FormCode:           strings.TrimSpace(input.FormCode),
		FormName:           strings.TrimSpace(input.FormName),
		ModuleCode:         strings.TrimSpace(input.ModuleCode),
		CurrentVersion:     1,
		AllowUnknownFields: input.AllowUnknownFields,
		IsActive:           input.IsActive,
		CreatedBy:          input.CreatedBy,
		UpdatedBy:          input.UpdatedBy,
	}
	if !input.IsActive {
		form.IsActive = false
	}

	version := &domain.FormVersion{
		ID:         uuid.New(),
		TenantID:   input.TenantID,
		FormID:     form.ID,
		VersionNo:  1,
		SchemaJSON: buildSchemaSnapshot(input.Fields),
		IsActive:   true,
		CreatedBy:  input.CreatedBy,
	}
	fields := buildFields(form.ID, version.ID, input.TenantID, input.Fields)

	if err := s.uow.Do(ctx, func(txCtx context.Context) error {
		if err := s.repo.CreateForm(txCtx, form); err != nil {
			return err
		}
		if err := s.repo.CreateVersion(txCtx, version, fields); err != nil {
			return err
		}
		form.ActiveVersionID = &version.ID
		return s.repo.ActivateVersion(txCtx, form.ID, version.ID)
	}); err != nil {
		return nil, err
	}
	return s.repo.FindFormByID(ctx, form.ID)
}

func (s *formService) Update(ctx context.Context, id uuid.UUID, input SaveFormInput) (*domain.Form, error) {
	if id == uuid.Nil {
		return nil, apperr.ErrBadRequest("form id is required")
	}
	if err := validateFormInput(input, false); err != nil {
		return nil, err
	}

	form, err := s.repo.FindFormByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := authorizeTenantOwnedForm(ctx, form); err != nil {
		return nil, err
	}
	form.TenantID = input.TenantID
	form.WarehouseID = input.WarehouseID
	form.ProductID = input.ProductID
	form.CategoryID = input.CategoryID
	form.IndustryType = defaultIndustry(input.IndustryType)
	form.ProcessType = input.ProcessType
	form.FormCode = strings.TrimSpace(input.FormCode)
	form.FormName = strings.TrimSpace(input.FormName)
	form.ModuleCode = strings.TrimSpace(input.ModuleCode)
	form.AllowUnknownFields = input.AllowUnknownFields
	form.IsActive = input.IsActive
	form.UpdatedBy = input.UpdatedBy

	if err := s.uow.Do(ctx, func(txCtx context.Context) error {
		if err := s.repo.UpdateForm(txCtx, form); err != nil {
			return err
		}
		if input.Fields == nil || form.ActiveVersionID == nil {
			return nil
		}
		fields := buildFields(form.ID, *form.ActiveVersionID, form.TenantID, input.Fields)
		return s.repo.ReplaceVersionFields(txCtx, *form.ActiveVersionID, fields)
	}); err != nil {
		return nil, err
	}
	return s.repo.FindFormByID(ctx, id)
}

func (s *formService) CreateVersion(ctx context.Context, formID uuid.UUID, input CreateVersionInput) (*domain.FormVersion, error) {
	if formID == uuid.Nil {
		return nil, apperr.ErrBadRequest("form id is required")
	}
	form, err := s.repo.FindFormByID(ctx, formID)
	if err != nil {
		return nil, err
	}
	if err := authorizeTenantOwnedForm(ctx, form); err != nil {
		return nil, err
	}
	versionNo := input.VersionNo
	if versionNo == 0 {
		versionNo = form.CurrentVersion + 1
	}
	if versionNo <= 0 {
		return nil, apperr.ErrBadRequest("version_no must be greater than zero")
	}
	if err := validateFields(input.Fields); err != nil {
		return nil, err
	}
	schemaJSON := input.SchemaJSON
	if len(schemaJSON) == 0 {
		schemaJSON = buildSchemaSnapshot(input.Fields)
	}

	version := &domain.FormVersion{
		ID:         uuid.New(),
		TenantID:   form.TenantID,
		FormID:     form.ID,
		VersionNo:  versionNo,
		SchemaJSON: schemaJSON,
		IsActive:   false,
		CreatedBy:  input.CreatedBy,
	}
	fields := buildFields(form.ID, version.ID, form.TenantID, input.Fields)
	if err := s.repo.CreateVersion(ctx, version, fields); err != nil {
		return nil, err
	}
	return s.repo.FindVersionByID(ctx, version.ID)
}

func (s *formService) ActivateVersion(ctx context.Context, formID, versionID uuid.UUID) (*domain.Form, error) {
	if formID == uuid.Nil || versionID == uuid.Nil {
		return nil, apperr.ErrBadRequest("form_id and version_id are required")
	}
	form, err := s.repo.FindFormByID(ctx, formID)
	if err != nil {
		return nil, err
	}
	if err := authorizeTenantOwnedForm(ctx, form); err != nil {
		return nil, err
	}
	if err := s.repo.ActivateVersion(ctx, formID, versionID); err != nil {
		return nil, err
	}
	return s.repo.FindFormByID(ctx, formID)
}

func (s *formService) Submit(ctx context.Context, input SubmitFormInput) (*domain.FormSubmission, error) {
	if input.TenantID == uuid.Nil {
		return nil, apperr.ErrBadRequest("tenant_id is required")
	}
	if input.FormID == uuid.Nil {
		return nil, apperr.ErrBadRequest("form_id is required")
	}
	if input.ProcessType == "" {
		return nil, apperr.ErrBadRequest("process_type is required")
	}
	if strings.TrimSpace(input.ReferenceType) == "" {
		return nil, apperr.ErrBadRequest("reference_type is required")
	}
	if input.ReferenceID == uuid.Nil {
		return nil, apperr.ErrBadRequest("reference_id is required")
	}
	if len(input.DynamicData) == 0 || !json.Valid(input.DynamicData) {
		return nil, apperr.ErrBadRequest("dynamic_data must be valid JSON")
	}

	form, err := s.repo.FindFormByID(ctx, input.FormID)
	if err != nil {
		return nil, err
	}
	if err := authorizeFormView(ctx, form); err != nil {
		return nil, err
	}
	if form.TenantID != nil && *form.TenantID != input.TenantID {
		return nil, apperr.ErrTenantViolation()
	}
	if form.ProcessType != input.ProcessType {
		return nil, apperr.ErrValidation("submitted process_type does not match the form process_type")
	}
	if !form.IsActive {
		return nil, apperr.ErrConflict("form is inactive")
	}

	activeVersion := form.ActiveVersion
	if activeVersion == nil {
		activeVersion, err = s.repo.FindActiveVersion(ctx, form.ID)
		if err != nil {
			return nil, err
		}
	}
	if input.FormVersionID != nil && *input.FormVersionID != activeVersion.ID {
		return nil, apperr.ErrConflict("submissions must use the active form version")
	}

	normalizedData, err := validateDynamicData(form, activeVersion, input.DynamicData)
	if err != nil {
		return nil, err
	}
	submission := &domain.FormSubmission{
		ID:            uuid.New(),
		TenantID:      input.TenantID,
		WarehouseID:   input.WarehouseID,
		FormID:        form.ID,
		FormVersionID: activeVersion.ID,
		ProcessType:   input.ProcessType,
		ReferenceType: strings.TrimSpace(input.ReferenceType),
		ReferenceID:   input.ReferenceID,
		DynamicData:   normalizedData,
		SubmittedBy:   input.SubmittedBy,
	}
	if err := s.repo.SaveSubmission(ctx, submission); err != nil {
		return nil, err
	}
	return submission, nil
}

func (s *formService) GetSubmissions(ctx context.Context, tenantID uuid.UUID, referenceType string, referenceID uuid.UUID) ([]*domain.FormSubmission, error) {
	if tenantID == uuid.Nil {
		return nil, apperr.ErrBadRequest("tenant_id is required")
	}
	if strings.TrimSpace(referenceType) == "" {
		return nil, apperr.ErrBadRequest("reference_type is required")
	}
	if referenceID == uuid.Nil {
		return nil, apperr.ErrBadRequest("reference_id is required")
	}
	return s.repo.FindSubmissionsByReference(ctx, tenantID, strings.TrimSpace(referenceType), referenceID)
}

func validateFormInput(input SaveFormInput, requireFields bool) error {
	if strings.TrimSpace(input.FormCode) == "" {
		return apperr.ErrBadRequest("form_code is required")
	}
	if strings.TrimSpace(input.FormName) == "" {
		return apperr.ErrBadRequest("form_name is required")
	}
	if input.ProcessType == "" {
		return apperr.ErrBadRequest("process_type is required")
	}
	if requireFields || input.Fields != nil {
		return validateFields(input.Fields)
	}
	return nil
}

func validateFields(fields []FieldInput) error {
	seen := map[string]struct{}{}
	for _, field := range fields {
		key := strings.TrimSpace(field.FieldKey)
		if key == "" {
			return apperr.ErrBadRequest("field_key is required")
		}
		if _, exists := seen[key]; exists {
			return apperr.ErrConflict("duplicate field_key: " + key)
		}
		seen[key] = struct{}{}
		if strings.TrimSpace(field.FieldLabel) == "" {
			return apperr.ErrBadRequest("field_label is required")
		}
		if field.FieldType == "" {
			return apperr.ErrBadRequest("field_type is required")
		}
	}
	return nil
}

func buildFields(formID, versionID uuid.UUID, tenantID *uuid.UUID, inputs []FieldInput) []*domain.FormField {
	fields := make([]*domain.FormField, 0, len(inputs))
	for i, input := range inputs {
		sortOrder := input.SortOrder
		if sortOrder == 0 {
			sortOrder = i + 1
		}
		fields = append(fields, &domain.FormField{
			ID:              uuid.New(),
			TenantID:        tenantID,
			FormID:          formID,
			FormVersionID:   versionID,
			FieldKey:        strings.TrimSpace(input.FieldKey),
			FieldName:       strings.TrimSpace(input.FieldKey),
			FieldLabel:      strings.TrimSpace(input.FieldLabel),
			FieldType:       input.FieldType,
			IsRequired:      input.IsRequired,
			SortOrder:       sortOrder,
			DefaultValue:    input.DefaultValue,
			Placeholder:     strings.TrimSpace(input.Placeholder),
			HelpText:        strings.TrimSpace(input.HelpText),
			Options:         defaultJSON(input.Options, []byte("[]")),
			ValidationRules: defaultJSON(input.ValidationRules, []byte("{}")),
			VisibilityRules: defaultJSON(input.VisibilityRules, []byte("{}")),
			Unit:            strings.TrimSpace(input.Unit),
			GroupName:       strings.TrimSpace(input.GroupName),
			SectionName:     strings.TrimSpace(input.SectionName),
		})
	}
	return fields
}

func buildSchemaSnapshot(fields []FieldInput) []byte {
	sorted := append([]FieldInput(nil), fields...)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].SortOrder < sorted[j].SortOrder
	})
	payload := map[string]any{
		"fields": sorted,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return []byte(`{"fields":[]}`)
	}
	return raw
}

func defaultJSON(raw []byte, fallback []byte) []byte {
	if len(raw) == 0 || !json.Valid(raw) {
		return fallback
	}
	return raw
}

func defaultIndustry(industry domain.IndustryType) domain.IndustryType {
	if industry == "" {
		return domain.IndustryGeneral
	}
	return industry
}

func resolutionScore(form *domain.Form, input ResolveFormInput) int {
	if form.ProcessType != input.ProcessType || !form.IsActive {
		return -1
	}
	if form.TenantID != nil && *form.TenantID != input.TenantID {
		return -1
	}

	if form.TenantID != nil {
		productOrCategory := matchesOptional(form.ProductID, input.ProductID) || matchesOptional(form.CategoryID, input.CategoryID)
		if input.WarehouseID != nil && form.WarehouseID != nil && *form.WarehouseID == *input.WarehouseID && productOrCategory {
			return 500
		}
		if form.WarehouseID == nil && productOrCategory {
			return 400
		}
		if form.WarehouseID == nil && form.ProductID == nil && form.CategoryID == nil {
			return 300
		}
		return 250
	}

	if form.IndustryType == input.IndustryType && input.IndustryType != domain.IndustryGeneral {
		return 200
	}
	if form.IndustryType == domain.IndustryGeneral {
		return 100
	}
	return -1
}

func matchesOptional(formValue, inputValue *uuid.UUID) bool {
	return formValue != nil && inputValue != nil && *formValue == *inputValue
}

func validateDynamicData(form *domain.Form, version *domain.FormVersion, raw []byte) ([]byte, error) {
	var data map[string]any
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, apperr.ErrBadRequest("dynamic_data must be a JSON object")
	}
	if data == nil {
		return nil, apperr.ErrBadRequest("dynamic_data must be a JSON object")
	}

	fieldByKey := make(map[string]domain.FormField, len(version.Fields))
	for _, field := range version.Fields {
		fieldByKey[field.FieldKey] = field
	}
	if !form.AllowUnknownFields {
		for key := range data {
			if _, ok := fieldByKey[key]; !ok {
				return nil, apperr.ErrValidation("unknown dynamic field").WithDetails(map[string]string{
					key: "field is not defined in this form version",
				})
			}
		}
	}

	fieldErrors := map[string]string{}
	for _, field := range version.Fields {
		value, exists := data[field.FieldKey]
		rules := parseRules(field.ValidationRules)
		if isConditionallyRequired(data, rules) && !exists {
			fieldErrors[field.FieldKey] = "field is required by condition"
			continue
		}
		if (field.IsRequired || ruleBool(rules, "required")) && isEmptyValue(value, exists) {
			fieldErrors[field.FieldKey] = "field is required"
			continue
		}
		if isEmptyValue(value, exists) {
			continue
		}
		if msg := validateFieldValue(field, value, rules); msg != "" {
			fieldErrors[field.FieldKey] = msg
		}
	}
	if len(fieldErrors) > 0 {
		return nil, apperr.ErrValidation("dynamic form validation failed").WithDetails(fieldErrors)
	}
	normalized, err := json.Marshal(data)
	if err != nil {
		return nil, apperr.ErrBadRequest("dynamic_data must be valid JSON")
	}
	return normalized, nil
}

func validateFieldValue(field domain.FormField, value any, rules map[string]any) string {
	switch field.FieldType {
	case domain.FieldTypeText, domain.FieldTypeTextarea, domain.FieldTypeBarcode,
		domain.FieldTypeSelect, domain.FieldTypeDate, domain.FieldTypeDateTime,
		domain.FieldTypeFileUpload, domain.FieldTypeImageUpload:
		text, ok := value.(string)
		if !ok {
			return "must be a string"
		}
		if field.FieldType == domain.FieldTypeDate && !isDate(text) {
			return "must be a date in YYYY-MM-DD format"
		}
		if field.FieldType == domain.FieldTypeDateTime && !isDateTime(text) {
			return "must be a valid datetime"
		}
		if msg := validateStringRules(text, rules); msg != "" {
			return msg
		}
		if field.FieldType == domain.FieldTypeSelect {
			return validateEnum(text, rules, field.Options)
		}
	case domain.FieldTypeMultiSelect:
		values, ok := value.([]any)
		if !ok {
			return "must be an array"
		}
		for _, rawItem := range values {
			item, ok := rawItem.(string)
			if !ok {
				return "all selected values must be strings"
			}
			if msg := validateEnum(item, rules, field.Options); msg != "" {
				return msg
			}
		}
	case domain.FieldTypeNumber, domain.FieldTypeDecimal, domain.FieldTypeTemperature, domain.FieldTypeWeight:
		number, unit, ok := numericValueAndUnit(value)
		if !ok {
			return "must be a number"
		}
		if msg := validateNumberRules(number, rules); msg != "" {
			return msg
		}
		if msg := validatePrecision(number, rules); msg != "" {
			return msg
		}
		if msg := validateUnit(field.Unit, unit, rules); msg != "" {
			return msg
		}
		if field.FieldType == domain.FieldTypeTemperature {
			if msg := validateNamedRange(number, rules, "temperature_range"); msg != "" {
				return msg
			}
		}
	case domain.FieldTypeBoolean:
		if _, ok := value.(bool); !ok {
			return "must be a boolean"
		}
	case domain.FieldTypeDimension:
		return validateDimension(value, rules)
	default:
		return "unsupported field_type"
	}
	return ""
}

func parseRules(raw []byte) map[string]any {
	var rules map[string]any
	if len(raw) == 0 || json.Unmarshal(raw, &rules) != nil {
		return map[string]any{}
	}
	if rules == nil {
		return map[string]any{}
	}
	return rules
}

func isConditionallyRequired(data map[string]any, rules map[string]any) bool {
	raw, ok := rules["conditional_required"]
	if !ok {
		raw = rules["required_if"]
	}
	rule, ok := raw.(map[string]any)
	if !ok {
		return false
	}
	field, _ := rule["field"].(string)
	if field == "" {
		return false
	}
	expected, expectedExists := rule["equals"]
	if !expectedExists {
		expected = rule["value"]
	}
	actual, exists := data[field]
	return exists && valuesEqual(actual, expected)
}

func valuesEqual(a, b any) bool {
	return fmt.Sprint(a) == fmt.Sprint(b)
}

func isEmptyValue(value any, exists bool) bool {
	if !exists || value == nil {
		return true
	}
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v) == ""
	case []any:
		return len(v) == 0
	}
	return false
}

func validateStringRules(value string, rules map[string]any) string {
	if min, ok := floatRule(rules, "min"); ok && float64(len(value)) < min {
		return fmt.Sprintf("must be at least %.0f characters", min)
	}
	if max, ok := floatRule(rules, "max"); ok && float64(len(value)) > max {
		return fmt.Sprintf("must be at most %.0f characters", max)
	}
	if pattern, ok := stringRule(rules, "regex"); ok && pattern != "" {
		re, err := regexp.Compile(pattern)
		if err != nil || !re.MatchString(value) {
			return "format is invalid"
		}
	}
	return ""
}

func validateNumberRules(value float64, rules map[string]any) string {
	if min, ok := floatRule(rules, "min"); ok && value < min {
		return fmt.Sprintf("must be at least %s", trimFloat(min))
	}
	if max, ok := floatRule(rules, "max"); ok && value > max {
		return fmt.Sprintf("must be at most %s", trimFloat(max))
	}
	return ""
}

func validatePrecision(value float64, rules map[string]any) string {
	precision, ok := intRule(rules, "decimal_precision")
	if !ok {
		precision, ok = intRule(rules, "precision")
	}
	if !ok || precision < 0 {
		return ""
	}
	text := strconv.FormatFloat(value, 'f', -1, 64)
	parts := strings.SplitN(text, ".", 2)
	if len(parts) == 2 && len(parts[1]) > precision {
		return fmt.Sprintf("must have at most %d decimal places", precision)
	}
	return ""
}

func validateEnum(value string, rules map[string]any, rawOptions []byte) string {
	allowed := stringSliceRule(rules, "enum")
	if len(allowed) == 0 {
		allowed = optionValues(rawOptions)
	}
	if len(allowed) == 0 {
		return ""
	}
	for _, item := range allowed {
		if value == item {
			return ""
		}
	}
	return "must be one of the configured options"
}

func validateUnit(fieldUnit, submittedUnit string, rules map[string]any) string {
	expected := strings.TrimSpace(fieldUnit)
	if ruleUnit, ok := stringRule(rules, "unit"); ok && ruleUnit != "" {
		expected = strings.TrimSpace(ruleUnit)
	}
	if expected == "" {
		return ""
	}
	if strings.TrimSpace(submittedUnit) == "" {
		return ""
	}
	if !strings.EqualFold(expected, strings.TrimSpace(submittedUnit)) {
		return "unit is invalid"
	}
	return ""
}

func validateNamedRange(value float64, rules map[string]any, key string) string {
	raw, ok := rules[key].(map[string]any)
	if !ok {
		return ""
	}
	if min, ok := floatRule(raw, "min"); ok && value < min {
		return fmt.Sprintf("must be at least %s", trimFloat(min))
	}
	if max, ok := floatRule(raw, "max"); ok && value > max {
		return fmt.Sprintf("must be at most %s", trimFloat(max))
	}
	return ""
}

func validateDimension(value any, rules map[string]any) string {
	obj, ok := value.(map[string]any)
	if !ok {
		return "must be an object"
	}
	for _, key := range []string{"length", "width", "height", "thickness"} {
		raw, exists := obj[key]
		if !exists {
			continue
		}
		number, _, ok := numericValueAndUnit(raw)
		if !ok {
			return key + " must be a number"
		}
		if msg := validateNumberRules(number, rules); msg != "" {
			return key + " " + msg
		}
		if rawRange, ok := rules["dimension_range"].(map[string]any); ok {
			if fieldRange, ok := rawRange[key].(map[string]any); ok {
				if msg := validateNamedRange(number, map[string]any{"range": fieldRange}, "range"); msg != "" {
					return key + " " + msg
				}
			}
		}
	}
	return ""
}

func numericValueAndUnit(value any) (float64, string, bool) {
	switch v := value.(type) {
	case float64:
		return v, "", true
	case int:
		return float64(v), "", true
	case json.Number:
		n, err := v.Float64()
		return n, "", err == nil
	case map[string]any:
		rawValue, ok := v["value"]
		if !ok {
			rawValue = v["amount"]
		}
		number, _, ok := numericValueAndUnit(rawValue)
		unit, _ := v["unit"].(string)
		return number, unit, ok
	default:
		return 0, "", false
	}
}

func ruleBool(rules map[string]any, key string) bool {
	value, _ := rules[key].(bool)
	return value
}

func stringRule(rules map[string]any, key string) (string, bool) {
	value, ok := rules[key].(string)
	return value, ok
}

func floatRule(rules map[string]any, key string) (float64, bool) {
	value, ok := rules[key]
	if !ok {
		return 0, false
	}
	switch v := value.(type) {
	case float64:
		return v, true
	case int:
		return float64(v), true
	case string:
		n, err := strconv.ParseFloat(v, 64)
		return n, err == nil
	default:
		return 0, false
	}
}

func intRule(rules map[string]any, key string) (int, bool) {
	value, ok := floatRule(rules, key)
	return int(value), ok
}

func stringSliceRule(rules map[string]any, key string) []string {
	raw, ok := rules[key].([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func optionValues(raw []byte) []string {
	var items []any
	if len(raw) == 0 || json.Unmarshal(raw, &items) != nil {
		return nil
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		switch v := item.(type) {
		case string:
			out = append(out, v)
		case map[string]any:
			if value, ok := v["value"].(string); ok {
				out = append(out, value)
			}
		}
	}
	return out
}

func isDate(value string) bool {
	_, err := time.Parse("2006-01-02", value)
	return err == nil
}

func isDateTime(value string) bool {
	if _, err := time.Parse(time.RFC3339, value); err == nil {
		return true
	}
	_, err := time.Parse("2006-01-02 15:04:05", value)
	return err == nil
}

func trimFloat(value float64) string {
	if math.Mod(value, 1) == 0 {
		return strconv.FormatInt(int64(value), 10)
	}
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func authorizeFormView(ctx context.Context, form *domain.Form) error {
	tenantID := uuid.UUID(shared.TenantIDFrom(ctx))
	if tenantID == uuid.Nil || form.TenantID == nil {
		return nil
	}
	if *form.TenantID != tenantID {
		return apperr.ErrTenantViolation()
	}
	return nil
}

func authorizeTenantOwnedForm(ctx context.Context, form *domain.Form) error {
	tenantID := uuid.UUID(shared.TenantIDFrom(ctx))
	if tenantID == uuid.Nil {
		return nil
	}
	if form.TenantID == nil || *form.TenantID != tenantID {
		return apperr.ErrTenantViolation()
	}
	return nil
}
