package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/erp/adapter"
	"github.com/rifqyar/wms-backend/internal/erp/domain"
	"github.com/rifqyar/wms-backend/internal/erp/repository"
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
	retry := mustJSON(in.RetryPolicy, map[string]any{"max_attempts": 3, "backoff_seconds": 30})
	conn := &domain.Connection{
		ID:                 uuid.New(),
		TenantID:           in.TenantID,
		ERPType:            in.ERPType,
		ConnectionName:     in.ConnectionName,
		BaseURL:            in.BaseURL,
		CompanyDatabase:    in.CompanyDatabase,
		Username:           in.Username,
		PasswordSecret:     in.PasswordSecret,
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
	s.payload(ctx, tenantID, erpType, &conn.ID, "test_connection", "outbound", map[string]any{"base_url": conn.BaseURL}, result, statusCode(err), time.Since(start))
	return result, err
}

func (s *Service) PullPurchaseOrders(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) (*OperationResult, error) {
	conn, ad, err := s.adapter(ctx, tenantID, erpType)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	pos, err := ad.PullPurchaseOrders(ctx)
	if err != nil {
		s.finishSync(ctx, tenantID, erpType, "purchase_order", "inbound", "FAILED", start, 0, 0, err.Error())
		s.recordFailure(ctx, tenantID, erpType, "ERP_PULL_FAILED", err.Error(), nil)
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
	s.payload(ctx, tenantID, erpType, &conn.ID, "purchase_orders", "inbound", map[string]any{"operation": "pull_purchase_orders"}, pos, 200, time.Since(start))
	s.finishSync(ctx, tenantID, erpType, "purchase_order", "inbound", "SUCCESS", start, imported, dup, "")
	return &OperationResult{AdapterType: erpType, Operation: "pull_purchase_orders", Status: "SUCCESS", Imported: imported, Duplicates: dup, Message: "purchase orders pulled", Documents: pos}, nil
}

func (s *Service) PullDeliveryOrders(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) (*OperationResult, error) {
	conn, ad, err := s.adapter(ctx, tenantID, erpType)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	dos, err := ad.PullDeliveryOrders(ctx)
	if err != nil {
		s.finishSync(ctx, tenantID, erpType, "delivery_order", "inbound", "FAILED", start, 0, 0, err.Error())
		s.recordFailure(ctx, tenantID, erpType, "ERP_PULL_FAILED", err.Error(), nil)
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
	ok, err := s.repo.UpsertImportedDocument(ctx, &domain.ImportedDocument{TenantID: tenantID, AdapterType: erpType, ExternalObjectType: "goods_receipt", ExternalDocEntry: receipt.ExternalDocEntry, ExternalDocNo: idempotencyDocNo, ExternalDocNum: receipt.ExternalDocNo, Direction: "outbound", Status: "QUEUED", LocalObjectType: "goods_receipt", AvolexEntityType: "goods_receipt", Payload: payload})
	if err != nil {
		return nil, err
	}
	if !ok {
		s.finishSync(ctx, tenantID, erpType, "goods_receipt", "outbound", "DUPLICATE", start, 0, 1, "")
		s.recordFailure(ctx, tenantID, erpType, "ERP_DUPLICATE_BLOCKED", "goods receipt was already posted or queued", payload)
		return &OperationResult{AdapterType: erpType, Operation: "push_goods_receipt", Status: "DUPLICATE", Duplicates: 1, Pushed: false, Message: "goods receipt was already posted or queued"}, nil
	}
	result, err := ad.PushGoodsReceipt(ctx, receipt)
	if err != nil {
		s.finishSync(ctx, tenantID, erpType, "goods_receipt", "outbound", "FAILED", start, 0, 0, err.Error())
		s.recordFailure(ctx, tenantID, erpType, "ERP_GR_POST_FAILED", err.Error(), payload)
		return nil, err
	}
	s.payload(ctx, tenantID, erpType, &conn.ID, "goods_receipts", "outbound", receipt, result, 200, time.Since(start))
	s.finishSync(ctx, tenantID, erpType, "goods_receipt", "outbound", "SUCCESS", start, 1, 0, "")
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
		AdapterType:        erpType,
		ExternalObjectType: "goods_receipt",
		ExternalDocEntry:   receipt.ExternalDocEntry,
		ExternalDocNo:      receipt.ReceiptNo,
		ExternalDocNum:     receipt.ExternalDocNo,
		Direction:          "outbound",
		Status:             "ERPGRPostingRequested",
		LocalObjectType:    "receiving",
		LocalObjectID:      &receivingID,
		AvolexEntityType:   "receiving",
		AvolexEntityID:     &receivingID,
		Payload:            payload,
	}
	inserted, err := s.repo.UpsertImportedDocument(ctx, doc)
	if err != nil {
		return nil, err
	}
	if !inserted {
		s.finishSync(ctx, tenantID, erpType, "goods_receipt", "outbound", "DUPLICATE_DOCUMENT", start, 0, 1, "")
		s.recordFailure(ctx, tenantID, erpType, "ERP_DUPLICATE_BLOCKED", "goods receipt has already been queued or posted for this receiving document", payload)
		return &OperationResult{AdapterType: erpType, Operation: "push_goods_receipt", Status: "DUPLICATE_DOCUMENT", Duplicates: 1, Pushed: false, Message: "goods receipt already queued or posted"}, nil
	}

	result, err := ad.PushGoodsReceipt(ctx, *receipt)
	if err != nil {
		failPayload := mustJSON(map[string]any{"request": receipt, "error": err.Error()}, map[string]any{})
		_ = s.repo.UpdateImportedDocumentStatus(ctx, tenantID, doc.ID, "ERPGRPostingFailed", failPayload, &receivingID)
		s.finishSync(ctx, tenantID, erpType, "goods_receipt", "outbound", "FAILED", start, 0, 0, err.Error())
		s.recordFailure(ctx, tenantID, erpType, "ERP_GR_POST_FAILED", err.Error(), payload)
		return nil, err
	}
	responsePayload := mustJSON(map[string]any{"request": receipt, "response": result}, map[string]any{})
	_ = s.repo.UpdateImportedDocumentStatus(ctx, tenantID, doc.ID, "ERPGRPosted", responsePayload, &receivingID)
	s.payload(ctx, tenantID, erpType, &conn.ID, "goods_receipts", "outbound", receipt, result, 200, time.Since(start))
	s.finishSync(ctx, tenantID, erpType, "goods_receipt", "outbound", "SUCCESS", start, 1, 0, "")
	return &OperationResult{AdapterType: erpType, Operation: "push_goods_receipt", Status: "SUCCESS", Pushed: result.Accepted, Message: result.Message, Documents: result}, nil
}

func (s *Service) PushProofOfDelivery(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, pod adapter.ProofOfDelivery) (*OperationResult, error) {
	conn, ad, err := s.adapter(ctx, tenantID, erpType)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	payload := mustJSON(pod, map[string]any{})
	ok, err := s.repo.UpsertImportedDocument(ctx, &domain.ImportedDocument{TenantID: tenantID, AdapterType: erpType, ExternalObjectType: "proof_of_delivery", ExternalDocEntry: pod.ExternalDocEntry, ExternalDocNo: pod.ExternalDocNo, ExternalDocNum: pod.ExternalDocNo, Direction: "outbound", Status: "QUEUED", LocalObjectType: "proof_of_delivery", AvolexEntityType: "proof_of_delivery", Payload: payload})
	if err != nil {
		return nil, err
	}
	if !ok {
		s.finishSync(ctx, tenantID, erpType, "proof_of_delivery", "outbound", "DUPLICATE", start, 0, 1, "")
		s.recordFailure(ctx, tenantID, erpType, "ERP_DUPLICATE_BLOCKED", "proof of delivery was already posted or queued", payload)
		return &OperationResult{AdapterType: erpType, Operation: "push_proof_of_delivery", Status: "DUPLICATE", Duplicates: 1, Pushed: false, Message: "proof of delivery was already posted or queued"}, nil
	}
	result, err := ad.PushProofOfDelivery(ctx, pod)
	if err != nil {
		s.finishSync(ctx, tenantID, erpType, "proof_of_delivery", "outbound", "FAILED", start, 0, 0, err.Error())
		s.recordFailure(ctx, tenantID, erpType, "ERP_POD_POST_FAILED", err.Error(), payload)
		return nil, err
	}
	s.payload(ctx, tenantID, erpType, &conn.ID, "proof_of_delivery", "outbound", pod, result, 200, time.Since(start))
	s.finishSync(ctx, tenantID, erpType, "proof_of_delivery", "outbound", "SUCCESS", start, 1, 0, "")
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
		AdapterType:        erpType,
		ExternalObjectType: "proof_of_delivery",
		ExternalDocEntry:   pod.ExternalDocEntry,
		ExternalDocNo:      idempotencyDocNo,
		ExternalDocNum:     pod.ExternalDocNo,
		Direction:          "outbound",
		Status:             "ERPPODPostingRequested",
		LocalObjectType:    "shipment",
		LocalObjectID:      &shipmentID,
		AvolexEntityType:   "shipment",
		AvolexEntityID:     &shipmentID,
		Payload:            payload,
	}
	inserted, err := s.repo.UpsertImportedDocument(ctx, doc)
	if err != nil {
		return nil, err
	}
	if !inserted {
		s.finishSync(ctx, tenantID, erpType, "proof_of_delivery", "outbound", "DUPLICATE_DOCUMENT", start, 0, 1, "")
		s.recordFailure(ctx, tenantID, erpType, "ERP_DUPLICATE_BLOCKED", "POD has already been queued or posted for this shipment", payload)
		return &OperationResult{AdapterType: erpType, Operation: "push_proof_of_delivery", Status: "DUPLICATE_DOCUMENT", Duplicates: 1, Pushed: false, Message: "POD already queued or posted"}, nil
	}

	result, err := ad.PushProofOfDelivery(ctx, *pod)
	if err != nil {
		failPayload := mustJSON(map[string]any{"request": pod, "error": err.Error()}, map[string]any{})
		_ = s.repo.UpdateImportedDocumentStatus(ctx, tenantID, doc.ID, "ERPPODPostingFailed", failPayload, &shipmentID)
		s.finishSync(ctx, tenantID, erpType, "proof_of_delivery", "outbound", "FAILED", start, 0, 0, err.Error())
		s.recordFailure(ctx, tenantID, erpType, "ERP_POD_POST_FAILED", err.Error(), payload)
		return nil, err
	}
	responsePayload := mustJSON(map[string]any{"request": pod, "response": result}, map[string]any{})
	_ = s.repo.UpdateImportedDocumentStatus(ctx, tenantID, doc.ID, "ERPPODPosted", responsePayload, &shipmentID)
	s.payload(ctx, tenantID, erpType, &conn.ID, "proof_of_delivery", "outbound", pod, result, 200, time.Since(start))
	s.finishSync(ctx, tenantID, erpType, "proof_of_delivery", "outbound", "SUCCESS", start, 1, 0, "")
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
	return s.repo.ListPayloadLogs(ctx, tenantID, limit)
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
		_, err = s.PullPurchaseOrders(ctx, scheduler.TenantID, scheduler.ERPType)
	case strings.Contains(job, "do") || strings.Contains(job, "delivery"):
		_, err = s.PullDeliveryOrders(ctx, scheduler.TenantID, scheduler.ERPType)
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
			retryAt := time.Now().UTC().Add(time.Duration(job.RetryCount+1) * time.Minute)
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
	cfg := adapter.ConnectionConfig{
		TenantID:           tenantID.String(),
		ERPType:            conn.ERPType,
		BaseURL:            conn.BaseURL,
		CompanyDatabase:    conn.CompanyDatabase,
		Username:           conn.Username,
		PasswordSecret:     conn.PasswordSecret,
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

func (s *Service) finishSync(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, objectType, direction, status string, started time.Time, count, duplicates int, errMsg string) {
	duration := time.Since(started).Milliseconds()
	finished := time.Now().UTC()
	_ = s.repo.SaveSyncLog(ctx, &domain.SyncLog{TenantID: tenantID, ERPType: erpType, ObjectType: objectType, Direction: direction, Status: status, StartedAt: started, FinishedAt: &finished, DurationMS: &duration, Summary: mustJSON(map[string]any{"count": count, "duplicates": duplicates}, map[string]any{}), ErrorMessage: errMsg})
}

func (s *Service) payload(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, connID *uuid.UUID, endpoint, direction string, req, resp any, code int, dur time.Duration) {
	ms := dur.Milliseconds()
	_ = s.repo.SavePayloadLog(ctx, &domain.PayloadLog{TenantID: tenantID, ERPType: erpType, ConnectionID: connID, Direction: direction, Endpoint: endpoint, RequestPayload: mustJSON(req, map[string]any{}), ResponsePayload: mustJSON(resp, map[string]any{}), ResponseStatus: &code, DurationMS: &ms})
}

func (s *Service) recordFailure(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, errorType, msg string, payload []byte) {
	if payload == nil {
		payload = []byte("{}")
	}
	_ = s.repo.SaveErrorLog(ctx, &domain.ErrorLog{TenantID: tenantID, ERPType: erpType, ErrorCode: errorType, ErrorType: errorType, ErrorMessage: msg, ErrorPayload: payload})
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

func healthStatus(connectionStatus string, failed int64) string {
	if failed > 0 {
		return "DEGRADED"
	}
	if connectionStatus == string(domain.ConnectionStatusConnected) {
		return "HEALTHY"
	}
	return "IDLE"
}

func firstString(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
