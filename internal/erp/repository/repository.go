package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/erp/adapter"
	"github.com/rifqyar/wms-backend/internal/erp/domain"
	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	integrationdomain "github.com/rifqyar/wms-backend/internal/integration/domain"
	omsdomain "github.com/rifqyar/wms-backend/internal/oms/domain"
	wmsdomain "github.com/rifqyar/wms-backend/internal/wms/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository interface {
	ListERPTypes(ctx context.Context) ([]domain.ERPTypeDefinition, error)
	GetFeatureFlag(ctx context.Context, tenantID uuid.UUID) (*domain.FeatureFlag, error)
	UpsertFeatureFlag(ctx context.Context, flag *domain.FeatureFlag) error
	ListEnabledFeatureFlags(ctx context.Context) ([]domain.FeatureFlag, error)

	UpsertConnection(ctx context.Context, conn *domain.Connection) error
	GetConnection(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) (*domain.Connection, error)
	ListConnections(ctx context.Context, tenantID uuid.UUID) ([]domain.Connection, error)
	UpdateConnectionStatus(ctx context.Context, id uuid.UUID, status domain.ConnectionStatus, errMsg string) error
	UpdateConnectionTestResult(ctx context.Context, id uuid.UUID, status domain.ConnectionStatus, errMsg string, result []byte) error

	UpsertMapping(ctx context.Context, mapping *domain.ObjectMapping) error
	ListMappings(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) ([]domain.ObjectMapping, error)

	UpsertScheduler(ctx context.Context, scheduler *domain.Scheduler) error
	ListSchedulers(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) ([]domain.Scheduler, error)
	ListDueSchedulers(ctx context.Context, now time.Time, limit int) ([]domain.Scheduler, error)
	MarkSchedulerRun(ctx context.Context, id uuid.UUID, status string, nextRunAt *time.Time) error

	ListJobs(ctx context.Context, tenantID uuid.UUID, statuses []domain.JobStatus, limit int) ([]domain.Job, error)
	ClaimDueJobs(ctx context.Context, workerName string, limit int) ([]domain.Job, error)
	CompleteJob(ctx context.Context, jobID uuid.UUID) error
	FailJob(ctx context.Context, jobID uuid.UUID, errMsg string, retryAt *time.Time) error
	RetryJob(ctx context.Context, tenantID, jobID uuid.UUID) error
	CountFailedJobs(ctx context.Context, tenantID uuid.UUID) (int64, error)
	CountRetryJobs(ctx context.Context, tenantID uuid.UUID) (int64, error)

	ListSyncLogs(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.SyncLog, error)
	ListErrorLogs(ctx context.Context, tenantID uuid.UUID, unresolvedOnly bool, limit int) ([]domain.ErrorLog, error)
	ListPayloadLogs(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.PayloadLog, error)
	SaveSyncLog(ctx context.Context, log *domain.SyncLog) error
	SaveErrorLog(ctx context.Context, log *domain.ErrorLog) error
	QueueErrorRetry(ctx context.Context, tenantID, errorID uuid.UUID) error
	SavePayloadLog(ctx context.Context, log *domain.PayloadLog) error
	UpsertImportedDocument(ctx context.Context, doc *domain.ImportedDocument) (bool, error)
	UpdateImportedDocumentStatus(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, status string, payload []byte, localObjectID *uuid.UUID) error
	ListImportedDocuments(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ImportedDocument, error)
	ListImportedDocumentsByObject(ctx context.Context, tenantID uuid.UUID, objectType, direction string, limit int) ([]domain.ImportedDocument, error)
	GetImportedDocumentByLocalObject(ctx context.Context, tenantID uuid.UUID, objectType, direction string, localObjectID uuid.UUID) (*domain.ImportedDocument, error)
	GetImportedDocumentByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.ImportedDocument, error)
	ImportPurchaseOrder(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, po adapter.PurchaseOrder) (*domain.ImportedDocument, bool, error)
	ImportDeliveryOrder(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, delivery adapter.DeliveryOrder) (*domain.ImportedDocument, bool, error)
	BuildGoodsReceiptFromReceiving(ctx context.Context, tenantID, receivingID uuid.UUID) (*adapter.GoodsReceipt, uuid.UUID, error)
	BuildProofOfDeliveryFromShipment(ctx context.Context, tenantID, shipmentID uuid.UUID) (*adapter.ProofOfDelivery, uuid.UUID, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) q(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.db).WithContext(ctx)
}

func (r *repository) ListERPTypes(ctx context.Context) ([]domain.ERPTypeDefinition, error) {
	var rows []domain.ERPTypeDefinition
	err := r.q(ctx).Where("is_active = TRUE").Order("erp_name ASC").Find(&rows).Error
	return rows, err
}

func (r *repository) GetFeatureFlag(ctx context.Context, tenantID uuid.UUID) (*domain.FeatureFlag, error) {
	var flag domain.FeatureFlag
	err := r.q(ctx).Where("tenant_id = ?", tenantID).First(&flag).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("erp feature flag")
	}
	return &flag, err
}

func (r *repository) UpsertFeatureFlag(ctx context.Context, flag *domain.FeatureFlag) error {
	return r.q(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "tenant_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"enabled", "erp_type", "sync_mode", "enabled_by", "enabled_at", "disabled_at", "updated_at",
		}),
	}).Create(flag).Error
}

func (r *repository) ListEnabledFeatureFlags(ctx context.Context) ([]domain.FeatureFlag, error) {
	var flags []domain.FeatureFlag
	err := r.q(ctx).Where("enabled = TRUE AND erp_type IS NOT NULL").Find(&flags).Error
	return flags, err
}

func (r *repository) UpsertConnection(ctx context.Context, conn *domain.Connection) error {
	return r.q(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "tenant_id"}, {Name: "erp_type"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"connection_name", "base_url", "company_database", "username", "password_secret",
			"authentication_mode", "ssl_enabled", "timeout_seconds", "retry_policy", "enabled",
			"mock_mode", "endpoint_mapping", "field_mapping", "payload_template", "object_mapping",
			"updated_by", "updated_at",
		}),
	}).Create(conn).Error
}

func (r *repository) GetConnection(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) (*domain.Connection, error) {
	var conn domain.Connection
	err := r.q(ctx).Where("tenant_id = ? AND erp_type = ?", tenantID, erpType).First(&conn).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("erp connection")
	}
	return &conn, err
}

func (r *repository) ListConnections(ctx context.Context, tenantID uuid.UUID) ([]domain.Connection, error) {
	var rows []domain.Connection
	err := r.q(ctx).Where("tenant_id = ?", tenantID).Order("created_at DESC").Find(&rows).Error
	return rows, err
}

func (r *repository) UpdateConnectionStatus(ctx context.Context, id uuid.UUID, status domain.ConnectionStatus, errMsg string) error {
	updates := map[string]any{"connection_status": status, "last_error": errMsg, "updated_at": gorm.Expr("NOW()")}
	if status == domain.ConnectionStatusConnected {
		updates["last_success"] = gorm.Expr("NOW()")
		updates["last_failure"] = nil
	} else {
		updates["last_failure"] = gorm.Expr("NOW()")
	}
	return r.q(ctx).Model(&domain.Connection{}).Where("id = ?", id).Updates(updates).Error
}

func (r *repository) UpdateConnectionTestResult(ctx context.Context, id uuid.UUID, status domain.ConnectionStatus, errMsg string, result []byte) error {
	updates := map[string]any{
		"connection_status": status,
		"last_error":        errMsg,
		"last_test_result":  result,
		"updated_at":        gorm.Expr("NOW()"),
	}
	if status == domain.ConnectionStatusConnected {
		updates["last_success"] = gorm.Expr("NOW()")
		updates["last_failure"] = nil
	} else {
		updates["last_failure"] = gorm.Expr("NOW()")
	}
	return r.q(ctx).Model(&domain.Connection{}).Where("id = ?", id).Updates(updates).Error
}

func (r *repository) UpsertMapping(ctx context.Context, mapping *domain.ObjectMapping) error {
	return r.q(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "tenant_id"}, {Name: "erp_type"}, {Name: "object_type"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"local_object_type", "erp_object_type", "field_mapping", "transform_rules", "enabled", "updated_by", "updated_at",
		}),
	}).Create(mapping).Error
}

func (r *repository) ListMappings(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) ([]domain.ObjectMapping, error) {
	var rows []domain.ObjectMapping
	err := r.q(ctx).Where("tenant_id = ? AND erp_type = ?", tenantID, erpType).Order("object_type ASC").Find(&rows).Error
	return rows, err
}

func (r *repository) UpsertScheduler(ctx context.Context, scheduler *domain.Scheduler) error {
	return r.q(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "tenant_id"}, {Name: "erp_type"}, {Name: "job_name"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"object_type", "sync_direction", "sync_mode", "cron_expression", "enabled",
			"next_run_at", "updated_by", "updated_at",
		}),
	}).Create(scheduler).Error
}

func (r *repository) ListSchedulers(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType) ([]domain.Scheduler, error) {
	var rows []domain.Scheduler
	err := r.q(ctx).Where("tenant_id = ? AND erp_type = ?", tenantID, erpType).Order("job_name ASC").Find(&rows).Error
	return rows, err
}

func (r *repository) ListDueSchedulers(ctx context.Context, now time.Time, limit int) ([]domain.Scheduler, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var rows []domain.Scheduler
	syncModes := []string{
		string(domain.SyncModeScheduled), string(domain.SyncModeNearRealtime), string(domain.SyncModeRealtime),
		"SCHEDULED", "NEAR_REALTIME", "REALTIME",
	}
	err := r.q(ctx).
		Where("enabled = TRUE AND sync_mode IN ? AND (next_run_at IS NULL OR next_run_at <= ?)", syncModes, now).
		Order("COALESCE(next_run_at, created_at) ASC").
		Limit(limit).
		Find(&rows).Error
	return rows, err
}

func (r *repository) MarkSchedulerRun(ctx context.Context, id uuid.UUID, status string, nextRunAt *time.Time) error {
	updates := map[string]any{
		"last_run_at": gorm.Expr("NOW()"),
		"last_status": status,
		"status":      status,
		"updated_at":  gorm.Expr("NOW()"),
		"next_run_at": nextRunAt,
	}
	return r.q(ctx).Model(&domain.Scheduler{}).Where("id = ?", id).Updates(updates).Error
}

func (r *repository) ListJobs(ctx context.Context, tenantID uuid.UUID, statuses []domain.JobStatus, limit int) ([]domain.Job, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var rows []domain.Job
	q := r.q(ctx).Where("tenant_id = ?", tenantID)
	if len(statuses) > 0 {
		q = q.Where("job_status IN ?", statuses)
	}
	err := q.Order("priority ASC, created_at ASC").Limit(limit).Find(&rows).Error
	return rows, err
}

func (r *repository) ClaimDueJobs(ctx context.Context, workerName string, limit int) ([]domain.Job, error) {
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	var rows []domain.Job
	err := r.q(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.WithContext(ctx).
			Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("job_status IN ? AND (next_retry_at IS NULL OR next_retry_at <= NOW())", []domain.JobStatus{domain.JobStatusQueued, domain.JobStatusRetry}).
			Order("priority ASC, created_at ASC").
			Limit(limit).
			Find(&rows).Error; err != nil {
			return err
		}
		for _, row := range rows {
			if err := tx.WithContext(ctx).Model(&domain.Job{}).
				Where("id = ? AND job_status IN ?", row.ID, []domain.JobStatus{domain.JobStatusQueued, domain.JobStatusRetry}).
				Updates(map[string]any{"locked_by": workerName, "locked_at": gorm.Expr("NOW()"), "updated_at": gorm.Expr("NOW()")}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	return rows, err
}

func (r *repository) CompleteJob(ctx context.Context, jobID uuid.UUID) error {
	return r.q(ctx).Model(&domain.Job{}).
		Where("id = ?", jobID).
		Updates(map[string]any{
			"job_status":    domain.JobStatusDone,
			"status":        "DONE",
			"locked_by":     nil,
			"locked_at":     nil,
			"last_error":    "",
			"error_message": "",
			"updated_at":    gorm.Expr("NOW()"),
		}).Error
}

func (r *repository) FailJob(ctx context.Context, jobID uuid.UUID, errMsg string, retryAt *time.Time) error {
	var job domain.Job
	if err := r.q(ctx).Where("id = ?", jobID).First(&job).Error; err != nil {
		return err
	}
	nextRetry := job.RetryCount + 1
	status := domain.JobStatusRetry
	legacyStatus := "RETRY"
	if nextRetry >= job.MaxRetries {
		status = domain.JobStatusFailed
		legacyStatus = "FAILED"
		retryAt = nil
	}
	return r.q(ctx).Model(&domain.Job{}).
		Where("id = ?", jobID).
		Updates(map[string]any{
			"job_status":    status,
			"status":        legacyStatus,
			"retry_count":   nextRetry,
			"next_retry_at": retryAt,
			"locked_by":     nil,
			"locked_at":     nil,
			"last_error":    errMsg,
			"error_message": errMsg,
			"updated_at":    gorm.Expr("NOW()"),
		}).Error
}

func (r *repository) RetryJob(ctx context.Context, tenantID, jobID uuid.UUID) error {
	res := r.q(ctx).Model(&domain.Job{}).
		Where("tenant_id = ? AND id = ? AND job_status IN ?", tenantID, jobID, []domain.JobStatus{domain.JobStatusFailed, domain.JobStatusRetry}).
		Updates(map[string]any{
			"job_status":    domain.JobStatusQueued,
			"retry_count":   0,
			"next_retry_at": nil,
			"last_error":    "",
			"updated_at":    gorm.Expr("NOW()"),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apperr.ErrNotFound("erp retry job")
	}
	return nil
}

func (r *repository) CountFailedJobs(ctx context.Context, tenantID uuid.UUID) (int64, error) {
	var count int64
	err := r.q(ctx).Model(&domain.Job{}).Where("tenant_id = ? AND job_status = ?", tenantID, domain.JobStatusFailed).Count(&count).Error
	return count, err
}

func (r *repository) CountRetryJobs(ctx context.Context, tenantID uuid.UUID) (int64, error) {
	var count int64
	err := r.q(ctx).Model(&domain.Job{}).Where("tenant_id = ? AND job_status = ?", tenantID, domain.JobStatusRetry).Count(&count).Error
	return count, err
}

func (r *repository) ListSyncLogs(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.SyncLog, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var rows []domain.SyncLog
	err := r.q(ctx).Where("tenant_id = ?", tenantID).Order("started_at DESC").Limit(limit).Find(&rows).Error
	return rows, err
}

func (r *repository) ListErrorLogs(ctx context.Context, tenantID uuid.UUID, unresolvedOnly bool, limit int) ([]domain.ErrorLog, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var rows []domain.ErrorLog
	q := r.q(ctx).Where("tenant_id = ?", tenantID)
	if unresolvedOnly {
		q = q.Where("resolved = FALSE")
	}
	err := q.Order("created_at DESC").Limit(limit).Find(&rows).Error
	return rows, err
}

func (r *repository) ListPayloadLogs(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.PayloadLog, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var rows []domain.PayloadLog
	err := r.q(ctx).Where("tenant_id = ?", tenantID).Order("created_at DESC").Limit(limit).Find(&rows).Error
	return rows, err
}

func (r *repository) SaveSyncLog(ctx context.Context, log *domain.SyncLog) error {
	return r.q(ctx).Create(log).Error
}

func (r *repository) SaveErrorLog(ctx context.Context, log *domain.ErrorLog) error {
	return r.q(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.WithContext(ctx).Create(log).Error; err != nil {
			return err
		}
		return r.raiseERPAlert(ctx, tx, log)
	})
}

func (r *repository) QueueErrorRetry(ctx context.Context, tenantID, errorID uuid.UUID) error {
	var errLog domain.ErrorLog
	if err := r.q(ctx).Where("tenant_id = ? AND id = ?", tenantID, errorID).First(&errLog).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperr.ErrNotFound("erp error")
		}
		return err
	}
	job := &domain.Job{
		TenantID:      tenantID,
		ERPType:       errLog.ERPType,
		ObjectType:    errLog.ErrorType,
		Operation:     "retry_error",
		ReferenceType: "erp_error_log",
		ReferenceID:   &errLog.ID,
		Payload:       errLog.ErrorPayload,
		JobStatus:     domain.JobStatusQueued,
		Priority:      50,
		MaxRetries:    3,
	}
	return r.q(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.WithContext(ctx).Create(job).Error; err != nil {
			return err
		}
		return tx.WithContext(ctx).Model(&domain.ErrorLog{}).
			Where("tenant_id = ? AND id = ?", tenantID, errorID).
			Updates(map[string]any{"job_id": job.ID, "resolved": false}).Error
	})
}

func (r *repository) SavePayloadLog(ctx context.Context, log *domain.PayloadLog) error {
	return r.q(ctx).Create(log).Error
}

func (r *repository) UpsertImportedDocument(ctx context.Context, doc *domain.ImportedDocument) (bool, error) {
	prepareImportedDocument(doc)
	res := r.q(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "tenant_id"},
			{Name: "idempotency_key"},
		},
		DoNothing: true,
	}).Create(doc)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *repository) UpdateImportedDocumentStatus(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, status string, payload []byte, localObjectID *uuid.UUID) error {
	updates := map[string]any{"status": status, "updated_at": gorm.Expr("NOW()")}
	if len(payload) > 0 {
		updates["payload"] = payload
	}
	if localObjectID != nil {
		updates["local_object_id"] = *localObjectID
		updates["avolex_entity_id"] = *localObjectID
	}
	res := r.q(ctx).Model(&domain.ImportedDocument{}).Where("tenant_id = ? AND id = ?", tenantID, id).Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apperr.ErrNotFound("erp imported document")
	}
	return nil
}

func (r *repository) ListImportedDocuments(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.ImportedDocument, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var rows []domain.ImportedDocument
	err := r.q(ctx).Where("tenant_id = ?", tenantID).Order("created_at DESC").Limit(limit).Find(&rows).Error
	return rows, err
}

func (r *repository) ListImportedDocumentsByObject(ctx context.Context, tenantID uuid.UUID, objectType, direction string, limit int) ([]domain.ImportedDocument, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var rows []domain.ImportedDocument
	err := r.q(ctx).
		Where("tenant_id = ? AND external_object_type = ? AND direction = ?", tenantID, objectType, direction).
		Order("created_at DESC").
		Limit(limit).
		Find(&rows).Error
	return rows, err
}

func (r *repository) GetImportedDocumentByLocalObject(ctx context.Context, tenantID uuid.UUID, objectType, direction string, localObjectID uuid.UUID) (*domain.ImportedDocument, error) {
	var row domain.ImportedDocument
	err := r.q(ctx).
		Where("tenant_id = ? AND external_object_type = ? AND direction = ? AND local_object_id = ?", tenantID, objectType, direction, localObjectID).
		Order("created_at DESC").
		First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("erp sync document")
	}
	return &row, err
}

func (r *repository) GetImportedDocumentByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.ImportedDocument, error) {
	var row domain.ImportedDocument
	err := r.q(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("erp imported document")
	}
	return &row, err
}

func (r *repository) ImportPurchaseOrder(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, po adapter.PurchaseOrder) (*domain.ImportedDocument, bool, error) {
	payload := mustRepoJSON(po, map[string]any{})
	docNo := firstString(po.DocNo, po.DocEntry)
	if docNo == "" {
		return nil, false, apperr.ErrValidation("ERP purchase order is missing DocNum")
	}
	doc := &domain.ImportedDocument{
		TenantID:           tenantID,
		AdapterType:        erpType,
		ExternalObjectType: "purchase_order",
		ExternalDocEntry:   po.DocEntry,
		ExternalDocNo:      docNo,
		ExternalDocNum:     docNo,
		Direction:          "inbound",
		Status:             "ERPPurchaseOrderPulled",
		LocalObjectType:    "inbound_planning",
		AvolexEntityType:   "inbound_planning",
		Payload:            payload,
	}
	prepareImportedDocument(doc)

	imported := false
	err := r.q(ctx).Transaction(func(tx *gorm.DB) error {
		existing, err := r.findImportedDocumentByExternal(ctx, tx, tenantID, erpType, "purchase_order", doc.ExternalDocNo, "inbound")
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if existing != nil && existing.LocalObjectID != nil && existing.Status != "FAILED_MAPPING" {
			doc.ID = existing.ID
			doc.LocalObjectID = existing.LocalObjectID
			doc.Status = "ERPPurchaseOrderImported"
			return tx.WithContext(ctx).Model(&domain.ImportedDocument{}).
				Where("tenant_id = ? AND id = ?", tenantID, existing.ID).
				Updates(map[string]any{"payload": payload, "status": doc.Status, "updated_at": gorm.Expr("NOW()")}).Error
		}

		resolved, mapErr := r.resolvePurchaseOrderMapping(ctx, tx, tenantID, po)
		if mapErr != nil {
			failedField := mappingField(mapErr)
			doc.Status = "FAILED_MAPPING"
			doc.FailedField = failedField
			doc.ErrorCode = classifyERPError(mapErr)
			doc.Payload = mustRepoJSON(map[string]any{
				"purchase_order": po,
				"failed_field":   failedField,
				"error_code":     doc.ErrorCode,
				"error":          mapErr.Error(),
			}, map[string]any{})
			if existing != nil {
				doc.ID = existing.ID
				return tx.WithContext(ctx).Model(&domain.ImportedDocument{}).
					Where("tenant_id = ? AND id = ?", tenantID, existing.ID).
					Updates(map[string]any{"status": doc.Status, "payload": doc.Payload, "failed_field": doc.FailedField, "error_code": doc.ErrorCode, "updated_at": gorm.Expr("NOW()")}).Error
			}
			return tx.WithContext(ctx).Create(doc).Error
		}

		poID := uuid.New()
		inboundID := uuid.New()
		poNo := externalDocumentNo("PO-ERP", doc.ExternalDocNo)
		inboundNo := externalDocumentNo("IBD-ERP", doc.ExternalDocNo)
		ext := mustRepoJSON(map[string]any{
			"source":             "ERP",
			"adapter_type":       erpType,
			"external_doc_entry": po.DocEntry,
			"external_doc_no":    po.DocNo,
			"raw":                po.Raw,
		}, map[string]any{})
		expectedDate := po.ExpectedDate
		var expectedAt *time.Time
		if !expectedDate.IsZero() {
			expectedAt = &expectedDate
		}

		order := &omsdomain.PurchaseOrder{
			ID:                  poID,
			TenantID:            tenantID,
			WarehouseID:         &resolved.warehouseID,
			PONo:                poNo,
			SupplierID:          resolved.supplierID,
			SupplierCode:        po.SupplierCode,
			POStatus:            omsdomain.POStatusApproved,
			OrderDate:           time.Now().UTC(),
			ExpectedArrivalDate: expectedAt,
			SourceDocumentType:  "ERP_PURCHASE_ORDER",
			SourceDocumentNo:    doc.ExternalDocNo,
			ApprovalStatus:      omsdomain.ApprovalStatusApproved,
			ExtensionData:       ext,
		}
		inbound := &wmsdomain.InboundHeader{
			ID:              inboundID,
			TenantID:        tenantID,
			WarehouseID:     resolved.warehouseID,
			InboundNo:       inboundNo,
			InboundType:     wmsdomain.InboundTypePurchaseOrder,
			InboundStatus:   wmsdomain.InboundStatusOpen,
			SupplierID:      &resolved.supplierID,
			PurchaseOrderID: &poID,
			ArrivalDate:     expectedAt,
			ExtensionData:   ext,
		}
		for _, line := range resolved.lines {
			lineExt := mustRepoJSON(map[string]any{
				"external_line_no": line.externalLineNo,
				"base_line":        line.baseLine,
				"item_code":        line.itemCode,
				"uom":              line.uom,
			}, map[string]any{})
			order.Details = append(order.Details, omsdomain.PurchaseOrderDetail{
				ID:              uuid.New(),
				TenantID:        tenantID,
				PurchaseOrderID: poID,
				LineNo:          line.lineNo,
				ProductID:       line.productID,
				OrderedQty:      line.quantity,
				LineStatus:      omsdomain.LineStatusOpen,
				ExtensionData:   lineExt,
			})
			inbound.Details = append(inbound.Details, wmsdomain.InboundDetail{
				ID:              uuid.New(),
				TenantID:        tenantID,
				InboundHeaderID: inboundID,
				LineNo:          line.lineNo,
				ProductID:       line.productID,
				ExpectedQty:     line.quantity,
				ExtensionData:   lineExt,
			})
		}
		if err := tx.WithContext(ctx).Create(order).Error; err != nil {
			return err
		}
		if err := tx.WithContext(ctx).Create(inbound).Error; err != nil {
			return err
		}

		doc.Status = "ERPPurchaseOrderImported"
		doc.LocalObjectID = &inboundID
		doc.AvolexEntityID = &inboundID
		prepareImportedDocument(doc)
		if existing != nil {
			doc.ID = existing.ID
			if err := tx.WithContext(ctx).Model(&domain.ImportedDocument{}).
				Where("tenant_id = ? AND id = ?", tenantID, existing.ID).
				Updates(map[string]any{
					"status": doc.Status, "local_object_type": doc.LocalObjectType,
					"local_object_id": inboundID, "avolex_entity_type": doc.AvolexEntityType,
					"avolex_entity_id": inboundID, "idempotency_key": doc.IdempotencyKey,
					"failed_field": "", "error_code": "", "payload": payload, "updated_at": gorm.Expr("NOW()"),
				}).Error; err != nil {
				return err
			}
		} else if err := tx.WithContext(ctx).Create(doc).Error; err != nil {
			return err
		}
		imported = true

		return tx.WithContext(ctx).Create(&integrationdomain.IntegrationOutbox{
			ID:            uuid.New(),
			TenantID:      tenantID,
			AggregateType: "InboundHeader",
			AggregateID:   inboundID,
			EventType:     "AvolexInboundCreatedFromERPPO",
			EventPayload: mustRepoJSON(map[string]any{
				"tenant_id":         tenantID,
				"inbound_header_id": inboundID,
				"inbound_no":        inboundNo,
				"purchase_order_id": poID,
				"erp_doc_no":        po.DocNo,
				"erp_doc_entry":     po.DocEntry,
			}, map[string]any{}),
		}).Error
	})
	if err != nil {
		return nil, false, err
	}
	if doc.ID == uuid.Nil {
		current, err := r.findImportedDocumentByExternal(ctx, r.q(ctx), tenantID, erpType, "purchase_order", doc.ExternalDocNo, "inbound")
		if err != nil {
			return nil, false, err
		}
		doc = current
	}
	return doc, imported, nil
}

func (r *repository) ImportDeliveryOrder(ctx context.Context, tenantID uuid.UUID, erpType domain.ERPType, delivery adapter.DeliveryOrder) (*domain.ImportedDocument, bool, error) {
	payload := mustRepoJSON(delivery, map[string]any{})
	doc := &domain.ImportedDocument{
		TenantID:           tenantID,
		AdapterType:        erpType,
		ExternalObjectType: "delivery_order",
		ExternalDocEntry:   delivery.DocEntry,
		ExternalDocNo:      delivery.DocNo,
		ExternalDocNum:     delivery.DocNo,
		Direction:          "inbound",
		Status:             "ERPDeliveryOrderPulled",
		LocalObjectType:    "outbound_request",
		AvolexEntityType:   "outbound_request",
		Payload:            payload,
	}
	if strings.TrimSpace(delivery.DocNo) == "" {
		doc.ExternalDocNo = delivery.DocEntry
		doc.ExternalDocNum = delivery.DocEntry
	}
	if doc.ExternalDocNo == "" {
		return nil, false, apperr.ErrValidation("ERP delivery order is missing DocNum")
	}
	prepareImportedDocument(doc)

	var imported bool
	err := r.q(ctx).Transaction(func(tx *gorm.DB) error {
		existing, err := r.findImportedDocumentByExternal(ctx, tx, tenantID, erpType, "delivery_order", doc.ExternalDocNo, "inbound")
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if existing != nil && existing.LocalObjectID != nil && existing.Status != "FAILED_MAPPING" {
			doc.ID = existing.ID
			doc.LocalObjectID = existing.LocalObjectID
			doc.Status = "ERPDeliveryOrderImported"
			return tx.WithContext(ctx).Model(&domain.ImportedDocument{}).
				Where("tenant_id = ? AND id = ?", tenantID, existing.ID).
				Updates(map[string]any{"payload": payload, "status": doc.Status, "updated_at": gorm.Expr("NOW()")}).Error
		}

		resolved, mapErr := r.resolveDeliveryOrderMapping(ctx, tx, tenantID, delivery)
		if mapErr != nil {
			failedField := mappingField(mapErr)
			doc.Status = "FAILED_MAPPING"
			doc.FailedField = failedField
			doc.ErrorCode = classifyERPError(mapErr)
			doc.Payload = mustRepoJSON(map[string]any{
				"delivery_order": delivery,
				"failed_field":   failedField,
				"error_code":     doc.ErrorCode,
				"error":          mapErr.Error(),
			}, map[string]any{})
			if existing != nil {
				doc.ID = existing.ID
				return tx.WithContext(ctx).Model(&domain.ImportedDocument{}).
					Where("tenant_id = ? AND id = ?", tenantID, existing.ID).
					Updates(map[string]any{"status": doc.Status, "payload": doc.Payload, "failed_field": doc.FailedField, "error_code": doc.ErrorCode, "updated_at": gorm.Expr("NOW()")}).Error
			}
			return tx.WithContext(ctx).Create(doc).Error
		}

		salesOrderID := uuid.New()
		outboundID := uuid.New()
		orderNo := externalDocumentNo("SO-ERP", doc.ExternalDocNo)
		outboundNo := externalDocumentNo("OBD-ERP", doc.ExternalDocNo)
		ext := mustRepoJSON(map[string]any{
			"source":             "ERP",
			"adapter_type":       erpType,
			"external_doc_entry": delivery.DocEntry,
			"external_doc_no":    delivery.DocNo,
			"raw":                delivery.Raw,
		}, map[string]any{})

		orderType := omsdomain.OrderTypeSales
		var requestedShipDate *time.Time
		if !delivery.DeliveryDate.IsZero() {
			requestedShipDate = &delivery.DeliveryDate
		}
		order := &omsdomain.SalesOrder{
			ID:                 salesOrderID,
			TenantID:           tenantID,
			WarehouseID:        &resolved.warehouseID,
			OrderNo:            orderNo,
			CustomerID:         resolved.customerID,
			CustomerCode:       delivery.CustomerCode,
			OrderStatus:        omsdomain.OrderStatusApproved,
			OrderDate:          time.Now().UTC(),
			RequestedShipDate:  requestedShipDate,
			PriorityLevel:      omsdomain.PriorityNormal,
			ApprovalStatus:     omsdomain.ApprovalStatusApproved,
			OrderType:          &orderType,
			SourceDocumentType: "ERP_DELIVERY_ORDER",
			SourceDocumentNo:   doc.ExternalDocNo,
			ExtensionData:      ext,
		}
		for _, line := range resolved.lines {
			snapshot := mustRepoJSON(map[string]any{"sku_code": line.itemCode, "uom": line.uom}, map[string]any{})
			order.Details = append(order.Details, omsdomain.SalesOrderDetail{
				ID:              line.salesOrderDetailID,
				TenantID:        tenantID,
				SalesOrderID:    salesOrderID,
				LineNo:          line.lineNo,
				ProductID:       line.productID,
				OrderedQty:      line.quantity,
				LineStatus:      omsdomain.LineStatusOpen,
				ProductSnapshot: snapshot,
				ExtensionData:   mustRepoJSON(map[string]any{"external_line_no": line.externalLineNo, "base_line": line.baseLine}, map[string]any{}),
			})
		}
		if err := tx.WithContext(ctx).Create(order).Error; err != nil {
			return err
		}

		refNo := doc.ExternalDocNo
		header := &wmsdomain.OutboundHeader{
			ID:             outboundID,
			TenantID:       tenantID,
			WarehouseID:    resolved.warehouseID,
			OutboundNo:     outboundNo,
			OutboundType:   wmsdomain.OutboundTypeSalesOrder,
			OutboundStatus: wmsdomain.OutboundStatusConfirmed,
			Priority:       3,
			CustomerID:     &resolved.customerID,
			SalesOrderID:   &salesOrderID,
			ApprovalStatus: wmsdomain.OutboundApprovalApproved,
			ReferenceNo:    &refNo,
			ShipmentDate:   order.RequestedShipDate,
			ExtensionData:  ext,
		}
		for _, line := range resolved.lines {
			sodID := line.salesOrderDetailID
			header.Details = append(header.Details, wmsdomain.OutboundDetail{
				ID:                 uuid.New(),
				TenantID:           tenantID,
				OutboundHeaderID:   outboundID,
				LineNo:             line.lineNo,
				ProductID:          line.productID,
				SalesOrderDetailID: &sodID,
				OrderedQty:         line.quantity,
				LineStatus:         wmsdomain.OutboundLineOpen,
				ExtensionData:      mustRepoJSON(map[string]any{"external_line_no": line.externalLineNo, "base_line": line.baseLine}, map[string]any{}),
			})
		}
		if err := tx.WithContext(ctx).Create(header).Error; err != nil {
			return err
		}

		doc.Status = "AvolexOutboundCreatedFromERPDO"
		doc.LocalObjectID = &outboundID
		doc.AvolexEntityID = &outboundID
		prepareImportedDocument(doc)
		imported = existing == nil || existing.LocalObjectID == nil
		if existing != nil {
			doc.ID = existing.ID
			if err := tx.WithContext(ctx).Model(&domain.ImportedDocument{}).
				Where("tenant_id = ? AND id = ?", tenantID, existing.ID).
				Updates(map[string]any{
					"status": doc.Status, "local_object_type": doc.LocalObjectType,
					"local_object_id": outboundID, "avolex_entity_type": doc.AvolexEntityType,
					"avolex_entity_id": outboundID, "idempotency_key": doc.IdempotencyKey,
					"failed_field": "", "error_code": "", "payload": payload, "updated_at": gorm.Expr("NOW()"),
				}).Error; err != nil {
				return err
			}
		} else if err := tx.WithContext(ctx).Create(doc).Error; err != nil {
			return err
		}

		return tx.WithContext(ctx).Create(&integrationdomain.IntegrationOutbox{
			ID:            uuid.New(),
			TenantID:      tenantID,
			AggregateType: "OutboundHeader",
			AggregateID:   outboundID,
			EventType:     "AvolexOutboundCreatedFromERPDO",
			EventPayload: mustRepoJSON(map[string]any{
				"tenant_id":          tenantID,
				"outbound_header_id": outboundID,
				"outbound_no":        outboundNo,
				"sales_order_id":     salesOrderID,
				"erp_doc_no":         delivery.DocNo,
				"erp_doc_entry":      delivery.DocEntry,
			}, map[string]any{}),
		}).Error
	})
	if err != nil {
		return nil, false, err
	}
	if doc.ID == uuid.Nil {
		current, err := r.findImportedDocumentByExternal(ctx, r.q(ctx), tenantID, erpType, "delivery_order", doc.ExternalDocNo, "inbound")
		if err != nil {
			return nil, false, err
		}
		doc = current
	}
	return doc, imported, nil
}

func (r *repository) BuildGoodsReceiptFromReceiving(ctx context.Context, tenantID, receivingID uuid.UUID) (*adapter.GoodsReceipt, uuid.UUID, error) {
	var receiving wmsdomain.Receiving
	if err := r.q(ctx).
		Preload("Details").
		Preload("InboundHeader").
		Preload("InboundHeader.Details").
		Where("tenant_id = ? AND id = ?", tenantID, receivingID).
		First(&receiving).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, uuid.Nil, apperr.ErrNotFound("receiving document")
		}
		return nil, uuid.Nil, err
	}
	if !receiving.IsCompleted() {
		return nil, uuid.Nil, apperr.ErrConflict("goods receipt can only be posted after receiving is completed")
	}
	if receiving.InboundHeader == nil {
		return nil, uuid.Nil, apperr.ErrConflict("receiving inbound reference is missing")
	}

	poNo, poDocEntry, poLineByProduct, err := r.purchaseOrderReference(ctx, tenantID, receiving.InboundHeader.PurchaseOrderID)
	if err != nil {
		return nil, uuid.Nil, err
	}
	warehouseCode, err := r.warehouseCode(ctx, tenantID, receiving.WarehouseID)
	if err != nil {
		return nil, uuid.Nil, err
	}
	productInfo, err := r.productInfo(ctx, tenantID, receiving.Details)
	if err != nil {
		return nil, uuid.Nil, err
	}

	linesByProduct := map[uuid.UUID]*adapter.DocumentLine{}
	for _, detail := range receiving.Details {
		acceptedQty := detail.ReceivedQty - detail.DamagedQty - detail.RejectedQty
		if acceptedQty <= 0 {
			continue
		}
		info := productInfo[detail.ProductID]
		line := linesByProduct[detail.ProductID]
		if line == nil {
			poLineNo := poLineByProduct[detail.ProductID]
			lineNo := poLineNo
			if lineNo == 0 {
				lineNo = len(linesByProduct) + 1
			}
			line = &adapter.DocumentLine{
				LineNo:        lineNo,
				BaseLine:      poLineNo,
				ItemCode:      info.skuCode,
				WarehouseCode: warehouseCode,
				UOM:           info.uom,
			}
			linesByProduct[detail.ProductID] = line
		}
		line.Quantity += acceptedQty
		if detail.BatchNo != "" {
			line.BatchNumbers = append(line.BatchNumbers, detail.BatchNo)
		}
		if detail.SerialNo != "" {
			line.SerialNumbers = append(line.SerialNumbers, detail.SerialNo)
		}
	}
	lines := make([]adapter.DocumentLine, 0, len(linesByProduct))
	for _, line := range linesByProduct {
		lines = append(lines, *line)
	}
	if len(lines) == 0 {
		return nil, uuid.Nil, apperr.ErrBadRequest("no accepted receiving quantity is available for ERP goods receipt")
	}
	postingDate := time.Now().UTC()
	if receiving.ReceivedAt != nil {
		postingDate = *receiving.ReceivedAt
	}
	return &adapter.GoodsReceipt{
		ExternalDocEntry: poDocEntry,
		ExternalDocNo:    poNo,
		ReceiptNo:        receiving.ReceivingNo,
		PostingDate:      postingDate,
		Lines:            lines,
		Reference:        receiving.ID.String(),
	}, receiving.WarehouseID, nil
}

func (r *repository) BuildProofOfDeliveryFromShipment(ctx context.Context, tenantID, shipmentID uuid.UUID) (*adapter.ProofOfDelivery, uuid.UUID, error) {
	var shipment wmsdomain.WmsShipment
	if err := r.q(ctx).
		Preload("Details").
		Where("tenant_id = ? AND id = ?", tenantID, shipmentID).
		First(&shipment).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, uuid.Nil, apperr.ErrNotFound("shipment")
		}
		return nil, uuid.Nil, err
	}
	if shipment.DeliveredAt == nil && shipment.DeliveryFailedAt == nil {
		return nil, uuid.Nil, apperr.ErrConflict("POD can only be posted after delivery confirmation or delivery failure")
	}

	var outbound wmsdomain.OutboundHeader
	if err := r.q(ctx).
		Preload("Details").
		Where("tenant_id = ? AND id = ?", tenantID, shipment.OutboundHeaderID).
		First(&outbound).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, uuid.Nil, apperr.ErrNotFound("outbound")
		}
		return nil, uuid.Nil, err
	}
	if outbound.WarehouseID != shipment.WarehouseID {
		return nil, uuid.Nil, apperr.ErrConflict("shipment warehouse does not match outbound warehouse")
	}

	externalDocNo, externalDocEntry := deliveryOrderReference(outbound.ExtensionData, outbound.ReferenceNo)
	if externalDocNo == "" && outbound.SalesOrderID != nil {
		soNo, soEntry, err := r.salesOrderDeliveryReference(ctx, tenantID, *outbound.SalesOrderID)
		if err != nil {
			return nil, uuid.Nil, err
		}
		externalDocNo = soNo
		externalDocEntry = soEntry
	}
	if externalDocNo == "" {
		return nil, uuid.Nil, apperr.ErrConflict("ERP delivery order reference is missing for shipment")
	}

	warehouseCode, err := r.warehouseCode(ctx, tenantID, shipment.WarehouseID)
	if err != nil {
		return nil, uuid.Nil, err
	}
	productInfo, err := r.productInfoForShipment(ctx, tenantID, outbound.Details)
	if err != nil {
		return nil, uuid.Nil, err
	}
	outboundDetailByID := map[uuid.UUID]wmsdomain.OutboundDetail{}
	for _, detail := range outbound.Details {
		outboundDetailByID[detail.ID] = detail
	}

	lines := make([]adapter.DocumentLine, 0, len(shipment.Details))
	for i, detail := range shipment.Details {
		if detail.ShippedQty <= 0 {
			continue
		}
		outboundDetail, ok := outboundDetailByID[detail.OutboundDetailID]
		if !ok {
			return nil, uuid.Nil, apperr.ErrConflict("shipment line does not map to outbound detail")
		}
		info := productInfo[outboundDetail.ProductID]
		lineNo, baseLine := outboundLineReference(outboundDetail.ExtensionData, outboundDetail.LineNo)
		if lineNo == 0 {
			lineNo = i + 1
		}
		line := adapter.DocumentLine{
			LineNo:        lineNo,
			BaseLine:      baseLine,
			ItemCode:      info.skuCode,
			WarehouseCode: warehouseCode,
			Quantity:      detail.ShippedQty,
			UOM:           info.uom,
		}
		if outboundDetail.BatchNo != "" {
			line.BatchNumbers = []string{outboundDetail.BatchNo}
		}
		if outboundDetail.SerialNo != "" {
			line.SerialNumbers = []string{outboundDetail.SerialNo}
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		return nil, uuid.Nil, apperr.ErrBadRequest("no delivered shipment quantity is available for ERP POD")
	}

	deliveredAt := time.Now().UTC()
	status := "DELIVERED"
	var exceptions []string
	if shipment.DeliveredAt != nil {
		deliveredAt = *shipment.DeliveredAt
	}
	if shipment.DeliveryFailedAt != nil {
		deliveredAt = *shipment.DeliveryFailedAt
		status = "FAILED_DELIVERY"
		if shipment.DeliveryFailureReason != "" {
			exceptions = append(exceptions, shipment.DeliveryFailureReason)
		}
	}
	podNo := shipment.PODReference
	if podNo == "" {
		podNo = "POD-" + shipment.ShipmentNo
	}
	return &adapter.ProofOfDelivery{
		ExternalDocEntry:  externalDocEntry,
		ExternalDocNo:     externalDocNo,
		PODNo:             podNo,
		ShipmentNo:        shipment.ShipmentNo,
		DeliveredAt:       deliveredAt,
		RecipientName:     shipment.ReceiverName,
		Status:            status,
		DeliveryNotes:     shipment.DeliveryNotes,
		AttachmentRef:     shipment.PODReference,
		Exceptions:        exceptions,
		DeliveredLines:    lines,
		AvolexShipmentRef: shipment.ID.String(),
	}, shipment.WarehouseID, nil
}

type resolvedDeliveryOrder struct {
	customerID  uuid.UUID
	warehouseID uuid.UUID
	lines       []resolvedDeliveryOrderLine
}

type resolvedPurchaseOrder struct {
	supplierID  uuid.UUID
	warehouseID uuid.UUID
	lines       []resolvedPurchaseOrderLine
}

type resolvedPurchaseOrderLine struct {
	lineNo         int
	externalLineNo int
	baseLine       int
	productID      uuid.UUID
	itemCode       string
	uom            string
	quantity       float64
}

type resolvedDeliveryOrderLine struct {
	lineNo             int
	externalLineNo     int
	baseLine           int
	productID          uuid.UUID
	salesOrderDetailID uuid.UUID
	itemCode           string
	uom                string
	quantity           float64
}

func (r *repository) resolvePurchaseOrderMapping(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, po adapter.PurchaseOrder) (*resolvedPurchaseOrder, error) {
	if strings.TrimSpace(po.SupplierCode) == "" {
		return nil, apperr.ErrValidation("FAILED_MAPPING: supplier_code is required")
	}
	var supplier struct{ ID uuid.UUID }
	if err := tx.WithContext(ctx).Table("master.ms_suppliers").
		Select("id").
		Where("tenant_id = ? AND supplier_code = ? AND is_active = TRUE", tenantID, strings.TrimSpace(po.SupplierCode)).
		First(&supplier).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrValidation("FAILED_MAPPING: supplier_code " + po.SupplierCode + " is not mapped")
		}
		return nil, err
	}
	if len(po.Lines) == 0 {
		return nil, apperr.ErrValidation("FAILED_VALIDATION: purchase order has no lines")
	}

	warehouseCode := strings.TrimSpace(po.Lines[0].WarehouseCode)
	if warehouseCode == "" {
		return nil, apperr.ErrValidation("FAILED_MAPPING: warehouse_code is required")
	}
	var warehouse struct{ ID uuid.UUID }
	if err := tx.WithContext(ctx).Table("shared.shared_warehouses").
		Select("id").
		Where("tenant_id = ? AND warehouse_code = ? AND is_active = TRUE", tenantID, warehouseCode).
		First(&warehouse).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrValidation("FAILED_MAPPING: warehouse_code " + warehouseCode + " is not mapped")
		}
		return nil, err
	}

	resolved := &resolvedPurchaseOrder{supplierID: supplier.ID, warehouseID: warehouse.ID}
	for i, line := range po.Lines {
		if line.Quantity <= 0 {
			return nil, apperr.ErrValidation(fmt.Sprintf("FAILED_VALIDATION: line %d quantity must be greater than zero", line.LineNo))
		}
		if strings.TrimSpace(line.ItemCode) == "" {
			return nil, apperr.ErrValidation(fmt.Sprintf("FAILED_MAPPING: line %d item_code is required", line.LineNo))
		}
		if strings.TrimSpace(line.WarehouseCode) != "" && strings.TrimSpace(line.WarehouseCode) != warehouseCode {
			return nil, apperr.ErrValidation(fmt.Sprintf("FAILED_MAPPING: line %d uses a different warehouse_code", line.LineNo))
		}
		var product struct {
			ID      uuid.UUID
			SKUCode string
			UOM     string
		}
		if err := tx.WithContext(ctx).Table("master.ms_products").
			Select("id, sku_code, uom").
			Where("tenant_id = ? AND sku_code = ? AND is_active = TRUE", tenantID, strings.TrimSpace(line.ItemCode)).
			First(&product).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, apperr.ErrValidation(fmt.Sprintf("FAILED_MAPPING: line %d item_code %s is not mapped", line.LineNo, line.ItemCode))
			}
			return nil, err
		}
		lineNo := line.LineNo
		if lineNo == 0 {
			lineNo = i + 1
		}
		resolved.lines = append(resolved.lines, resolvedPurchaseOrderLine{
			lineNo:         lineNo,
			externalLineNo: line.LineNo,
			baseLine:       line.BaseLine,
			productID:      product.ID,
			itemCode:       product.SKUCode,
			uom:            firstString(line.UOM, product.UOM),
			quantity:       line.Quantity,
		})
	}
	return resolved, nil
}

func (r *repository) resolveDeliveryOrderMapping(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, delivery adapter.DeliveryOrder) (*resolvedDeliveryOrder, error) {
	if strings.TrimSpace(delivery.CustomerCode) == "" {
		return nil, apperr.ErrValidation("FAILED_MAPPING: customer_code is required")
	}
	var customer struct{ ID uuid.UUID }
	if err := tx.WithContext(ctx).Table("master.ms_customers").
		Select("id").
		Where("tenant_id = ? AND customer_code = ? AND is_active = TRUE", tenantID, strings.TrimSpace(delivery.CustomerCode)).
		First(&customer).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrValidation("FAILED_MAPPING: customer_code " + delivery.CustomerCode + " is not mapped")
		}
		return nil, err
	}
	if len(delivery.Lines) == 0 {
		return nil, apperr.ErrValidation("FAILED_VALIDATION: delivery order has no lines")
	}

	warehouseCode := strings.TrimSpace(delivery.Lines[0].WarehouseCode)
	if warehouseCode == "" {
		return nil, apperr.ErrValidation("FAILED_MAPPING: warehouse_code is required")
	}
	var warehouse struct{ ID uuid.UUID }
	if err := tx.WithContext(ctx).Table("shared.shared_warehouses").
		Select("id").
		Where("tenant_id = ? AND warehouse_code = ? AND is_active = TRUE", tenantID, warehouseCode).
		First(&warehouse).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrValidation("FAILED_MAPPING: warehouse_code " + warehouseCode + " is not mapped")
		}
		return nil, err
	}

	resolved := &resolvedDeliveryOrder{customerID: customer.ID, warehouseID: warehouse.ID}
	for i, line := range delivery.Lines {
		if line.Quantity <= 0 {
			return nil, apperr.ErrValidation(fmt.Sprintf("FAILED_VALIDATION: line %d quantity must be greater than zero", line.LineNo))
		}
		if strings.TrimSpace(line.ItemCode) == "" {
			return nil, apperr.ErrValidation(fmt.Sprintf("FAILED_MAPPING: line %d item_code is required", line.LineNo))
		}
		if strings.TrimSpace(line.WarehouseCode) != "" && strings.TrimSpace(line.WarehouseCode) != warehouseCode {
			return nil, apperr.ErrValidation(fmt.Sprintf("FAILED_MAPPING: line %d uses a different warehouse_code", line.LineNo))
		}
		var product struct {
			ID      uuid.UUID
			SKUCode string
			UOM     string
		}
		if err := tx.WithContext(ctx).Table("master.ms_products").
			Select("id, sku_code, uom").
			Where("tenant_id = ? AND sku_code = ? AND is_active = TRUE", tenantID, strings.TrimSpace(line.ItemCode)).
			First(&product).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, apperr.ErrValidation(fmt.Sprintf("FAILED_MAPPING: line %d item_code %s is not mapped", line.LineNo, line.ItemCode))
			}
			return nil, err
		}
		lineNo := line.LineNo
		if lineNo == 0 {
			lineNo = i + 1
		}
		resolved.lines = append(resolved.lines, resolvedDeliveryOrderLine{
			lineNo:             lineNo,
			externalLineNo:     line.LineNo,
			baseLine:           line.BaseLine,
			productID:          product.ID,
			salesOrderDetailID: uuid.New(),
			itemCode:           product.SKUCode,
			uom:                firstString(line.UOM, product.UOM),
			quantity:           line.Quantity,
		})
	}
	return resolved, nil
}

func (r *repository) findImportedDocumentByExternal(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, erpType domain.ERPType, objectType, docNo, direction string) (*domain.ImportedDocument, error) {
	var row domain.ImportedDocument
	err := tx.WithContext(ctx).
		Where("tenant_id = ? AND adapter_type = ? AND external_object_type = ? AND direction = ? AND (external_doc_no = ? OR external_doc_num = ?)", tenantID, erpType, objectType, direction, docNo, docNo).
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func prepareImportedDocument(doc *domain.ImportedDocument) {
	if doc == nil {
		return
	}
	if strings.TrimSpace(doc.ExternalDocNo) == "" {
		doc.ExternalDocNo = strings.TrimSpace(firstString(doc.ExternalDocNum, doc.ExternalDocEntry))
	}
	if strings.TrimSpace(doc.ExternalDocNum) == "" {
		doc.ExternalDocNum = doc.ExternalDocNo
	}
	if strings.TrimSpace(doc.AvolexEntityType) == "" {
		doc.AvolexEntityType = doc.LocalObjectType
	}
	if doc.AvolexEntityID == nil && doc.LocalObjectID != nil {
		doc.AvolexEntityID = doc.LocalObjectID
	}
	if strings.TrimSpace(doc.IdempotencyKey) != "" {
		return
	}
	line := "HEADER"
	if doc.ExternalLineNum != nil {
		line = fmt.Sprint(*doc.ExternalLineNum)
	}
	localID := "-"
	if doc.LocalObjectID != nil {
		localID = doc.LocalObjectID.String()
	} else if doc.AvolexEntityID != nil {
		localID = doc.AvolexEntityID.String()
	}
	doc.IdempotencyKey = strings.Join([]string{
		doc.TenantID.String(),
		string(doc.AdapterType),
		doc.ExternalObjectType,
		firstString(doc.ExternalDocEntry, "-"),
		firstString(doc.ExternalDocNum, doc.ExternalDocNo, "-"),
		line,
		firstString(doc.LocalObjectType, doc.AvolexEntityType, "-"),
		localID,
		doc.Direction,
	}, "|")
}

func classifyERPError(err error) string {
	msg := strings.ToUpper(err.Error())
	for _, code := range []string{"FAILED_MAPPING", "FAILED_VALIDATION", "AUTH_FAILED", "CONNECTION_FAILED", "DUPLICATE_DOCUMENT", "ERP_REJECTED", "TIMEOUT", "PARTIAL_SUCCESS"} {
		if strings.Contains(msg, code) {
			return code
		}
	}
	if strings.Contains(msg, "MAPPING") || strings.Contains(msg, "NOT MAPPED") {
		return "FAILED_MAPPING"
	}
	if strings.Contains(msg, "VALIDATION") || strings.Contains(msg, "REQUIRED") {
		return "FAILED_VALIDATION"
	}
	if strings.Contains(msg, "AUTH") {
		return "AUTH_FAILED"
	}
	if strings.Contains(msg, "TIMEOUT") {
		return "TIMEOUT"
	}
	if strings.Contains(msg, "DUPLICATE") {
		return "DUPLICATE_DOCUMENT"
	}
	return "ERP_REJECTED"
}

func (r *repository) raiseERPAlert(ctx context.Context, tx *gorm.DB, log *domain.ErrorLog) error {
	alertType, severity, ok := erpAlertForError(log.ErrorType)
	if !ok {
		return nil
	}
	payload := defaultJSON(log.ErrorPayload)
	dedupeKey := fmt.Sprintf("%s:%s:%s", alertType, log.ERPType, log.ErrorMessage)
	entityID := log.ID.String()
	if log.JobID != nil {
		entityID = log.JobID.String()
	}
	return tx.WithContext(ctx).Exec(`
INSERT INTO projection.alerts (
	id, tenant_id, warehouse_id, alert_type, severity,
	entity_type, entity_id, dedupe_key, title, description, metadata,
	status, created_at, updated_at, last_triggered_at, occurrence_count
) VALUES (
	gen_random_uuid(), ?, NULL, ?, ?,
	'ERPIntegration', ?, ?, ?, ?, ?::jsonb,
	'OPEN', NOW(), NOW(), NOW(), 1
)
ON CONFLICT (tenant_id, COALESCE(warehouse_id, '00000000-0000-0000-0000-000000000000'::uuid), dedupe_key)
WHERE status IN ('OPEN', 'ACKNOWLEDGED')
DO UPDATE SET
	severity = EXCLUDED.severity,
	title = EXCLUDED.title,
	description = EXCLUDED.description,
	metadata = EXCLUDED.metadata,
	updated_at = NOW(),
	last_triggered_at = NOW(),
	occurrence_count = projection.alerts.occurrence_count + 1
`,
		log.TenantID,
		alertType,
		severity,
		entityID,
		dedupeKey,
		erpAlertTitle(alertType),
		firstString(log.ErrorMessage, string(alertType)),
		string(payload),
	).Error
}

func erpAlertForError(errorType string) (string, string, bool) {
	switch strings.ToUpper(strings.TrimSpace(errorType)) {
	case "ERP_PO_IMPORT_FAILED":
		return "ERP_PO_IMPORT_FAILED", "HIGH", true
	case "ERP_DO_IMPORT_FAILED":
		return "ERP_DO_IMPORT_FAILED", "HIGH", true
	case "ERP_GR_POST_FAILED":
		return "ERP_GR_POST_FAILED", "HIGH", true
	case "ERP_POD_POST_FAILED":
		return "ERP_POD_POST_FAILED", "HIGH", true
	case "ERP_MAPPING_FAILED":
		return "ERP_MAPPING_FAILED", "HIGH", true
	case "ERP_DUPLICATE_BLOCKED":
		return "ERP_DUPLICATE_BLOCKED", "WARNING", true
	case "ERP_RETRY_LIMIT_EXCEEDED":
		return "ERP_RETRY_LIMIT_EXCEEDED", "CRITICAL", true
	default:
		return "", "", false
	}
}

func erpAlertTitle(alertType string) string {
	switch alertType {
	case "ERP_PO_IMPORT_FAILED":
		return "ERP purchase order import failed"
	case "ERP_DO_IMPORT_FAILED":
		return "ERP delivery order import failed"
	case "ERP_GR_POST_FAILED":
		return "ERP goods receipt posting failed"
	case "ERP_POD_POST_FAILED":
		return "ERP POD posting failed"
	case "ERP_MAPPING_FAILED":
		return "ERP mapping failed"
	case "ERP_DUPLICATE_BLOCKED":
		return "ERP duplicate document blocked"
	case "ERP_RETRY_LIMIT_EXCEEDED":
		return "ERP retry limit exceeded"
	default:
		return "ERP sync alert"
	}
}

func defaultJSON(raw []byte) []byte {
	if len(raw) == 0 {
		return []byte("{}")
	}
	return raw
}

func mustRepoJSON(v any, fallback any) []byte {
	out, err := json.Marshal(v)
	if err != nil || len(out) == 0 || string(out) == "null" {
		out, _ = json.Marshal(fallback)
	}
	return out
}

func externalDocumentNo(prefix, docNo string) string {
	clean := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			return r
		case r == '-', r == '_':
			return r
		default:
			return '-'
		}
	}, strings.TrimSpace(docNo))
	if clean == "" {
		clean = uuid.NewString()[:8]
	}
	maxDocLen := 50 - len(prefix) - 1
	if len(clean) > maxDocLen {
		clean = clean[len(clean)-maxDocLen:]
	}
	return prefix + "-" + clean
}

func firstString(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func mappingField(err error) string {
	msg := err.Error()
	for _, field := range []string{"supplier_code", "customer_code", "warehouse_code", "item_code", "quantity"} {
		if strings.Contains(msg, field) {
			return field
		}
	}
	return "document"
}

type productProjection struct {
	skuCode string
	uom     string
}

func (r *repository) purchaseOrderReference(ctx context.Context, tenantID uuid.UUID, poID *uuid.UUID) (string, string, map[uuid.UUID]int, error) {
	if poID == nil {
		return "", "", nil, apperr.ErrConflict("receiving is not linked to a purchase order")
	}
	type poHeader struct {
		PONo             string
		SourceDocumentNo string
		ExtensionData    []byte
	}
	var header poHeader
	if err := r.q(ctx).Table("oms.oms_purchase_orders").
		Select("po_no, source_document_no, extension_data").
		Where("tenant_id = ? AND id = ?", tenantID, *poID).
		First(&header).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", "", nil, apperr.ErrNotFound("purchase order")
		}
		return "", "", nil, err
	}
	type poLine struct {
		ProductID uuid.UUID
		LineNo    int
	}
	var lines []poLine
	if err := r.q(ctx).Table("oms.oms_purchase_order_details").
		Select("product_id, line_no").
		Where("tenant_id = ? AND purchase_order_id = ?", tenantID, *poID).
		Find(&lines).Error; err != nil {
		return "", "", nil, err
	}
	lineByProduct := map[uuid.UUID]int{}
	for _, line := range lines {
		lineByProduct[line.ProductID] = line.LineNo
	}
	docNo := header.SourceDocumentNo
	if docNo == "" {
		docNo = header.PONo
	}
	docEntry := ""
	if len(header.ExtensionData) > 0 {
		var ext map[string]any
		if err := json.Unmarshal(header.ExtensionData, &ext); err == nil {
			docEntry = fmt.Sprint(firstNonEmpty(ext["external_doc_entry"], ext["doc_entry"], ext["base_entry"]))
		}
	}
	return docNo, docEntry, lineByProduct, nil
}

func (r *repository) warehouseCode(ctx context.Context, tenantID, warehouseID uuid.UUID) (string, error) {
	var row struct{ WarehouseCode string }
	err := r.q(ctx).Table("shared.shared_warehouses").
		Select("warehouse_code").
		Where("tenant_id = ? AND id = ?", tenantID, warehouseID).
		First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", apperr.ErrNotFound("warehouse")
	}
	return row.WarehouseCode, err
}

func (r *repository) productInfo(ctx context.Context, tenantID uuid.UUID, details []wmsdomain.ReceivingDetail) (map[uuid.UUID]productProjection, error) {
	ids := make([]uuid.UUID, 0, len(details))
	seen := map[uuid.UUID]bool{}
	for _, detail := range details {
		if !seen[detail.ProductID] {
			ids = append(ids, detail.ProductID)
			seen[detail.ProductID] = true
		}
	}
	var rows []struct {
		ID      uuid.UUID
		SKUCode string
		UOM     string
	}
	if err := r.q(ctx).Table("master.ms_products").
		Select("id, sku_code, uom").
		Where("tenant_id = ? AND id IN ?", tenantID, ids).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	out := map[uuid.UUID]productProjection{}
	for _, row := range rows {
		out[row.ID] = productProjection{skuCode: row.SKUCode, uom: row.UOM}
	}
	for _, id := range ids {
		if out[id].skuCode == "" {
			return nil, apperr.ErrConflict("ERP mapping failed: product SKU is missing")
		}
	}
	return out, nil
}

func (r *repository) productInfoForShipment(ctx context.Context, tenantID uuid.UUID, details []wmsdomain.OutboundDetail) (map[uuid.UUID]productProjection, error) {
	ids := make([]uuid.UUID, 0, len(details))
	seen := map[uuid.UUID]bool{}
	for _, detail := range details {
		if !seen[detail.ProductID] {
			ids = append(ids, detail.ProductID)
			seen[detail.ProductID] = true
		}
	}
	var rows []struct {
		ID      uuid.UUID
		SKUCode string
		UOM     string
	}
	if err := r.q(ctx).Table("master.ms_products").
		Select("id, sku_code, uom").
		Where("tenant_id = ? AND id IN ?", tenantID, ids).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	out := map[uuid.UUID]productProjection{}
	for _, row := range rows {
		out[row.ID] = productProjection{skuCode: row.SKUCode, uom: row.UOM}
	}
	for _, id := range ids {
		if out[id].skuCode == "" {
			return nil, apperr.ErrConflict("ERP mapping failed: product SKU is missing")
		}
	}
	return out, nil
}

func (r *repository) salesOrderDeliveryReference(ctx context.Context, tenantID, salesOrderID uuid.UUID) (string, string, error) {
	var row struct {
		OrderNo          string
		SourceDocumentNo string
		ExtensionData    []byte
	}
	if err := r.q(ctx).Table("oms.oms_sales_orders").
		Select("order_no, source_document_no, extension_data").
		Where("tenant_id = ? AND id = ?", tenantID, salesOrderID).
		First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", "", apperr.ErrNotFound("sales order")
		}
		return "", "", err
	}
	docNo, docEntry := deliveryOrderReference(row.ExtensionData, &row.SourceDocumentNo)
	if docNo == "" {
		docNo = row.OrderNo
	}
	return docNo, docEntry, nil
}

func deliveryOrderReference(extension []byte, referenceNo *string) (string, string) {
	docNo := ""
	if referenceNo != nil {
		docNo = strings.TrimSpace(*referenceNo)
	}
	docEntry := ""
	if len(extension) > 0 {
		var ext map[string]any
		if err := json.Unmarshal(extension, &ext); err == nil {
			docNo = strings.TrimSpace(fmt.Sprint(firstNonEmpty(ext["external_doc_no"], ext["doc_no"], ext["doc_num"], docNo)))
			docEntry = strings.TrimSpace(fmt.Sprint(firstNonEmpty(ext["external_doc_entry"], ext["doc_entry"], ext["base_entry"])))
		}
	}
	return docNo, docEntry
}

func outboundLineReference(extension []byte, fallbackLineNo int) (int, int) {
	lineNo := fallbackLineNo
	baseLine := 0
	if len(extension) == 0 {
		return lineNo, baseLine
	}
	var ext map[string]any
	if err := json.Unmarshal(extension, &ext); err != nil {
		return lineNo, baseLine
	}
	lineNo = intFromAny(firstNonEmpty(ext["external_line_no"], ext["line_no"], lineNo))
	baseLine = intFromAny(firstNonEmpty(ext["base_line"], ext["BaseLine"]))
	return lineNo, baseLine
}

func intFromAny(value any) int {
	switch v := value.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case json.Number:
		i, _ := v.Int64()
		return int(i)
	case string:
		var out int
		_, _ = fmt.Sscan(v, &out)
		return out
	default:
		return 0
	}
}

func firstNonEmpty(values ...any) any {
	for _, value := range values {
		if fmt.Sprint(value) != "" && fmt.Sprint(value) != "<nil>" {
			return value
		}
	}
	return ""
}
