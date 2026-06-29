package usecase

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/erp/domain"
	"github.com/rifqyar/wms-backend/internal/erp/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"go.uber.org/zap"
)

type Service interface {
	ListERPTypes(ctx context.Context) ([]domain.ERPType, error)
	GetFeatureFlag(ctx context.Context, tenantID uuid.UUID) (*domain.ERPFeatureFlag, error)
	SaveFeatureFlag(ctx context.Context, input SaveFeatureFlagInput) (*domain.ERPFeatureFlag, error)
	ListConnections(ctx context.Context, tenantID uuid.UUID) ([]domain.ERPConnection, error)
	SaveConnection(ctx context.Context, input SaveConnectionInput) (*domain.ERPConnection, error)
	UpdateConnection(ctx context.Context, tenantID, id uuid.UUID, input SaveConnectionInput) (*domain.ERPConnection, error)
	TestConnection(ctx context.Context, tenantID, id uuid.UUID) (ConnectionTestResult, error)
	ListMappings(ctx context.Context, tenantID uuid.UUID) ([]domain.ERPObjectMapping, error)
	SaveMapping(ctx context.Context, input SaveMappingInput) (*domain.ERPObjectMapping, error)
	ListSchedulers(ctx context.Context, tenantID uuid.UUID) ([]domain.ERPScheduler, error)
	SaveScheduler(ctx context.Context, input SaveSchedulerInput) (*domain.ERPScheduler, error)
	ListSyncLogs(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ERPSyncLog, error)
	ListErrorLogs(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ERPErrorLog, error)
	ListPayloadLogs(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ERPPayloadLog, error)
	ListRetryQueue(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ERPJobQueue, error)
	RetryJob(ctx context.Context, tenantID, jobID uuid.UUID) error
	Health(ctx context.Context, tenantID uuid.UUID) (*domain.ERPHealth, error)
}

type SaveFeatureFlagInput struct {
	TenantID  uuid.UUID
	Enabled   bool
	ERPType   string
	ChangedBy *uuid.UUID
}

type SaveConnectionInput struct {
	TenantID           uuid.UUID
	ERPType            string
	ConnectionName     string
	BaseURL            string
	CompanyDatabase    string
	Username           string
	PasswordSecret     string
	AuthenticationMode string
	SSL                bool
	TimeoutSeconds     int
	RetryPolicy        []byte
	SyncMode           string
	Enabled            bool
	UserID             *uuid.UUID
}

type SaveMappingInput struct {
	TenantID       uuid.UUID
	ConnectionID   *uuid.UUID
	ERPType        string
	ObjectType     string
	LocalObject    string
	ERPObject      string
	FieldMapping   []byte
	TransformRules []byte
	Enabled        bool
	UserID         *uuid.UUID
}

type SaveSchedulerInput struct {
	TenantID       uuid.UUID
	ConnectionID   *uuid.UUID
	JobCode        string
	ObjectType     string
	SyncMode       string
	CronExpression string
	Enabled        bool
	NextRunAt      *time.Time
	UserID         *uuid.UUID
}

type service struct {
	repo     repository.Repository
	adapters map[string]ERPAdapter
	log      *zap.Logger
}

func NewService(repo repository.Repository, log *zap.Logger) Service {
	if log == nil {
		log = zap.NewNop()
	}
	return &service{
		repo: repo,
		adapters: map[string]ERPAdapter{
			domain.ERPTypeSAPBusinessOne: NewSAPB1Adapter(),
		},
		log: log,
	}
}

func (s *service) ListERPTypes(ctx context.Context) ([]domain.ERPType, error) {
	return s.repo.ListERPTypes(ctx)
}

func (s *service) GetFeatureFlag(ctx context.Context, tenantID uuid.UUID) (*domain.ERPFeatureFlag, error) {
	if tenantID == uuid.Nil {
		return nil, apperr.ErrBadRequest("tenant_id is required")
	}
	return s.repo.GetFeatureFlag(ctx, tenantID)
}

func (s *service) SaveFeatureFlag(ctx context.Context, input SaveFeatureFlagInput) (*domain.ERPFeatureFlag, error) {
	if input.TenantID == uuid.Nil {
		return nil, apperr.ErrBadRequest("tenant_id is required")
	}
	erpType := normalizeERPType(input.ERPType)
	if input.Enabled && erpType == "" {
		return nil, apperr.ErrBadRequest("erp_type is required when ERP integration is enabled")
	}
	if erpType != "" && !isSupportedERPType(erpType) {
		return nil, apperr.ErrBadRequest("unsupported erp_type")
	}
	now := time.Now().UTC()
	flag := &domain.ERPFeatureFlag{
		ID:        uuid.New(),
		TenantID:  input.TenantID,
		Enabled:   input.Enabled,
		ERPType:   erpType,
		UpdatedAt: now,
		CreatedAt: now,
	}
	if input.Enabled {
		flag.EnabledBy = input.ChangedBy
		flag.EnabledAt = &now
	} else {
		flag.DisabledBy = input.ChangedBy
		flag.DisabledAt = &now
	}
	if err := s.repo.UpsertFeatureFlag(ctx, flag); err != nil {
		return nil, err
	}
	return s.repo.GetFeatureFlag(ctx, input.TenantID)
}

func (s *service) ListConnections(ctx context.Context, tenantID uuid.UUID) ([]domain.ERPConnection, error) {
	if err := s.ensureEnabled(ctx, tenantID); err != nil {
		return nil, err
	}
	return s.repo.ListConnections(ctx, tenantID)
}

func (s *service) SaveConnection(ctx context.Context, input SaveConnectionInput) (*domain.ERPConnection, error) {
	if err := s.validateConnection(ctx, input); err != nil {
		return nil, err
	}
	conn := &domain.ERPConnection{
		ID:                 uuid.New(),
		TenantID:           input.TenantID,
		ERPType:            normalizeERPType(input.ERPType),
		ConnectionName:     strings.TrimSpace(input.ConnectionName),
		BaseURL:            strings.TrimRight(strings.TrimSpace(input.BaseURL), "/"),
		CompanyDatabase:    strings.TrimSpace(input.CompanyDatabase),
		Username:           strings.TrimSpace(input.Username),
		PasswordSecret:     input.PasswordSecret,
		AuthenticationMode: normalizeAuthMode(input.AuthenticationMode),
		SSL:                input.SSL,
		TimeoutSeconds:     defaultTimeout(input.TimeoutSeconds),
		RetryPolicy:        defaultJSON(input.RetryPolicy),
		SyncMode:           normalizeSyncMode(input.SyncMode),
		Enabled:            input.Enabled,
		ConnectionStatus:   domain.ConnectionDisconnected,
		CreatedBy:          input.UserID,
		UpdatedBy:          input.UserID,
	}
	if err := s.repo.SaveConnection(ctx, conn); err != nil {
		return nil, err
	}
	return s.repo.GetConnection(ctx, input.TenantID, conn.ID)
}

func (s *service) UpdateConnection(ctx context.Context, tenantID, id uuid.UUID, input SaveConnectionInput) (*domain.ERPConnection, error) {
	if id == uuid.Nil {
		return nil, apperr.ErrBadRequest("connection id is required")
	}
	input.TenantID = tenantID
	conn, err := s.repo.GetConnection(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if input.PasswordSecret == "" {
		input.PasswordSecret = conn.PasswordSecret
	}
	if err := s.validateConnection(ctx, input); err != nil {
		return nil, err
	}
	conn.ERPType = normalizeERPType(input.ERPType)
	conn.ConnectionName = strings.TrimSpace(input.ConnectionName)
	conn.BaseURL = strings.TrimRight(strings.TrimSpace(input.BaseURL), "/")
	conn.CompanyDatabase = strings.TrimSpace(input.CompanyDatabase)
	conn.Username = strings.TrimSpace(input.Username)
	if input.PasswordSecret != "" {
		conn.PasswordSecret = input.PasswordSecret
	}
	conn.AuthenticationMode = normalizeAuthMode(input.AuthenticationMode)
	conn.SSL = input.SSL
	conn.TimeoutSeconds = defaultTimeout(input.TimeoutSeconds)
	conn.RetryPolicy = defaultJSON(input.RetryPolicy)
	conn.SyncMode = normalizeSyncMode(input.SyncMode)
	conn.Enabled = input.Enabled
	conn.UpdatedBy = input.UserID
	if err := s.repo.UpdateConnection(ctx, conn); err != nil {
		return nil, err
	}
	return s.repo.GetConnection(ctx, tenantID, id)
}

func (s *service) TestConnection(ctx context.Context, tenantID, id uuid.UUID) (ConnectionTestResult, error) {
	if err := s.ensureEnabled(ctx, tenantID); err != nil {
		return ConnectionTestResult{Status: domain.ConnectionFeatureFlagDisabled, Message: err.Error()}, err
	}
	conn, err := s.repo.GetConnection(ctx, tenantID, id)
	if err != nil {
		return ConnectionTestResult{}, err
	}
	adapter := s.adapters[conn.ERPType]
	if adapter == nil {
		result := ConnectionTestResult{Status: domain.ConnectionUnsupportedERP, Message: "unsupported ERP adapter", ERPType: conn.ERPType}
		_ = s.repo.UpdateConnectionStatus(ctx, tenantID, id, result.Status, result.Message, false)
		return result, nil
	}
	result := adapter.TestConnection(ctx, conn)
	_ = s.repo.UpdateConnectionStatus(ctx, tenantID, id, result.Status, result.Message, result.Status == domain.ConnectionConnected)
	return result, nil
}

func (s *service) ListMappings(ctx context.Context, tenantID uuid.UUID) ([]domain.ERPObjectMapping, error) {
	if err := s.ensureEnabled(ctx, tenantID); err != nil {
		return nil, err
	}
	return s.repo.ListMappings(ctx, tenantID)
}

func (s *service) SaveMapping(ctx context.Context, input SaveMappingInput) (*domain.ERPObjectMapping, error) {
	if err := s.ensureEnabled(ctx, input.TenantID); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.ObjectType) == "" || strings.TrimSpace(input.LocalObject) == "" || strings.TrimSpace(input.ERPObject) == "" {
		return nil, apperr.ErrBadRequest("object_type, local_object, and erp_object are required")
	}
	mapping := &domain.ERPObjectMapping{
		ID:             uuid.New(),
		TenantID:       input.TenantID,
		ConnectionID:   input.ConnectionID,
		ERPType:        normalizeERPType(input.ERPType),
		ObjectType:     strings.TrimSpace(input.ObjectType),
		LocalObject:    strings.TrimSpace(input.LocalObject),
		ERPObject:      strings.TrimSpace(input.ERPObject),
		FieldMapping:   defaultJSON(input.FieldMapping),
		TransformRules: defaultJSON(input.TransformRules),
		Enabled:        input.Enabled,
		CreatedBy:      input.UserID,
		UpdatedBy:      input.UserID,
	}
	if mapping.ERPType == "" {
		flag, _ := s.repo.GetFeatureFlag(ctx, input.TenantID)
		mapping.ERPType = flag.ERPType
	}
	if !isSupportedERPType(mapping.ERPType) {
		return nil, apperr.ErrBadRequest("unsupported erp_type")
	}
	if err := s.repo.UpsertMapping(ctx, mapping); err != nil {
		return nil, err
	}
	rows, err := s.repo.ListMappings(ctx, input.TenantID)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		if rows[i].ObjectType == mapping.ObjectType && rows[i].LocalObject == mapping.LocalObject && rows[i].ERPType == mapping.ERPType {
			return &rows[i], nil
		}
	}
	return mapping, nil
}

func (s *service) ListSchedulers(ctx context.Context, tenantID uuid.UUID) ([]domain.ERPScheduler, error) {
	if err := s.ensureEnabled(ctx, tenantID); err != nil {
		return nil, err
	}
	return s.repo.ListSchedulers(ctx, tenantID)
}

func (s *service) SaveScheduler(ctx context.Context, input SaveSchedulerInput) (*domain.ERPScheduler, error) {
	if err := s.ensureEnabled(ctx, input.TenantID); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.JobCode) == "" || strings.TrimSpace(input.ObjectType) == "" {
		return nil, apperr.ErrBadRequest("job_code and object_type are required")
	}
	scheduler := &domain.ERPScheduler{
		ID:             uuid.New(),
		TenantID:       input.TenantID,
		ConnectionID:   input.ConnectionID,
		JobCode:        strings.TrimSpace(input.JobCode),
		ObjectType:     strings.TrimSpace(input.ObjectType),
		SyncMode:       normalizeSyncMode(input.SyncMode),
		CronExpression: strings.TrimSpace(input.CronExpression),
		Enabled:        input.Enabled,
		NextRunAt:      input.NextRunAt,
		Status:         "IDLE",
		CreatedBy:      input.UserID,
		UpdatedBy:      input.UserID,
	}
	if err := s.repo.UpsertScheduler(ctx, scheduler); err != nil {
		return nil, err
	}
	rows, err := s.repo.ListSchedulers(ctx, input.TenantID)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		if rows[i].JobCode == scheduler.JobCode {
			return &rows[i], nil
		}
	}
	return scheduler, nil
}

func (s *service) ListSyncLogs(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ERPSyncLog, error) {
	return s.repo.ListSyncLogs(ctx, tenantID, limit)
}
func (s *service) ListErrorLogs(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ERPErrorLog, error) {
	return s.repo.ListErrorLogs(ctx, tenantID, limit)
}
func (s *service) ListPayloadLogs(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ERPPayloadLog, error) {
	return s.repo.ListPayloadLogs(ctx, tenantID, limit)
}
func (s *service) ListRetryQueue(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ERPJobQueue, error) {
	if err := s.ensureEnabled(ctx, tenantID); err != nil {
		return nil, err
	}
	return s.repo.ListRetryQueue(ctx, tenantID, limit)
}
func (s *service) RetryJob(ctx context.Context, tenantID, jobID uuid.UUID) error {
	if err := s.ensureEnabled(ctx, tenantID); err != nil {
		return err
	}
	return s.repo.RetryJob(ctx, tenantID, jobID)
}
func (s *service) Health(ctx context.Context, tenantID uuid.UUID) (*domain.ERPHealth, error) {
	return s.repo.Health(ctx, tenantID)
}

func (s *service) validateConnection(ctx context.Context, input SaveConnectionInput) error {
	if err := s.ensureEnabled(ctx, input.TenantID); err != nil {
		return err
	}
	erpType := normalizeERPType(input.ERPType)
	if !isSupportedERPType(erpType) {
		return apperr.ErrBadRequest("unsupported erp_type")
	}
	authMode := normalizeAuthMode(input.AuthenticationMode)
	if erpType == domain.ERPTypeSAPBusinessOne && authMode != domain.AuthModeServiceLayer {
		return apperr.ErrBadRequest("SAP Business One currently supports SERVICE_LAYER authentication")
	}
	if strings.TrimSpace(input.ConnectionName) == "" || strings.TrimSpace(input.BaseURL) == "" {
		return apperr.ErrBadRequest("connection_name and base_url are required")
	}
	if erpType == domain.ERPTypeSAPBusinessOne {
		if strings.TrimSpace(input.CompanyDatabase) == "" || strings.TrimSpace(input.Username) == "" {
			return apperr.ErrBadRequest("company_database and username are required for SAP Business One")
		}
		if input.PasswordSecret == "" {
			return apperr.ErrBadRequest("password_secret is required for SAP Business One")
		}
	}
	if !json.Valid(defaultJSON(input.RetryPolicy)) {
		return apperr.ErrBadRequest("retry_policy must be valid JSON")
	}
	return nil
}

func (s *service) ensureEnabled(ctx context.Context, tenantID uuid.UUID) error {
	if tenantID == uuid.Nil {
		return apperr.ErrBadRequest("tenant_id is required")
	}
	flag, err := s.repo.GetFeatureFlag(ctx, tenantID)
	if err != nil {
		return err
	}
	if !flag.Enabled {
		return apperr.ErrForbidden("ERP integration is disabled for this tenant")
	}
	return nil
}

func normalizeERPType(value string) string {
	value = strings.TrimSpace(strings.ToUpper(value))
	switch value {
	case "", "SAP_B1", "SAP BUSINESS ONE", "SAP_BUSINESS_ONE":
		if value == "" {
			return ""
		}
		return domain.ERPTypeSAPBusinessOne
	case "SAP_S4", "SAP S/4", "SAP S/4HANA", "SAPS4":
		return domain.ERPTypeSAPS4
	case "ORACLE", "ORACLE_ERP", "ORACLE ERP":
		return domain.ERPTypeOracle
	case "DYNAMICS", "MICROSOFT_DYNAMICS", "MICROSOFT DYNAMICS":
		return domain.ERPTypeDynamics
	case "ODOO":
		return domain.ERPTypeOdoo
	case "ACCURATE":
		return domain.ERPTypeAccurate
	case "CUSTOM", "CUSTOM_ERP", "CUSTOM ERP":
		return domain.ERPTypeCustom
	default:
		return value
	}
}

func isKnownERPType(value string) bool {
	switch normalizeERPType(value) {
	case domain.ERPTypeSAPBusinessOne,
		domain.ERPTypeSAPS4,
		domain.ERPTypeOracle,
		domain.ERPTypeDynamics,
		domain.ERPTypeOdoo,
		domain.ERPTypeAccurate,
		domain.ERPTypeCustom:
		return true
	default:
		return false
	}
}

func isSupportedERPType(value string) bool {
	return normalizeERPType(value) == domain.ERPTypeSAPBusinessOne
}

func normalizeAuthMode(value string) string {
	value = strings.TrimSpace(strings.ToUpper(value))
	if value == "" {
		return domain.AuthModeServiceLayer
	}
	return value
}

func normalizeSyncMode(value string) string {
	value = strings.TrimSpace(strings.ToUpper(value))
	switch value {
	case domain.SyncModeScheduled, domain.SyncModeNearRealtime, domain.SyncModeRealtime:
		return value
	default:
		return domain.SyncModeManual
	}
}

func defaultTimeout(value int) int {
	if value <= 0 {
		return 30
	}
	if value > 300 {
		return 300
	}
	return value
}

func defaultJSON(raw []byte) []byte {
	if len(raw) == 0 || !json.Valid(raw) {
		return []byte("{}")
	}
	return raw
}
