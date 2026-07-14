package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/erp/adapter"
	"github.com/rifqyar/wms-backend/internal/erp/domain"
	"github.com/rifqyar/wms-backend/internal/erp/repository"
	"github.com/rifqyar/wms-backend/internal/infrastructure/security"
	obsmetrics "github.com/rifqyar/wms-backend/internal/observability"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type Service struct {
	repo repository.Repository
	log  *zap.Logger
}

func NewService(repo repository.Repository, log *zap.Logger) *Service {
	return &Service{repo: repo, log: log}
}

type SaveConnectionInput struct {
	TenantID           uuid.UUID
	ERPType            domain.ERPType
	ConnectionName     string
	BaseURL            string
	CompanyDatabase    string
	Username           string
	PasswordSecret     string
	AuthenticationMode domain.AuthMode
	SSLEnabled         bool
	TimeoutSeconds     int
	RetryPolicy        map[string]any
	MockMode           bool
	EndpointMapping    map[string]string
	FieldMapping       map[string]any
	PayloadTemplate    map[string]any
	ObjectMapping      map[string]string
	Enabled            bool
	UserID             *uuid.UUID
}

type OperationResult struct {
	AdapterType domain.ERPType `json:"adapter_type"`
	Operation   string         `json:"operation"`
	Status      string         `json:"status"`
	Imported    int            `json:"imported,omitempty"`
	Duplicates  int            `json:"duplicates,omitempty"`
	Pushed      bool           `json:"pushed,omitempty"`
	Message     string         `json:"message"`
	Documents   any            `json:"documents,omitempty"`
}

type ReconciliationRunInput struct {
	TenantID    uuid.UUID
	ERPType     domain.ERPType
	WarehouseID *uuid.UUID
	DocumentID  *uuid.UUID
	Scope       string
	UserID      *uuid.UUID
}

type ReconciliationSummary struct {
	Run           *domain.ReconciliationRun   `json:"run"`
	Items         []domain.ReconciliationItem `json:"items"`
	StatusCounts  map[string]int              `json:"status_counts"`
	TypeCounts    map[string]int              `json:"type_counts"`
	MismatchCount int                         `json:"mismatch_count"`
}

type ConflictDetectionInput struct {
	TenantID    uuid.UUID
	ERPType     domain.ERPType
	WarehouseID *uuid.UUID
	DocumentID  *uuid.UUID
	UserID      *uuid.UUID
}

type ConflictSummary struct {
	Conflicts    []domain.ERPConflict `json:"conflicts"`
	StatusCounts map[string]int       `json:"status_counts"`
	TypeCounts   map[string]int       `json:"type_counts"`
	OpenCount    int                  `json:"open_count"`
}

type SyncRunOptions struct {
	FullResync  bool
	Scheduled   bool
	WarehouseID *uuid.UUID
}

type traceContext struct {
	WarehouseID    *uuid.UUID
	ObjectType     string
	ExternalDocNo  string
	LocalDocNo     string
	CorrelationID  string
	IdempotencyKey string
}

func (s *Service) ListERPTypes(ctx context.Context) ([]domain.ERPTypeDefinition, error) {
	return s.repo.ListERPTypes(ctx)
}

func (s *Service) GetFeatureFlag(ctx context.Context, tenantID uuid.UUID) (*domain.FeatureFlag, error) {
	flag, err := s.repo.GetFeatureFlag(ctx, tenantID)
	if err != nil {
		var app *apperr.AppError
		if errors.As(err, &app) && app.Code == apperr.CodeNotFound {
			return &domain.FeatureFlag{TenantID: tenantID, Enabled: false, SyncMode: domain.SyncModeManual}, nil
		}
		return nil, err
	}
	return flag, nil
}

func (s *Service) SaveFeatureFlag(ctx context.Context, tenantID uuid.UUID, enabled bool, erpType domain.ERPType, userID *uuid.UUID) (*domain.FeatureFlag, error) {
	now := time.Now().UTC()
	flag := &domain.FeatureFlag{TenantID: tenantID, Enabled: enabled, ERPType: &erpType, SyncMode: domain.SyncModeManual, EnabledBy: userID, UpdatedAt: now}
	if enabled {
		flag.EnabledAt = &now
	} else {
		flag.DisabledAt = &now
	}
	if err := s.repo.UpsertFeatureFlag(ctx, flag); err != nil {
		return nil, err
	}
	return s.GetFeatureFlag(ctx, tenantID)
}

func (s *Service) SaveConnection(ctx context.Context, in SaveConnectionInput) (*domain.Connection, error) {
	if in.ConnectionName == "" {
		in.ConnectionName = "Default"
	}
	if in.TimeoutSeconds == 0 {
		in.TimeoutSeconds = 30
	}
	if err := validateConnectionSecurity(in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.PasswordSecret) == "" {
		if existing, err := s.repo.GetConnection(ctx, in.TenantID, in.ERPType); err == nil {
			in.PasswordSecret = existing.PasswordSecret
		}
	}
	encryptedSecret := ""
	if strings.TrimSpace(in.PasswordSecret) != "" {
		var err error
		encryptedSecret, err = security.EncryptSecret(in.PasswordSecret)
		if err != nil {
			return nil, apperr.ErrValidation("ERP credential encryption failed: " + err.Error())
		}
	}
	retry := mustJSON(in.RetryPolicy, map[string]any{"max_attempts": 3, "backoff_seconds": 30})
	conn := &domain.Connection{
		ID:                 uuid.New(),
		TenantID:           in.TenantID,
		ERPType:            in.ERPType,
		ConnectionName:     in.ConnectionName,
		BaseURL:            in.BaseURL,
		CompanyDatabase:    in.CompanyDatabase,
		Username:           in.Username,
		PasswordSecret:     encryptedSecret,
		AuthenticationMode: in.AuthenticationMode,
		SSLEnabled:         in.SSLEnabled,
		TimeoutSeconds:     in.TimeoutSeconds,
		RetryPolicy:        retry,
		MockMode:           in.MockMode || in.ERPType == domain.ERPTypeMock,
		EndpointMapping:    mustJSON(in.EndpointMapping, map[string]string{}),
		FieldMapping:       mustJSON(in.FieldMapping, map[string]any{}),
		PayloadTemplate:    mustJSON(in.PayloadTemplate, map[string]any{}),
		ObjectMapping:      mustJSON(in.ObjectMapping, map[string]string{}),
		Enabled:            in.Enabled,
		ConnectionStatus:   domain.ConnectionStatusDisconnected,
		CreatedBy:          in.UserID,
		UpdatedBy:          in.UserID,
	}
	if conn.AuthenticationMode == "" {
		conn.AuthenticationMode = domain.AuthModeNone
	}
	if err := s.repo.UpsertConnection(ctx, conn); err != nil {
		return nil, err
	}
	return s.repo.GetConnection(ctx, in.TenantID, in.ERPType)
}

func (s *Service) ListConnections(ctx context.Context, tenantID uuid.UUID) ([]domain.Connection, error) {
	return s.repo.ListConnections(ctx, tenantID)
}

func (s *Service) SaveMapping(ctx context.Context, mapping *domain.ObjectMapping) (*domain.ObjectMapping, error) {
	if mapping.ID == uuid.Nil {
		mapping.ID = uuid.New()
	}
	if err := s.repo.UpsertMapping(ctx, mapping); err != nil {
		return nil, err
	}
	rows, err := s.repo.ListMappings(ctx, mapping.TenantID, mapping.ERPType)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row.ObjectType == mapping.ObjectType {
			return &row, nil
		}
	}
	return mapping, nil
}

func (s *Service) ListMappings(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) ([]domain.ObjectMapping, error) {
	return s.repo.ListMappings(ctx, tenantID, erpType)
}

func (s *Service) SaveScheduler(ctx context.Context, scheduler *domain.Scheduler) (*domain.Scheduler, error) {
	if scheduler.ID == uuid.Nil {
		scheduler.ID = uuid.New()
	}
	if err := s.repo.UpsertScheduler(ctx, scheduler); err != nil {
		return nil, err
	}
	rows, err := s.repo.ListSchedulers(ctx, scheduler.TenantID, scheduler.ERPType)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row.JobName == scheduler.JobName {
			return &row, nil
		}
	}
	return scheduler, nil
}

func (s *Service) ListSyncSettings(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) ([]domain.SyncSetting, error) {
	return s.repo.ListSyncSettings(ctx, tenantID, erpType)
}

func (s *Service) SaveSyncSetting(ctx context.Context, setting *domain.SyncSetting) (*domain.SyncSetting, error) {
	if setting.TenantID == uuid.Nil {
		return nil, apperr.ErrTenantViolation()
	}
	if setting.AdapterType == "" {
		setting.AdapterType = domain.ERPTypeMock
	}
	if strings.TrimSpace(setting.ObjectType) == "" {
		return nil, apperr.ErrValidation("sync object type is required")
	}
	normalizeSyncSetting(setting)
	if err := s.repo.UpsertSyncSetting(ctx, setting); err != nil {
		return nil, err
	}
	return s.repo.GetSyncSetting(ctx, setting.TenantID, setting.AdapterType, setting.ObjectType, setting.WarehouseID)
}

func (s *Service) ListSyncCheckpoints(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) ([]domain.SyncCheckpoint, error) {
	return s.repo.ListSyncCheckpoints(ctx, tenantID, erpType)
}

func (s *Service) ListSchedulers(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) ([]domain.Scheduler, error) {
	return s.repo.ListSchedulers(ctx, tenantID, erpType)
}

func (s *Service) TestConnection(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) (*adapter.ConnectionResult, error) {
	conn, ad, err := s.adapter(ctx, tenantID, erpType)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	result, err := ad.TestConnection(ctx)
	status := domain.ConnectionStatusConnected
	errMsg := ""
	if err != nil {
		status = domain.ConnectionStatusDisconnected
		errMsg = err.Error()
		s.recordFailure(ctx, tenantID, erpType, "ERP_CONNECTION_FAILED", errMsg, nil)
	}
	resultBytes := mustJSON(result, map[string]any{})
	_ = s.repo.UpdateConnectionTestResult(ctx, conn.ID, status, errMsg, resultBytes)
	s.payload(ctx, tenantID, erpType, &conn.ID, "test_connection", "outbound", map[string]any{"base_url": conn.BaseURL, "username": conn.Username, "password_secret": conn.PasswordSecret}, result, statusCode(err), time.Since(start))
	return result, err
}

func (s *Service) PullPurchaseOrders(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) (*OperationResult, error) {
	return s.pullPurchaseOrders(ctx, tenantID, erpType, SyncRunOptions{FullResync: true})
}

func (s *Service) PullPurchaseOrdersDelta(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, warehouseID *uuid.UUID) (*OperationResult, error) {
	return s.pullPurchaseOrders(ctx, tenantID, erpType, SyncRunOptions{Scheduled: true, WarehouseID: warehouseID})
}

func (s *Service) pullPurchaseOrders(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, opts SyncRunOptions) (*OperationResult, error) {
	conn, ad, err := s.adapter(ctx, tenantID, erpType)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	pos, pullResult, checkpoint, err := s.pullPurchaseOrdersFromAdapter(ctx, tenantID, erpType, ad, opts)
	if err != nil {
		s.finishSync(ctx, tenantID, erpType, "purchase_order", "inbound", "FAILED", start, 0, 0, err.Error())
		s.recordFailure(ctx, tenantID, erpType, "ERP_PULL_FAILED", err.Error(), nil)
		if checkpoint != nil {
			_ = s.repo.FailSyncCheckpoint(ctx, checkpoint, err.Error())
		}
		return nil, err
	}
	imported, dup := 0, 0
	for _, po := range pos {
		doc, ok, err := s.repo.ImportPurchaseOrder(ctx, tenantID, erpType, po)
		if err != nil {
			payload := mustJSON(map[string]any{"purchase_order": po, "error": err.Error()}, map[string]any{})
			s.recordFailure(ctx, tenantID, erpType, "ERP_PO_IMPORT_FAILED", err.Error(), payload)
			continue
		}
		if doc != nil && doc.Status == "FAILED_MAPPING" {
			s.recordFailure(ctx, tenantID, erpType, "ERP_MAPPING_FAILED", "purchase order mapping failed for "+po.DocNo, doc.Payload)
			continue
		}
		if ok {
			imported++
		} else {
			dup++
		}
	}
	if checkpoint != nil {
		if pullResult != nil {
			checkpoint.PendingHighWaterMark = pullResult.HighWaterMark
			checkpoint.PendingCursor = pullResult.NextCursor
			checkpoint.PendingContinuationToken = pullResult.ContinuationToken
		}
		if checkpoint.PendingHighWaterMark == nil {
			checkpoint.PendingHighWaterMark = purchaseOrderHighWater(pos)
		}
		if err := s.repo.CommitSyncCheckpoint(ctx, checkpoint, imported, dup); err != nil {
			s.recordFailure(ctx, tenantID, erpType, "ERP_CHECKPOINT_ADVANCE_FAILED", err.Error(), nil)
			return nil, err
		}
	}
	s.payload(ctx, tenantID, erpType, &conn.ID, "purchase_orders", "inbound", map[string]any{"operation": "pull_purchase_orders"}, pos, 200, time.Since(start))
	s.finishSync(ctx, tenantID, erpType, "purchase_order", "inbound", "SUCCESS", start, imported, dup, "")
	return &OperationResult{AdapterType: erpType, Operation: "pull_purchase_orders", Status: "SUCCESS", Imported: imported, Duplicates: dup, Message: "purchase orders pulled", Documents: pos}, nil
}

func (s *Service) PullDeliveryOrders(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) (*OperationResult, error) {
	return s.pullDeliveryOrders(ctx, tenantID, erpType, SyncRunOptions{FullResync: true})
}

func (s *Service) PullDeliveryOrdersDelta(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, warehouseID *uuid.UUID) (*OperationResult, error) {
	return s.pullDeliveryOrders(ctx, tenantID, erpType, SyncRunOptions{Scheduled: true, WarehouseID: warehouseID})
}

func (s *Service) pullDeliveryOrders(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, opts SyncRunOptions) (*OperationResult, error) {
	conn, ad, err := s.adapter(ctx, tenantID, erpType)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	dos, pullResult, checkpoint, err := s.pullDeliveryOrdersFromAdapter(ctx, tenantID, erpType, ad, opts)
	if err != nil {
		s.finishSync(ctx, tenantID, erpType, "delivery_order", "inbound", "FAILED", start, 0, 0, err.Error())
		s.recordFailure(ctx, tenantID, erpType, "ERP_PULL_FAILED", err.Error(), nil)
		if checkpoint != nil {
			_ = s.repo.FailSyncCheckpoint(ctx, checkpoint, err.Error())
		}
		return nil, err
	}
	imported, dup := 0, 0
	for _, do := range dos {
		doc, ok, err := s.repo.ImportDeliveryOrder(ctx, tenantID, erpType, do)
		if err != nil {
			payload := mustJSON(map[string]any{"delivery_order": do, "error": err.Error()}, map[string]any{})
			s.recordFailure(ctx, tenantID, erpType, "ERP_DO_IMPORT_FAILED", err.Error(), payload)
			continue
		}
		if doc != nil && doc.Status == "FAILED_MAPPING" {
			s.recordFailure(ctx, tenantID, erpType, "ERP_MAPPING_FAILED", "delivery order mapping failed for "+do.DocNo, doc.Payload)
			continue
		}
		if ok {
			imported++
		} else {
			dup++
		}
	}
	if checkpoint != nil {
		if pullResult != nil {
			checkpoint.PendingHighWaterMark = pullResult.HighWaterMark
			checkpoint.PendingCursor = pullResult.NextCursor
			checkpoint.PendingContinuationToken = pullResult.ContinuationToken
		}
		if checkpoint.PendingHighWaterMark == nil {
			checkpoint.PendingHighWaterMark = deliveryOrderHighWater(dos)
		}
		if err := s.repo.CommitSyncCheckpoint(ctx, checkpoint, imported, dup); err != nil {
			s.recordFailure(ctx, tenantID, erpType, "ERP_CHECKPOINT_ADVANCE_FAILED", err.Error(), nil)
			return nil, err
		}
	}
	s.payload(ctx, tenantID, erpType, &conn.ID, "delivery_orders", "inbound", map[string]any{"operation": "pull_delivery_orders"}, dos, 200, time.Since(start))
	s.finishSync(ctx, tenantID, erpType, "delivery_order", "inbound", "SUCCESS", start, imported, dup, "")
	return &OperationResult{AdapterType: erpType, Operation: "pull_delivery_orders", Status: "SUCCESS", Imported: imported, Duplicates: dup, Message: "delivery orders pulled", Documents: dos}, nil
}

func (s *Service) PushGoodsReceipt(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, receipt adapter.GoodsReceipt) (*OperationResult, error) {
	conn, ad, err := s.adapter(ctx, tenantID, erpType)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	payload := mustJSON(receipt, map[string]any{})
	idempotencyDocNo := receipt.ReceiptNo
	if idempotencyDocNo == "" {
		idempotencyDocNo = receipt.ExternalDocNo
	}
	doc := &domain.ImportedDocument{TenantID: tenantID, WarehouseID: parseUUIDPtr(receipt.WarehouseID), AdapterType: erpType, ExternalObjectType: "goods_receipt", ExternalDocEntry: receipt.ExternalDocEntry, ExternalDocNo: idempotencyDocNo, ExternalDocNum: receipt.ExternalDocNo, SourceDocumentNo: receipt.ExternalDocNo, TargetDocumentNo: receipt.ReceiptNo, Direction: "outbound", CorrelationID: receipt.CorrelationID, Status: "ERPGRPostingRequested", LocalObjectType: "goods_receipt", AvolexEntityType: "goods_receipt", IdempotencyKey: receipt.IdempotencyKey, Payload: payload}
	ok, err := s.repo.UpsertImportedDocument(ctx, doc)
	if err != nil {
		return nil, err
	}
	if !ok {
		existing, getErr := s.repo.GetImportedDocumentByIdempotencyKey(ctx, tenantID, doc.IdempotencyKey)
		if getErr == nil && isRetryablePostingStatus(existing.Status) {
			_ = s.repo.UpdateImportedDocumentStatusByIdempotencyKey(ctx, tenantID, doc.IdempotencyKey, "ERPGRPostingRetryRequested", payload, existing.LocalObjectID)
		} else {
			s.finishSyncWithTrace(ctx, tenantID, erpType, "goods_receipt", "outbound", "DUPLICATE", start, 0, 1, "", traceFromPayload(receipt))
			s.recordFailure(ctx, tenantID, erpType, "ERP_DUPLICATE_BLOCKED", "goods receipt was already posted or queued", payload)
			return &OperationResult{AdapterType: erpType, Operation: "push_goods_receipt", Status: "DUPLICATE", Duplicates: 1, Pushed: false, Message: "goods receipt was already posted or queued"}, nil
		}
	}
	result, err := ad.PushGoodsReceipt(ctx, receipt)
	if err != nil {
		docStatus, syncStatus, errorType, message := postingFailureClassification(err, "ERPGRPostingFailed", "ERP_GR_POST_FAILED")
		failPayload := mustJSON(map[string]any{"request": receipt, "error": err.Error(), "required_action": unknownResultRequiredAction(err)}, map[string]any{})
		_ = s.repo.UpdateImportedDocumentStatusByIdempotencyKey(ctx, tenantID, doc.IdempotencyKey, docStatus, failPayload, doc.LocalObjectID)
		s.finishSyncWithTrace(ctx, tenantID, erpType, "goods_receipt", "outbound", syncStatus, start, 0, 0, message, traceFromPayload(receipt))
		s.recordFailure(ctx, tenantID, erpType, errorType, message, failPayload)
		return nil, err
	}
	_ = s.repo.UpdateImportedDocumentStatusByIdempotencyKey(ctx, tenantID, doc.IdempotencyKey, "ERPGRPosted", mustJSON(map[string]any{"request": receipt, "response": result}, map[string]any{}), doc.LocalObjectID)
	s.payload(ctx, tenantID, erpType, &conn.ID, "goods_receipts", "outbound", receipt, result, 200, time.Since(start))
	s.finishSyncWithTrace(ctx, tenantID, erpType, "goods_receipt", "outbound", "SUCCESS", start, 1, 0, "", traceFromPayload(receipt))
	return &OperationResult{AdapterType: erpType, Operation: "push_goods_receipt", Status: "SUCCESS", Pushed: result.Accepted, Message: result.Message, Documents: result}, nil
}

func (s *Service) PushGoodsReceiptByReceiving(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, receivingID uuid.UUID, warehouseID *uuid.UUID) (*OperationResult, error) {
	receipt, receivingWarehouseID, err := s.repo.BuildGoodsReceiptFromReceiving(ctx, tenantID, receivingID)
	if err != nil {
		return nil, err
	}
	if warehouseID != nil && *warehouseID != receivingWarehouseID {
		return nil, apperr.ErrForbidden("receiving document is outside the selected warehouse")
	}
	conn, ad, err := s.adapter(ctx, tenantID, erpType)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	payload := mustJSON(receipt, map[string]any{})
	doc := &domain.ImportedDocument{
		TenantID:           tenantID,
		WarehouseID:        &receivingWarehouseID,
		AdapterType:        erpType,
		ExternalObjectType: "goods_receipt",
		ExternalDocEntry:   receipt.ExternalDocEntry,
		ExternalDocNo:      receipt.ReceiptNo,
		ExternalDocNum:     receipt.ExternalDocNo,
		SourceDocumentNo:   receipt.ExternalDocNo,
		TargetDocumentNo:   receipt.ReceiptNo,
		Direction:          "outbound",
		CorrelationID:      firstString(receipt.CorrelationID, receivingID.String()),
		Status:             "ERPGRPostingRequested",
		LocalObjectType:    "receiving",
		LocalObjectID:      &receivingID,
		AvolexEntityType:   "receiving",
		AvolexEntityID:     &receivingID,
		IdempotencyKey:     receipt.IdempotencyKey,
		Payload:            payload,
	}
	inserted, err := s.repo.UpsertImportedDocument(ctx, doc)
	if err != nil {
		return nil, err
	}
	if !inserted {
		existing, getErr := s.repo.GetImportedDocumentByIdempotencyKey(ctx, tenantID, doc.IdempotencyKey)
		if getErr == nil && isRetryablePostingStatus(existing.Status) {
			_ = s.repo.UpdateImportedDocumentStatusByIdempotencyKey(ctx, tenantID, doc.IdempotencyKey, "ERPGRPostingRetryRequested", payload, &receivingID)
		} else {
			s.finishSyncWithTrace(ctx, tenantID, erpType, "goods_receipt", "outbound", "DUPLICATE_DOCUMENT", start, 0, 1, "", traceFromPayload(receipt))
			s.recordFailure(ctx, tenantID, erpType, "ERP_DUPLICATE_BLOCKED", "goods receipt has already been queued or posted for this receiving document", payload)
			return &OperationResult{AdapterType: erpType, Operation: "push_goods_receipt", Status: "DUPLICATE_DOCUMENT", Duplicates: 1, Pushed: false, Message: "goods receipt already queued or posted"}, nil
		}
	}

	result, err := ad.PushGoodsReceipt(ctx, *receipt)
	if err != nil {
		docStatus, syncStatus, errorType, message := postingFailureClassification(err, "ERPGRPostingFailed", "ERP_GR_POST_FAILED")
		failPayload := mustJSON(map[string]any{"request": receipt, "error": err.Error(), "required_action": unknownResultRequiredAction(err)}, map[string]any{})
		_ = s.repo.UpdateImportedDocumentStatus(ctx, tenantID, doc.ID, docStatus, failPayload, &receivingID)
		s.finishSyncWithTrace(ctx, tenantID, erpType, "goods_receipt", "outbound", syncStatus, start, 0, 0, message, traceFromPayload(receipt))
		s.recordFailure(ctx, tenantID, erpType, errorType, message, failPayload)
		return nil, err
	}
	responsePayload := mustJSON(map[string]any{"request": receipt, "response": result}, map[string]any{})
	_ = s.repo.UpdateImportedDocumentStatus(ctx, tenantID, doc.ID, "ERPGRPosted", responsePayload, &receivingID)
	s.payload(ctx, tenantID, erpType, &conn.ID, "goods_receipts", "outbound", receipt, result, 200, time.Since(start))
	s.finishSyncWithTrace(ctx, tenantID, erpType, "goods_receipt", "outbound", "SUCCESS", start, 1, 0, "", traceFromPayload(receipt))
	return &OperationResult{AdapterType: erpType, Operation: "push_goods_receipt", Status: "SUCCESS", Pushed: result.Accepted, Message: result.Message, Documents: result}, nil
}

func (s *Service) PushProofOfDelivery(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, pod adapter.ProofOfDelivery) (*OperationResult, error) {
	conn, ad, err := s.adapter(ctx, tenantID, erpType)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	payload := mustJSON(pod, map[string]any{})
	doc := &domain.ImportedDocument{TenantID: tenantID, WarehouseID: parseUUIDPtr(pod.WarehouseID), AdapterType: erpType, ExternalObjectType: "proof_of_delivery", ExternalDocEntry: pod.ExternalDocEntry, ExternalDocNo: pod.ExternalDocNo, ExternalDocNum: pod.ExternalDocNo, SourceDocumentNo: pod.ExternalDocNo, TargetDocumentNo: firstString(pod.PODNo, pod.ShipmentNo), Direction: "outbound", CorrelationID: pod.CorrelationID, Status: "ERPPODPostingRequested", LocalObjectType: "proof_of_delivery", AvolexEntityType: "proof_of_delivery", IdempotencyKey: pod.IdempotencyKey, Payload: payload}
	ok, err := s.repo.UpsertImportedDocument(ctx, doc)
	if err != nil {
		return nil, err
	}
	if !ok {
		existing, getErr := s.repo.GetImportedDocumentByIdempotencyKey(ctx, tenantID, doc.IdempotencyKey)
		if getErr == nil && isRetryablePostingStatus(existing.Status) {
			_ = s.repo.UpdateImportedDocumentStatusByIdempotencyKey(ctx, tenantID, doc.IdempotencyKey, "ERPPODPostingRetryRequested", payload, existing.LocalObjectID)
		} else {
			s.finishSyncWithTrace(ctx, tenantID, erpType, "proof_of_delivery", "outbound", "DUPLICATE", start, 0, 1, "", traceFromPayload(pod))
			s.recordFailure(ctx, tenantID, erpType, "ERP_DUPLICATE_BLOCKED", "proof of delivery was already posted or queued", payload)
			return &OperationResult{AdapterType: erpType, Operation: "push_proof_of_delivery", Status: "DUPLICATE", Duplicates: 1, Pushed: false, Message: "proof of delivery was already posted or queued"}, nil
		}
	}
	result, err := ad.PushProofOfDelivery(ctx, pod)
	if err != nil {
		docStatus, syncStatus, errorType, message := postingFailureClassification(err, "ERPPODPostingFailed", "ERP_POD_POST_FAILED")
		failPayload := mustJSON(map[string]any{"request": pod, "error": err.Error(), "required_action": unknownResultRequiredAction(err)}, map[string]any{})
		_ = s.repo.UpdateImportedDocumentStatusByIdempotencyKey(ctx, tenantID, doc.IdempotencyKey, docStatus, failPayload, doc.LocalObjectID)
		s.finishSyncWithTrace(ctx, tenantID, erpType, "proof_of_delivery", "outbound", syncStatus, start, 0, 0, message, traceFromPayload(pod))
		s.recordFailure(ctx, tenantID, erpType, errorType, message, failPayload)
		return nil, err
	}
	_ = s.repo.UpdateImportedDocumentStatusByIdempotencyKey(ctx, tenantID, doc.IdempotencyKey, "ERPPODPosted", mustJSON(map[string]any{"request": pod, "response": result}, map[string]any{}), doc.LocalObjectID)
	s.payload(ctx, tenantID, erpType, &conn.ID, "proof_of_delivery", "outbound", pod, result, 200, time.Since(start))
	s.finishSyncWithTrace(ctx, tenantID, erpType, "proof_of_delivery", "outbound", "SUCCESS", start, 1, 0, "", traceFromPayload(pod))
	return &OperationResult{AdapterType: erpType, Operation: "push_proof_of_delivery", Status: "SUCCESS", Pushed: result.Accepted, Message: result.Message, Documents: result}, nil
}

func (s *Service) PushProofOfDeliveryByShipment(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, shipmentID uuid.UUID, warehouseID *uuid.UUID) (*OperationResult, error) {
	pod, shipmentWarehouseID, err := s.repo.BuildProofOfDeliveryFromShipment(ctx, tenantID, shipmentID)
	if err != nil {
		return nil, err
	}
	if warehouseID != nil && *warehouseID != shipmentWarehouseID {
		return nil, apperr.ErrForbidden("shipment is outside the selected warehouse")
	}
	conn, ad, err := s.adapter(ctx, tenantID, erpType)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	payload := mustJSON(pod, map[string]any{})
	idempotencyDocNo := pod.PODNo
	if idempotencyDocNo == "" {
		idempotencyDocNo = pod.ShipmentNo
	}
	if idempotencyDocNo == "" {
		idempotencyDocNo = shipmentID.String()
	}
	doc := &domain.ImportedDocument{
		TenantID:           tenantID,
		WarehouseID:        &shipmentWarehouseID,
		AdapterType:        erpType,
		ExternalObjectType: "proof_of_delivery",
		ExternalDocEntry:   pod.ExternalDocEntry,
		ExternalDocNo:      idempotencyDocNo,
		ExternalDocNum:     pod.ExternalDocNo,
		SourceDocumentNo:   pod.ExternalDocNo,
		TargetDocumentNo:   firstString(pod.PODNo, pod.ShipmentNo),
		Direction:          "outbound",
		CorrelationID:      firstString(pod.CorrelationID, shipmentID.String()),
		Status:             "ERPPODPostingRequested",
		LocalObjectType:    "shipment",
		LocalObjectID:      &shipmentID,
		AvolexEntityType:   "shipment",
		AvolexEntityID:     &shipmentID,
		IdempotencyKey:     pod.IdempotencyKey,
		Payload:            payload,
	}
	inserted, err := s.repo.UpsertImportedDocument(ctx, doc)
	if err != nil {
		return nil, err
	}
	if !inserted {
		existing, getErr := s.repo.GetImportedDocumentByIdempotencyKey(ctx, tenantID, doc.IdempotencyKey)
		if getErr == nil && isRetryablePostingStatus(existing.Status) {
			_ = s.repo.UpdateImportedDocumentStatusByIdempotencyKey(ctx, tenantID, doc.IdempotencyKey, "ERPPODPostingRetryRequested", payload, &shipmentID)
		} else {
			s.finishSyncWithTrace(ctx, tenantID, erpType, "proof_of_delivery", "outbound", "DUPLICATE_DOCUMENT", start, 0, 1, "", traceFromPayload(pod))
			s.recordFailure(ctx, tenantID, erpType, "ERP_DUPLICATE_BLOCKED", "POD has already been queued or posted for this shipment", payload)
			return &OperationResult{AdapterType: erpType, Operation: "push_proof_of_delivery", Status: "DUPLICATE_DOCUMENT", Duplicates: 1, Pushed: false, Message: "POD already queued or posted"}, nil
		}
	}

	result, err := ad.PushProofOfDelivery(ctx, *pod)
	if err != nil {
		docStatus, syncStatus, errorType, message := postingFailureClassification(err, "ERPPODPostingFailed", "ERP_POD_POST_FAILED")
		failPayload := mustJSON(map[string]any{"request": pod, "error": err.Error(), "required_action": unknownResultRequiredAction(err)}, map[string]any{})
		_ = s.repo.UpdateImportedDocumentStatus(ctx, tenantID, doc.ID, docStatus, failPayload, &shipmentID)
		s.finishSyncWithTrace(ctx, tenantID, erpType, "proof_of_delivery", "outbound", syncStatus, start, 0, 0, message, traceFromPayload(pod))
		s.recordFailure(ctx, tenantID, erpType, errorType, message, failPayload)
		return nil, err
	}
	responsePayload := mustJSON(map[string]any{"request": pod, "response": result}, map[string]any{})
	_ = s.repo.UpdateImportedDocumentStatus(ctx, tenantID, doc.ID, "ERPPODPosted", responsePayload, &shipmentID)
	s.payload(ctx, tenantID, erpType, &conn.ID, "proof_of_delivery", "outbound", pod, result, 200, time.Since(start))
	s.finishSyncWithTrace(ctx, tenantID, erpType, "proof_of_delivery", "outbound", "SUCCESS", start, 1, 0, "", traceFromPayload(pod))
	return &OperationResult{AdapterType: erpType, Operation: "push_proof_of_delivery", Status: "SUCCESS", Pushed: result.Accepted, Message: result.Message, Documents: result}, nil
}

func (s *Service) ListProofOfDeliveries(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ImportedDocument, error) {
	return s.repo.ListImportedDocumentsByObject(ctx, tenantID, "proof_of_delivery", "outbound", limit)
}

func (s *Service) GetProofOfDeliveryStatus(ctx context.Context, tenantID, shipmentID uuid.UUID) (*domain.ImportedDocument, error) {
	return s.repo.GetImportedDocumentByLocalObject(ctx, tenantID, "proof_of_delivery", "outbound", shipmentID)
}

func (s *Service) ListSyncLogs(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.SyncLog, error) {
	return s.repo.ListSyncLogs(ctx, tenantID, limit)
}

func (s *Service) ListPayloadLogs(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.PayloadLog, error) {
	rows, err := s.repo.ListPayloadLogs(ctx, tenantID, limit)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].RequestPayload = security.MaskSensitiveJSON(rows[i].RequestPayload)
		rows[i].ResponsePayload = security.MaskSensitiveJSON(rows[i].ResponsePayload)
	}
	return rows, nil
}

func (s *Service) ListGoodsReceipts(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ImportedDocument, error) {
	return s.repo.ListImportedDocumentsByObject(ctx, tenantID, "goods_receipt", "outbound", limit)
}

func (s *Service) ListPurchaseOrders(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ImportedDocument, error) {
	return s.repo.ListImportedDocumentsByObject(ctx, tenantID, "purchase_order", "inbound", limit)
}

func (s *Service) GetPurchaseOrderMapping(ctx context.Context, tenantID, id uuid.UUID) (*domain.ImportedDocument, error) {
	return s.repo.GetImportedDocumentByID(ctx, tenantID, id)
}

func (s *Service) ListDeliveryOrders(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ImportedDocument, error) {
	return s.repo.ListImportedDocumentsByObject(ctx, tenantID, "delivery_order", "inbound", limit)
}

func (s *Service) GetDeliveryOrderMapping(ctx context.Context, tenantID, id uuid.UUID) (*domain.ImportedDocument, error) {
	return s.repo.GetImportedDocumentByID(ctx, tenantID, id)
}

func (s *Service) GetGoodsReceiptStatus(ctx context.Context, tenantID, receivingID uuid.UUID) (*domain.ImportedDocument, error) {
	return s.repo.GetImportedDocumentByLocalObject(ctx, tenantID, "goods_receipt", "outbound", receivingID)
}

func (s *Service) ListErrorLogs(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ErrorLog, error) {
	return s.repo.ListErrorLogs(ctx, tenantID, false, limit)
}

func (s *Service) ListRetryQueue(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.Job, error) {
	return s.repo.ListJobs(ctx, tenantID, []domain.JobStatus{domain.JobStatusFailed, domain.JobStatusRetry, domain.JobStatusQueued}, limit)
}

func (s *Service) RetryError(ctx context.Context, tenantID, id uuid.UUID) error {
	if err := s.repo.RetryJob(ctx, tenantID, id); err == nil {
		return nil
	}
	return s.repo.QueueErrorRetry(ctx, tenantID, id)
}

func (s *Service) RetryJob(ctx context.Context, tenantID, id uuid.UUID) error {
	return s.repo.RetryJob(ctx, tenantID, id)
}

func (s *Service) ReplayJob(ctx context.Context, tenantID, id uuid.UUID, reason string, userID *uuid.UUID) (*domain.Job, error) {
	if strings.TrimSpace(reason) == "" {
		return nil, apperr.ErrValidation("replay reason is required")
	}
	return s.repo.ReplayJob(ctx, tenantID, id, reason, userID)
}

func (s *Service) RunReconciliation(ctx context.Context, in ReconciliationRunInput) (*ReconciliationSummary, error) {
	if in.TenantID == uuid.Nil {
		return nil, apperr.ErrTenantViolation()
	}
	if in.ERPType == "" {
		in.ERPType = domain.ERPTypeMock
	}
	if strings.TrimSpace(in.Scope) == "" {
		in.Scope = "MANUAL"
	}
	run := &domain.ReconciliationRun{
		ID:          uuid.New(),
		TenantID:    in.TenantID,
		WarehouseID: in.WarehouseID,
		AdapterType: in.ERPType,
		Scope:       strings.ToUpper(in.Scope),
		Status:      "RUNNING",
		StartedAt:   time.Now().UTC(),
		TriggeredBy: in.UserID,
	}
	if err := s.repo.CreateReconciliationRun(ctx, run); err != nil {
		return nil, err
	}
	items, err := s.repo.BuildReconciliationItems(ctx, in.TenantID, in.ERPType, in.WarehouseID, in.DocumentID, run.ID)
	if err != nil {
		_ = s.repo.FinishReconciliationRun(ctx, run.ID, "FAILED", 0, 0, err.Error())
		return nil, err
	}
	if err := s.repo.SaveReconciliationItems(ctx, items); err != nil {
		_ = s.repo.FinishReconciliationRun(ctx, run.ID, "FAILED", len(items), mismatchCount(items), err.Error())
		return nil, err
	}
	mismatches := mismatchCount(items)
	status := "MATCHED"
	if mismatches > 0 {
		status = "MISMATCH_FOUND"
	}
	if err := s.repo.FinishReconciliationRun(ctx, run.ID, status, len(items), mismatches, ""); err != nil {
		return nil, err
	}
	finished := time.Now().UTC()
	run.Status = status
	run.TotalItems = len(items)
	run.MismatchCount = mismatches
	run.FinishedAt = &finished
	return reconciliationSummary(run, items), nil
}

func (s *Service) ListReconciliation(ctx context.Context, tenantID uuid.UUID, runID *uuid.UUID, statuses []domain.ReconciliationStatus, limit int) (*ReconciliationSummary, error) {
	runs, err := s.repo.ListReconciliationRuns(ctx, tenantID, limit)
	if err != nil {
		return nil, err
	}
	items, err := s.repo.ListReconciliationItems(ctx, tenantID, runID, statuses, limit)
	if err != nil {
		return nil, err
	}
	var latest *domain.ReconciliationRun
	if len(runs) > 0 {
		latest = &runs[0]
	}
	summary := reconciliationSummary(latest, items)
	return summary, nil
}

func (s *Service) GetReconciliationItem(ctx context.Context, tenantID, id uuid.UUID) (*domain.ReconciliationItem, error) {
	return s.repo.GetReconciliationItem(ctx, tenantID, id)
}

func (s *Service) ResolveReconciliationItem(ctx context.Context, tenantID, id uuid.UUID, notes string, userID *uuid.UUID) error {
	if strings.TrimSpace(notes) == "" {
		return apperr.ErrValidation("resolution notes are required")
	}
	return s.repo.ResolveReconciliationItem(ctx, tenantID, id, notes, userID)
}

func (s *Service) RetryReconciliationItem(ctx context.Context, tenantID, id uuid.UUID) (*ReconciliationSummary, error) {
	item, err := s.repo.GetReconciliationItem(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	return s.RunReconciliation(ctx, ReconciliationRunInput{
		TenantID:    tenantID,
		ERPType:     item.AdapterType,
		WarehouseID: item.WarehouseID,
		DocumentID:  nil,
		Scope:       "RETRY",
	})
}

func (s *Service) RunConflictDetection(ctx context.Context, in ConflictDetectionInput) (*ConflictSummary, error) {
	if in.TenantID == uuid.Nil {
		return nil, apperr.ErrTenantViolation()
	}
	if in.ERPType == "" {
		in.ERPType = domain.ERPTypeMock
	}
	conflicts, err := s.repo.BuildConflictItems(ctx, in.TenantID, in.ERPType, in.WarehouseID, in.DocumentID)
	if err != nil {
		return nil, err
	}
	if err := s.repo.UpsertConflicts(ctx, conflicts); err != nil {
		return nil, err
	}
	rows, err := s.repo.ListConflicts(ctx, in.TenantID, nil, 250)
	if err != nil {
		return nil, err
	}
	return conflictSummary(rows), nil
}

func (s *Service) ListConflicts(ctx context.Context, tenantID uuid.UUID, statuses []domain.ConflictStatus, limit int) (*ConflictSummary, error) {
	rows, err := s.repo.ListConflicts(ctx, tenantID, statuses, limit)
	if err != nil {
		return nil, err
	}
	return conflictSummary(rows), nil
}

func (s *Service) GetConflict(ctx context.Context, tenantID, id uuid.UUID) (*domain.ERPConflict, error) {
	return s.repo.GetConflict(ctx, tenantID, id)
}

func (s *Service) ListConflictAudit(ctx context.Context, tenantID, id uuid.UUID) ([]domain.ERPConflictAuditLog, error) {
	return s.repo.ListConflictAuditLogs(ctx, tenantID, id)
}

func (s *Service) ResolveConflict(ctx context.Context, tenantID, id uuid.UUID, status domain.ConflictStatus, strategy domain.ConflictResolutionStrategy, notes string, userID *uuid.UUID) error {
	if !allowedConflictTerminalStatus(status) {
		return apperr.ErrValidation("conflict can only be resolved as RESOLVED, WAIVED, or REJECTED")
	}
	if !allowedConflictStrategy(strategy) {
		return apperr.ErrValidation("unsupported ERP conflict resolution strategy")
	}
	if strings.TrimSpace(notes) == "" {
		return apperr.ErrValidation("resolution notes are required")
	}
	return s.repo.ResolveConflict(ctx, tenantID, id, status, strategy, notes, userID)
}

func (s *Service) RunScheduledSync(ctx context.Context, scheduler domain.Scheduler) error {
	if scheduler.TenantID == uuid.Nil {
		return apperr.ErrValidation("scheduler tenant is required")
	}
	if scheduler.ERPType == "" {
		scheduler.ERPType = domain.ERPTypeMock
	}
	flag, err := s.GetFeatureFlag(ctx, scheduler.TenantID)
	if err != nil {
		return err
	}
	if !flag.Enabled {
		return apperr.ErrForbidden("ERP integration is disabled for this tenant")
	}
	if flag.ERPType != nil && *flag.ERPType != scheduler.ERPType {
		return apperr.ErrForbidden("ERP scheduler adapter does not match tenant ERP type")
	}
	job := strings.ToLower(strings.TrimSpace(firstString(scheduler.JobName, scheduler.ObjectType)))
	switch {
	case strings.Contains(job, "po") || strings.Contains(job, "purchase"):
		_, err = s.PullPurchaseOrdersDelta(ctx, scheduler.TenantID, scheduler.ERPType, nil)
	case strings.Contains(job, "do") || strings.Contains(job, "delivery"):
		_, err = s.PullDeliveryOrdersDelta(ctx, scheduler.TenantID, scheduler.ERPType, nil)
	default:
		err = apperr.ErrValidation("unsupported ERP scheduler job: " + scheduler.JobName)
	}
	return err
}

func (s *Service) ListDueSchedulers(ctx context.Context, now time.Time, limit int) ([]domain.Scheduler, error) {
	return s.repo.ListDueSchedulers(ctx, now, limit)
}

func (s *Service) MarkSchedulerRun(ctx context.Context, id uuid.UUID, status string, nextRunAt *time.Time) error {
	return s.repo.MarkSchedulerRun(ctx, id, status, nextRunAt)
}

func (s *Service) HandleGoodsReceiptCompleted(ctx context.Context, tenantID, receivingID uuid.UUID) error {
	flag, err := s.GetFeatureFlag(ctx, tenantID)
	if err != nil {
		return err
	}
	if !flag.Enabled || flag.ERPType == nil {
		return nil
	}
	_, err = s.PushGoodsReceiptByReceiving(ctx, tenantID, *flag.ERPType, receivingID, nil)
	return err
}

func (s *Service) HandlePODConfirmed(ctx context.Context, tenantID, shipmentID uuid.UUID) error {
	flag, err := s.GetFeatureFlag(ctx, tenantID)
	if err != nil {
		return err
	}
	if !flag.Enabled || flag.ERPType == nil {
		return nil
	}
	_, err = s.PushProofOfDeliveryByShipment(ctx, tenantID, *flag.ERPType, shipmentID, nil)
	return err
}

func (s *Service) ProcessRetryJobs(ctx context.Context, workerName string, limit int) (int, error) {
	jobs, err := s.repo.ClaimDueJobs(ctx, workerName, limit)
	if err != nil {
		return 0, err
	}
	processed := 0
	for _, job := range jobs {
		if err := s.processRetryJob(ctx, job); err != nil {
			retryAt := nextRetryAt(time.Now().UTC(), job.RetryCount+1)
			_ = s.repo.FailJob(ctx, job.ID, err.Error(), &retryAt)
			if job.RetryCount+1 >= job.MaxRetries {
				s.recordFailure(ctx, job.TenantID, job.ERPType, "ERP_RETRY_LIMIT_EXCEEDED", err.Error(), job.Payload)
			}
			continue
		}
		_ = s.repo.CompleteJob(ctx, job.ID)
		processed++
	}
	return processed, nil
}

func (s *Service) processRetryJob(ctx context.Context, job domain.Job) error {
	errorType := strings.ToUpper(firstString(job.ObjectType, job.Operation))
	switch {
	case strings.Contains(errorType, "GR"):
		var receipt adapter.GoodsReceipt
		if err := json.Unmarshal(job.Payload, &receipt); err != nil {
			return fmt.Errorf("decode GR retry payload: %w", err)
		}
		_, err := s.PushGoodsReceipt(ctx, job.TenantID, job.ERPType, receipt)
		return err
	case strings.Contains(errorType, "POD"):
		var pod adapter.ProofOfDelivery
		if err := json.Unmarshal(job.Payload, &pod); err != nil {
			return fmt.Errorf("decode POD retry payload: %w", err)
		}
		_, err := s.PushProofOfDelivery(ctx, job.TenantID, job.ERPType, pod)
		return err
	case strings.Contains(errorType, "PO"):
		_, err := s.PullPurchaseOrders(ctx, job.TenantID, job.ERPType)
		return err
	case strings.Contains(errorType, "DO"):
		_, err := s.PullDeliveryOrders(ctx, job.TenantID, job.ERPType)
		return err
	default:
		return apperr.ErrValidation("unsupported ERP retry job: " + job.Operation)
	}
}

func (s *Service) Health(ctx context.Context, tenantID uuid.UUID) (map[string]any, error) {
	flag, _ := s.GetFeatureFlag(ctx, tenantID)
	erpType := domain.ERPTypeMock
	if flag.ERPType != nil {
		erpType = *flag.ERPType
	}
	failed, _ := s.repo.CountFailedJobs(ctx, tenantID)
	retry, _ := s.repo.CountRetryJobs(ctx, tenantID)
	status := "FEATURE_FLAG_DISABLED"
	var connID *uuid.UUID
	if flag.Enabled {
		conn, err := s.repo.GetConnection(ctx, tenantID, erpType)
		if err == nil {
			status = string(conn.ConnectionStatus)
			connID = &conn.ID
		}
	}
	return map[string]any{"tenant_id": tenantID, "feature_enabled": flag.Enabled, "erp_type": erpType, "connection_id": connID, "connection_status": status, "failed_jobs": failed, "retry_queue": retry, "health_status": healthStatus(status, failed), "scheduler_status": "IDLE"}, nil
}

func (s *Service) GetOperationalMetrics(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) (*domain.OperationalMetrics, error) {
	metrics, err := s.repo.GetOperationalMetrics(ctx, tenantID, erpType)
	if err != nil {
		return nil, err
	}
	recordERPOperationalMetrics(metrics)
	return metrics, nil
}

func (s *Service) RecordWorkerHeartbeat(ctx context.Context, workerName string, healthy bool) {
	status := int16(0)
	if healthy {
		status = 1
	}
	if err := s.repo.UpsertWorkerHeartbeat(ctx, workerName, status); err != nil && s.log != nil {
		s.log.Warn("ERP worker heartbeat update failed", zap.String("worker_name", workerName), zap.Error(err))
	}
}

func (s *Service) adapter(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) (domain.Connection, adapter.ERPAdapter, error) {
	flag, err := s.GetFeatureFlag(ctx, tenantID)
	if err != nil {
		return domain.Connection{}, nil, err
	}
	if !flag.Enabled {
		return domain.Connection{}, nil, apperr.ErrForbidden("ERP integration is disabled for this tenant")
	}
	conn, err := s.repo.GetConnection(ctx, tenantID, erpType)
	if err != nil {
		return domain.Connection{}, nil, err
	}
	secret, err := security.DecryptSecret(conn.PasswordSecret)
	if err != nil {
		return domain.Connection{}, nil, apperr.ErrValidation("ERP credential decryption failed: " + err.Error())
	}
	if err := validateStoredConnectionSecurity(*conn); err != nil {
		return domain.Connection{}, nil, err
	}
	cfg := adapter.ConnectionConfig{
		TenantID:           tenantID.String(),
		ERPType:            conn.ERPType,
		BaseURL:            conn.BaseURL,
		CompanyDatabase:    conn.CompanyDatabase,
		Username:           conn.Username,
		PasswordSecret:     secret,
		AuthenticationMode: conn.AuthenticationMode,
		TimeoutSeconds:     conn.TimeoutSeconds,
		MockMode:           conn.MockMode,
		EndpointMapping:    decodeStringMap(conn.EndpointMapping),
		FieldMapping:       decodeNestedStringMap(conn.FieldMapping),
		PayloadTemplate:    decodeAnyMap(conn.PayloadTemplate),
		ObjectMapping:      decodeStringMap(conn.ObjectMapping),
		Headers:            map[string]string{},
	}
	return *conn, adapter.New(cfg), nil
}

func (s *Service) pullPurchaseOrdersFromAdapter(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, ad adapter.ERPAdapter, opts SyncRunOptions) ([]adapter.PurchaseOrder, *adapter.PullResult[adapter.PurchaseOrder], *domain.SyncCheckpoint, error) {
	if opts.FullResync {
		pos, err := ad.PullPurchaseOrders(ctx)
		return pos, &adapter.PullResult[adapter.PurchaseOrder]{Documents: pos, HighWaterMark: purchaseOrderHighWater(pos)}, nil, err
	}
	setting, checkpoint, pullOpts, err := s.deltaOptions(ctx, tenantID, erpType, "purchase_order", opts.WarehouseID)
	if err != nil {
		return nil, nil, nil, err
	}
	if !setting.SyncObjectEnabled {
		return []adapter.PurchaseOrder{}, &adapter.PullResult[adapter.PurchaseOrder]{Documents: []adapter.PurchaseOrder{}}, checkpoint, nil
	}
	if inc, ok := ad.(adapter.IncrementalERPAdapter); ok {
		result, err := inc.PullPurchaseOrdersDelta(ctx, pullOpts)
		if err != nil {
			return nil, result, checkpoint, err
		}
		_ = s.repo.BeginSyncCheckpoint(ctx, checkpoint, result.HighWaterMark, result.NextCursor, result.ContinuationToken)
		return result.Documents, result, checkpoint, nil
	}
	pos, err := ad.PullPurchaseOrders(ctx)
	if err != nil {
		return nil, nil, checkpoint, err
	}
	pos = filterPurchaseOrdersByUpdatedAt(pos, pullOpts.Since)
	result := &adapter.PullResult[adapter.PurchaseOrder]{Documents: pos, HighWaterMark: purchaseOrderHighWater(pos)}
	_ = s.repo.BeginSyncCheckpoint(ctx, checkpoint, result.HighWaterMark, "", "")
	return pos, result, checkpoint, nil
}

func (s *Service) pullDeliveryOrdersFromAdapter(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, ad adapter.ERPAdapter, opts SyncRunOptions) ([]adapter.DeliveryOrder, *adapter.PullResult[adapter.DeliveryOrder], *domain.SyncCheckpoint, error) {
	if opts.FullResync {
		dos, err := ad.PullDeliveryOrders(ctx)
		return dos, &adapter.PullResult[adapter.DeliveryOrder]{Documents: dos, HighWaterMark: deliveryOrderHighWater(dos)}, nil, err
	}
	setting, checkpoint, pullOpts, err := s.deltaOptions(ctx, tenantID, erpType, "delivery_order", opts.WarehouseID)
	if err != nil {
		return nil, nil, nil, err
	}
	if !setting.SyncObjectEnabled {
		return []adapter.DeliveryOrder{}, &adapter.PullResult[adapter.DeliveryOrder]{Documents: []adapter.DeliveryOrder{}}, checkpoint, nil
	}
	if inc, ok := ad.(adapter.IncrementalERPAdapter); ok {
		result, err := inc.PullDeliveryOrdersDelta(ctx, pullOpts)
		if err != nil {
			return nil, result, checkpoint, err
		}
		_ = s.repo.BeginSyncCheckpoint(ctx, checkpoint, result.HighWaterMark, result.NextCursor, result.ContinuationToken)
		return result.Documents, result, checkpoint, nil
	}
	dos, err := ad.PullDeliveryOrders(ctx)
	if err != nil {
		return nil, nil, checkpoint, err
	}
	dos = filterDeliveryOrdersByUpdatedAt(dos, pullOpts.Since)
	result := &adapter.PullResult[adapter.DeliveryOrder]{Documents: dos, HighWaterMark: deliveryOrderHighWater(dos)}
	_ = s.repo.BeginSyncCheckpoint(ctx, checkpoint, result.HighWaterMark, "", "")
	return dos, result, checkpoint, nil
}

func (s *Service) deltaOptions(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, objectType string, warehouseID *uuid.UUID) (*domain.SyncSetting, *domain.SyncCheckpoint, adapter.PullOptions, error) {
	setting, err := s.repo.GetSyncSetting(ctx, tenantID, erpType, objectType, warehouseID)
	if err != nil {
		return nil, nil, adapter.PullOptions{}, err
	}
	checkpoint, err := s.repo.GetSyncCheckpoint(ctx, tenantID, erpType, objectType, "inbound", warehouseID)
	if err != nil {
		return nil, nil, adapter.PullOptions{}, err
	}
	since := checkpoint.ExternalHighWaterMark
	if since != nil && setting.SyncOverlapMinutes > 0 {
		overlap := since.Add(-time.Duration(setting.SyncOverlapMinutes) * time.Minute)
		since = &overlap
	}
	return setting, checkpoint, adapter.PullOptions{
		Since:             since,
		OverlapMinutes:    setting.SyncOverlapMinutes,
		BatchSize:         setting.SyncBatchSize,
		MaxPages:          setting.SyncMaxPages,
		Cursor:            checkpoint.PaginationCursor,
		ContinuationToken: checkpoint.ContinuationToken,
		FullResync:        false,
	}, nil
}

func (s *Service) finishSync(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, objectType, direction, status string, started time.Time, count, duplicates int, errMsg string) {
	s.finishSyncWithTrace(ctx, tenantID, erpType, objectType, direction, status, started, count, duplicates, errMsg, traceContext{})
}

func (s *Service) finishSyncWithTrace(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, objectType, direction, status string, started time.Time, count, duplicates int, errMsg string, trace traceContext) {
	duration := time.Since(started).Milliseconds()
	finished := time.Now().UTC()
	_ = s.repo.SaveSyncLog(ctx, &domain.SyncLog{
		TenantID:       tenantID,
		WarehouseID:    trace.WarehouseID,
		ERPType:        erpType,
		ObjectType:     objectType,
		Direction:      direction,
		ExternalDocNo:  trace.ExternalDocNo,
		LocalDocNo:     trace.LocalDocNo,
		CorrelationID:  trace.CorrelationID,
		IdempotencyKey: trace.IdempotencyKey,
		Status:         status,
		StartedAt:      started,
		FinishedAt:     &finished,
		DurationMS:     &duration,
		Summary:        mustJSON(map[string]any{"count": count, "duplicates": duplicates}, map[string]any{}),
		ErrorMessage:   errMsg,
	})
	obsmetrics.ERPSyncTotal.WithLabelValues(string(erpType), objectType, direction, status).Inc()
	obsmetrics.ERPSyncLatency.WithLabelValues(string(erpType), objectType, direction).Observe(float64(duration) / 1000)
	if s.log != nil {
		fields := []zap.Field{
			zap.String("correlation_id", trace.CorrelationID),
			zap.String("tenant_id", tenantID.String()),
			zap.String("adapter_type", string(erpType)),
			zap.String("object_type", objectType),
			zap.String("external_doc_no", trace.ExternalDocNo),
			zap.String("local_doc_no", trace.LocalDocNo),
			zap.String("operation", direction+"_"+objectType),
			zap.Int("attempt", 0),
			zap.Int64("duration_ms", duration),
			zap.String("result", status),
		}
		if trace.WarehouseID != nil {
			fields = append(fields, zap.String("warehouse_id", trace.WarehouseID.String()))
		}
		if errMsg != "" || status == "FAILED" || status == "UNKNOWN_RESULT" {
			fields = append(fields, zap.String("error", errMsg))
			s.log.Warn("ERP sync operation completed with attention required", fields...)
		} else {
			s.log.Info("ERP sync operation completed", fields...)
		}
	}
}

func (s *Service) payload(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, connID *uuid.UUID, endpoint, direction string, req, resp any, code int, dur time.Duration) {
	ms := dur.Milliseconds()
	trace := traceFromPayload(req)
	if trace.ObjectType == "" {
		trace.ObjectType = endpoint
	}
	_ = s.repo.SavePayloadLog(ctx, &domain.PayloadLog{TenantID: tenantID, WarehouseID: trace.WarehouseID, ERPType: erpType, ConnectionID: connID, ObjectType: trace.ObjectType, Direction: direction, ExternalDocNo: trace.ExternalDocNo, LocalDocNo: trace.LocalDocNo, CorrelationID: trace.CorrelationID, IdempotencyKey: trace.IdempotencyKey, Endpoint: endpoint, RequestPayload: security.MustMaskedJSON(req, map[string]any{}), ResponsePayload: security.MustMaskedJSON(resp, map[string]any{}), ResponseStatus: &code, DurationMS: &ms})
}

func (s *Service) recordFailure(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, errorType, msg string, payload []byte) {
	if payload == nil {
		payload = []byte("{}")
	}
	payload = security.MaskSensitiveJSON(payload)
	_ = s.repo.SaveErrorLog(ctx, &domain.ErrorLog{TenantID: tenantID, ERPType: erpType, ErrorCode: errorType, ErrorType: errorType, ErrorMessage: msg, ErrorPayload: payload})
	if s.log != nil {
		s.log.Warn("ERP integration failure recorded",
			zap.String("tenant_id", tenantID.String()),
			zap.String("adapter_type", string(erpType)),
			zap.String("operation", errorType),
			zap.String("result", "FAILED"),
			zap.String("error", msg),
		)
	}
}

func mustJSON(v any, fallback any) []byte {
	out, err := json.Marshal(v)
	if err != nil || len(out) == 0 || string(out) == "null" {
		out, _ = json.Marshal(fallback)
	}
	return out
}

func decodeStringMap(raw []byte) map[string]string {
	out := map[string]string{}
	_ = json.Unmarshal(raw, &out)
	return out
}

func decodeNestedStringMap(raw []byte) map[string]map[string]string {
	out := map[string]map[string]string{}
	_ = json.Unmarshal(raw, &out)
	return out
}

func decodeAnyMap(raw []byte) map[string]any {
	out := map[string]any{}
	_ = json.Unmarshal(raw, &out)
	return out
}

func statusCode(err error) int {
	if err != nil {
		return 503
	}
	return 200
}

func traceFromPayload(req any) traceContext {
	switch v := req.(type) {
	case adapter.GoodsReceipt:
		return traceContext{
			WarehouseID:    parseUUIDPtr(v.WarehouseID),
			ObjectType:     "goods_receipt",
			ExternalDocNo:  v.ExternalDocNo,
			LocalDocNo:     v.ReceiptNo,
			CorrelationID:  firstString(v.CorrelationID, v.Reference),
			IdempotencyKey: v.IdempotencyKey,
		}
	case *adapter.GoodsReceipt:
		if v != nil {
			return traceFromPayload(*v)
		}
	case adapter.ProofOfDelivery:
		return traceContext{
			WarehouseID:    parseUUIDPtr(v.WarehouseID),
			ObjectType:     "proof_of_delivery",
			ExternalDocNo:  v.ExternalDocNo,
			LocalDocNo:     firstString(v.PODNo, v.ShipmentNo),
			CorrelationID:  firstString(v.CorrelationID, v.AvolexShipmentRef),
			IdempotencyKey: v.IdempotencyKey,
		}
	case *adapter.ProofOfDelivery:
		if v != nil {
			return traceFromPayload(*v)
		}
	}
	return traceContext{}
}

func parseUUIDPtr(raw string) *uuid.UUID {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil
	}
	return &id
}

func purchaseOrderHighWater(rows []adapter.PurchaseOrder) *time.Time {
	var max *time.Time
	for _, row := range rows {
		if row.ExternalUpdatedAt == nil {
			continue
		}
		if max == nil || row.ExternalUpdatedAt.After(*max) {
			v := *row.ExternalUpdatedAt
			max = &v
		}
	}
	return max
}

func deliveryOrderHighWater(rows []adapter.DeliveryOrder) *time.Time {
	var max *time.Time
	for _, row := range rows {
		if row.ExternalUpdatedAt == nil {
			continue
		}
		if max == nil || row.ExternalUpdatedAt.After(*max) {
			v := *row.ExternalUpdatedAt
			max = &v
		}
	}
	return max
}

func filterPurchaseOrdersByUpdatedAt(rows []adapter.PurchaseOrder, since *time.Time) []adapter.PurchaseOrder {
	if since == nil {
		return rows
	}
	out := make([]adapter.PurchaseOrder, 0, len(rows))
	for _, row := range rows {
		if row.ExternalUpdatedAt == nil || !row.ExternalUpdatedAt.Before(*since) {
			out = append(out, row)
		}
	}
	return out
}

func filterDeliveryOrdersByUpdatedAt(rows []adapter.DeliveryOrder, since *time.Time) []adapter.DeliveryOrder {
	if since == nil {
		return rows
	}
	out := make([]adapter.DeliveryOrder, 0, len(rows))
	for _, row := range rows {
		if row.ExternalUpdatedAt == nil || !row.ExternalUpdatedAt.Before(*since) {
			out = append(out, row)
		}
	}
	return out
}

func normalizeSyncSetting(setting *domain.SyncSetting) {
	if setting.ID == uuid.Nil {
		setting.ID = uuid.New()
	}
	if setting.SyncBatchSize <= 0 || setting.SyncBatchSize > 1000 {
		setting.SyncBatchSize = 100
	}
	if setting.SyncOverlapMinutes < 0 || setting.SyncOverlapMinutes > 1440 {
		setting.SyncOverlapMinutes = 10
	}
	if setting.SyncTimeoutSeconds <= 0 || setting.SyncTimeoutSeconds > 900 {
		setting.SyncTimeoutSeconds = 60
	}
	if setting.SyncMaxPages <= 0 || setting.SyncMaxPages > 100 {
		setting.SyncMaxPages = 10
	}
	if strings.TrimSpace(setting.CancellationSyncPolicy) == "" {
		setting.CancellationSyncPolicy = "MARK_CANCELLED"
	}
}

func reconciliationSummary(run *domain.ReconciliationRun, items []domain.ReconciliationItem) *ReconciliationSummary {
	summary := &ReconciliationSummary{
		Run:           run,
		Items:         items,
		StatusCounts:  map[string]int{},
		TypeCounts:    map[string]int{},
		MismatchCount: mismatchCount(items),
	}
	for _, item := range items {
		summary.StatusCounts[string(item.Status)]++
		summary.TypeCounts[item.ReconciliationType]++
	}
	return summary
}

func mismatchCount(items []domain.ReconciliationItem) int {
	count := 0
	for _, item := range items {
		if item.Status != domain.ReconciliationStatusMatched && item.Status != domain.ReconciliationStatusResolved {
			count++
		}
	}
	return count
}

func conflictSummary(items []domain.ERPConflict) *ConflictSummary {
	summary := &ConflictSummary{
		Conflicts:    items,
		StatusCounts: map[string]int{},
		TypeCounts:   map[string]int{},
	}
	for _, item := range items {
		summary.StatusCounts[string(item.Status)]++
		summary.TypeCounts[item.ConflictType]++
		if item.Status == domain.ConflictStatusOpen || item.Status == domain.ConflictStatusManualReview {
			summary.OpenCount++
		}
	}
	return summary
}

func allowedConflictTerminalStatus(status domain.ConflictStatus) bool {
	switch status {
	case domain.ConflictStatusResolved, domain.ConflictStatusWaived, domain.ConflictStatusRejected:
		return true
	default:
		return false
	}
}

func allowedConflictStrategy(strategy domain.ConflictResolutionStrategy) bool {
	switch strategy {
	case domain.ConflictResolutionAcceptERPVersion,
		domain.ConflictResolutionKeepAvolexVersion,
		domain.ConflictResolutionCancelRemainingQuantity,
		domain.ConflictResolutionCreateAdjustment,
		domain.ConflictResolutionCompensatingDocument,
		domain.ConflictResolutionRetrySynchronization,
		domain.ConflictResolutionSupervisorWaiver:
		return true
	default:
		return false
	}
}

func nextRetryAt(now time.Time, attempt int) time.Time {
	if attempt < 1 {
		attempt = 1
	}
	delay := time.Minute
	for i := 1; i < attempt && delay < 30*time.Minute; i++ {
		delay *= 2
	}
	if delay > 30*time.Minute {
		delay = 30 * time.Minute
	}
	return now.Add(delay)
}

func isRetryablePostingStatus(status string) bool {
	normalized := strings.ToUpper(strings.TrimSpace(status))
	if normalized == "" {
		return false
	}
	if normalized == "UNKNOWN_RESULT" || strings.Contains(normalized, "UNKNOWN") {
		return false
	}
	return strings.Contains(normalized, "FAILED") || strings.Contains(normalized, "RETRY") || normalized == "QUEUED"
}

func postingFailureClassification(err error, defaultDocStatus, defaultErrorType string) (docStatus, syncStatus, errorType, message string) {
	if adapter.IsUnknownResult(err) {
		msg := "UNKNOWN_RESULT: ERP posting outcome is uncertain; perform external lookup and reconciliation before retry"
		if err != nil {
			msg += ": " + err.Error()
		}
		return "UNKNOWN_RESULT", "UNKNOWN_RESULT", "ERP_UNKNOWN_RESULT", msg
	}
	return defaultDocStatus, "FAILED", defaultErrorType, err.Error()
}

func unknownResultRequiredAction(err error) string {
	if adapter.IsUnknownResult(err) {
		return "external_lookup_reconciliation_manual_review"
	}
	return ""
}

func healthStatus(connectionStatus string, failed int64) string {
	if failed > 0 {
		return "DEGRADED"
	}
	if connectionStatus == string(domain.ConnectionStatusConnected) {
		return "HEALTHY"
	}
	return "IDLE"
}

func recordERPOperationalMetrics(metrics *domain.OperationalMetrics) {
	if metrics == nil {
		return
	}
	tenantID := metrics.TenantID.String()
	adapterType := string(metrics.AdapterType)
	obsmetrics.ERPQueueDepth.WithLabelValues(tenantID, adapterType).Set(float64(metrics.QueueDepth))
	obsmetrics.ERPOldestQueuedJobAge.WithLabelValues(tenantID, adapterType).Set(metrics.OldestQueuedJobAgeSeconds)
	obsmetrics.ERPRetryCount.WithLabelValues(tenantID, adapterType).Set(float64(metrics.RetryCount))
	obsmetrics.ERPDLQCount.WithLabelValues(tenantID, adapterType).Set(float64(metrics.DLQCount))
	obsmetrics.ERPReconciliationMismatchCount.WithLabelValues(tenantID, adapterType).Set(float64(metrics.ReconciliationMismatchCount))
	obsmetrics.ERPUnknownResultCount.WithLabelValues(tenantID, adapterType).Set(float64(metrics.UnknownResultCount))
	obsmetrics.ERPCheckpointLag.WithLabelValues(tenantID, adapterType).Set(metrics.CheckpointLagSeconds)
	obsmetrics.ERPDocumentsProcessedPerMinute.WithLabelValues(tenantID, adapterType).Set(metrics.DocumentsProcessedPerMinute)
	obsmetrics.ERPAdapterHealth.WithLabelValues(tenantID, adapterType, metrics.AdapterHealth).Set(erpHealthGaugeValue(metrics.AdapterHealth))
	if metrics.LastSuccessfulPullAt != nil {
		obsmetrics.ERPLastSuccessfulSyncTimestamp.WithLabelValues(tenantID, adapterType, "inbound").Set(float64(metrics.LastSuccessfulPullAt.Unix()))
	}
	if metrics.LastSuccessfulPushAt != nil {
		obsmetrics.ERPLastSuccessfulSyncTimestamp.WithLabelValues(tenantID, adapterType, "outbound").Set(float64(metrics.LastSuccessfulPushAt.Unix()))
	}
}

func erpHealthGaugeValue(status string) float64 {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "CONNECTED", "HEALTHY", "ACTIVE", "SUCCESS", "OK":
		return 1
	default:
		return 0
	}
}

func firstString(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func validateConnectionSecurity(in SaveConnectionInput) error {
	if in.ERPType == domain.ERPTypeMock || in.MockMode {
		return nil
	}
	if strings.TrimSpace(in.BaseURL) == "" {
		return apperr.ErrValidation("ERP base URL is required")
	}
	if isProductionEnv() {
		if !in.SSLEnabled {
			return apperr.ErrValidation("production ERP connections must enable TLS validation")
		}
		if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(in.BaseURL)), "https://") {
			return apperr.ErrValidation("production ERP connections must use HTTPS")
		}
	}
	if in.SSLEnabled && strings.HasPrefix(strings.ToLower(strings.TrimSpace(in.BaseURL)), "http://") && isProductionEnv() {
		return apperr.ErrValidation("insecure ERP HTTP endpoint is not allowed in production")
	}
	return nil
}

func validateStoredConnectionSecurity(conn domain.Connection) error {
	return validateConnectionSecurity(SaveConnectionInput{
		ERPType:    conn.ERPType,
		BaseURL:    conn.BaseURL,
		SSLEnabled: conn.SSLEnabled,
		MockMode:   conn.MockMode,
	})
}

func isProductionEnv() bool {
	for _, key := range []string{"APP_ENV", "STATE", "ENV"} {
		if strings.EqualFold(strings.TrimSpace(getenv(key)), "production") {
			return true
		}
	}
	return false
}

var getenv = func(key string) string {
	return os.Getenv(key)
}
