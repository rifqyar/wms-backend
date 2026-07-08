package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/document/domain"
	"github.com/rifqyar/wms-backend/internal/document/renderer"
	"github.com/rifqyar/wms-backend/internal/document/repository"
	"github.com/rifqyar/wms-backend/internal/document/storage"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/pagination"
)

type DocumentService struct {
	repo     *repository.Repository
	storage  storage.Storage
	renderer *renderer.PDFRenderer
	outbox   outboxSaver
	log      *zap.Logger
	jobs     chan documentJob
}

type outboxSaver interface {
	Save(context.Context, *int_domain.IntegrationOutbox) error
}

type documentJob struct {
	Request    domain.GenerateDocumentRequest
	DocumentID uuid.UUID
	JobID      uuid.UUID
	DocumentNo string
}

func NewDocumentService(repo *repository.Repository, store storage.Storage, renderer *renderer.PDFRenderer, outbox outboxSaver, log *zap.Logger) *DocumentService {
	return &DocumentService{
		repo:     repo,
		storage:  store,
		renderer: renderer,
		outbox:   outbox,
		log:      log,
		jobs:     make(chan documentJob, 100),
	}
}

func (s *DocumentService) Run(ctx context.Context) {
	s.log.Info("document generation worker started")
	for {
		select {
		case <-ctx.Done():
			s.log.Info("document generation worker stopping")
			return
		case job := <-s.jobs:
			s.process(ctx, job)
		}
	}
}

func (s *DocumentService) Generate(ctx context.Context, req domain.GenerateDocumentRequest) (domain.GenerateDocumentResult, error) {
	if req.TenantID == uuid.Nil || req.ReferenceID == uuid.Nil {
		return domain.GenerateDocumentResult{}, apperr.ErrBadRequest("tenant_id and reference id are required")
	}
	if !supportedDocumentType(req.DocumentType) {
		return domain.GenerateDocumentResult{}, apperr.ErrBadRequest("unsupported document type")
	}

	documentID := uuid.New()
	jobID := uuid.New()
	now := time.Now().UTC()
	documentNo := repository.NewDocumentNo(req.DocumentType, now, documentID)
	if err := s.repo.CreateQueued(ctx, req, documentID, jobID, documentNo); err != nil {
		return domain.GenerateDocumentResult{}, err
	}
	_ = s.repo.Audit(ctx, req.TenantID, req.WarehouseID, documentID, req.DocumentType, documentNo, "DocumentGenerateQueued", req.GeneratedBy)

	job := documentJob{Request: req, DocumentID: documentID, JobID: jobID, DocumentNo: documentNo}
	select {
	case s.jobs <- job:
	case <-ctx.Done():
		return domain.GenerateDocumentResult{}, ctx.Err()
	default:
		_ = s.repo.MarkFailed(context.Background(), req.TenantID, documentID, "document generation queue is full")
		return domain.GenerateDocumentResult{}, apperr.ErrConflict("document generation queue is full")
	}

	return domain.GenerateDocumentResult{
		JobID:        jobID,
		DocumentID:   documentID,
		DocumentType: req.DocumentType,
		DocumentNo:   documentNo,
		Status:       domain.StatusQueued,
		QueuedAt:     now,
	}, nil
}

func (s *DocumentService) GenerateSync(ctx context.Context, req domain.GenerateDocumentRequest) (domain.GenerateDocumentResult, error) {
	if req.TenantID == uuid.Nil || req.ReferenceID == uuid.Nil {
		return domain.GenerateDocumentResult{}, apperr.ErrBadRequest("tenant_id and reference id are required")
	}
	if !supportedDocumentType(req.DocumentType) {
		return domain.GenerateDocumentResult{}, apperr.ErrBadRequest("unsupported document type")
	}

	documentID := uuid.New()
	jobID := uuid.New()
	now := time.Now().UTC()
	documentNo := repository.NewDocumentNo(req.DocumentType, now, documentID)
	if err := s.repo.CreateQueued(ctx, req, documentID, jobID, documentNo); err != nil {
		return domain.GenerateDocumentResult{}, err
	}
	_ = s.repo.Audit(ctx, req.TenantID, req.WarehouseID, documentID, req.DocumentType, documentNo, "DocumentGenerateQueued", req.GeneratedBy)

	job := documentJob{Request: req, DocumentID: documentID, JobID: jobID, DocumentNo: documentNo}
	s.process(ctx, job)

	file, err := s.repo.GetDownload(ctx, req.TenantID, documentID)
	if err != nil {
		return domain.GenerateDocumentResult{}, err
	}
	status := file.Document.GenerationStatus
	if status != domain.StatusCompleted {
		return domain.GenerateDocumentResult{}, apperr.ErrConflict("document generation failed")
	}
	return domain.GenerateDocumentResult{
		JobID:        jobID,
		DocumentID:   documentID,
		DocumentType: req.DocumentType,
		DocumentNo:   documentNo,
		Status:       status,
		QueuedAt:     now,
	}, nil
}

func (s *DocumentService) List(ctx context.Context, q domain.DocumentListQuery, page pagination.Request) ([]domain.GeneratedDocument, int64, error) {
	q.Limit = page.Limit
	q.Offset = page.Offset()
	return s.repo.List(ctx, q)
}

func (s *DocumentService) Download(ctx context.Context, tenantID, documentID, userID uuid.UUID) (*domain.DownloadFile, error) {
	file, err := s.repo.GetDownload(ctx, tenantID, documentID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperr.ErrNotFound("document")
		}
		return nil, err
	}
	if file.Document.GenerationStatus != domain.StatusCompleted || file.FilePath == "" {
		return nil, apperr.ErrConflict("document is not ready for download")
	}
	if err := s.repo.MarkDownloaded(ctx, tenantID, documentID, userID); err != nil {
		return nil, err
	}
	_ = s.repo.Audit(ctx, tenantID, file.Document.WarehouseID, documentID, file.Document.DocumentType, file.Document.DocumentNo, "DocumentDownloaded", userID)
	s.emitEvent(ctx, tenantID, "generated_document", documentID, "DocumentDownloaded", map[string]any{
		"document_id":   documentID,
		"document_no":   file.Document.DocumentNo,
		"document_type": file.Document.DocumentType,
		"warehouse_id":  file.Document.WarehouseID,
		"downloaded_by": userID,
	})
	return file, nil
}

func (s *DocumentService) process(ctx context.Context, job documentJob) {
	if err := s.repo.MarkRunning(ctx, job.Request.TenantID, job.DocumentID); err != nil {
		s.log.Error("mark document running failed", zap.Error(err), zap.String("document_id", job.DocumentID.String()))
		return
	}

	data, err := s.repo.LoadDocumentData(ctx, job.Request.TenantID, job.Request.DocumentType, job.Request.ReferenceID)
	if err != nil {
		s.fail(ctx, job, fmt.Errorf("load source data: %w", err))
		return
	}
	data.DocumentNo = job.DocumentNo

	templateBody, err := s.repo.LoadTemplate(ctx, job.Request.TenantID, job.Request.DocumentType)
	if err != nil {
		s.fail(ctx, job, fmt.Errorf("load document template: %w", err))
		return
	}
	content, err := s.renderer.Render(data, templateBody)
	if err != nil {
		s.fail(ctx, job, fmt.Errorf("render pdf: %w", err))
		return
	}

	fileName := strings.ToLower(strings.ReplaceAll(job.DocumentNo, "/", "-")) + ".pdf"
	stored, err := s.storage.Save(ctx, job.Request.TenantID, fileName, content, "application/pdf")
	if err != nil {
		s.fail(ctx, job, fmt.Errorf("store pdf: %w", err))
		return
	}
	if err := s.repo.Complete(ctx, job.Request.TenantID, job.DocumentID, stored, job.Request.GeneratedBy); err != nil {
		s.fail(ctx, job, fmt.Errorf("persist generated document: %w", err))
		return
	}
	_ = s.repo.Audit(ctx, job.Request.TenantID, job.Request.WarehouseID, job.DocumentID, job.Request.DocumentType, job.DocumentNo, "DocumentGenerated", job.Request.GeneratedBy)
	s.emitEvent(ctx, job.Request.TenantID, "generated_document", job.DocumentID, "DocumentGenerated", map[string]any{
		"document_id":    job.DocumentID,
		"job_id":         job.JobID,
		"document_no":    job.DocumentNo,
		"document_type":  job.Request.DocumentType,
		"reference_id":   job.Request.ReferenceID,
		"reference_type": job.Request.ReferenceType,
		"warehouse_id":   job.Request.WarehouseID,
		"generated_by":   job.Request.GeneratedBy,
		"file_name":      stored.FileName,
		"file_size":      stored.FileSize,
	})
}

func (s *DocumentService) fail(ctx context.Context, job documentJob, err error) {
	s.log.Error("document generation failed", zap.Error(err), zap.String("document_id", job.DocumentID.String()))
	_ = s.repo.MarkFailed(ctx, job.Request.TenantID, job.DocumentID, err.Error())
}

func (s *DocumentService) emitEvent(ctx context.Context, tenantID uuid.UUID, aggregateType string, aggregateID uuid.UUID, eventType string, payload any) {
	if s.outbox == nil {
		return
	}
	data, err := json.Marshal(payload)
	if err != nil {
		s.log.Warn("marshal document event failed", zap.Error(err), zap.String("event_type", eventType))
		return
	}
	if err := s.outbox.Save(ctx, &int_domain.IntegrationOutbox{
		TenantID:      tenantID,
		AggregateType: aggregateType,
		AggregateID:   aggregateID,
		EventType:     eventType,
		EventPayload:  data,
		PublishStatus: int_domain.PublishStatusPending,
	}); err != nil {
		s.log.Warn("save document event failed", zap.Error(err), zap.String("event_type", eventType))
	}
}

func supportedDocumentType(t string) bool {
	switch t {
	case domain.TypeDeliveryOrder, domain.TypePurchaseNote, domain.TypeSalesInvoice, domain.TypePackingList:
		return true
	default:
		return false
	}
}
