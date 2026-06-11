package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	"github.com/rifqyar/wms-backend/internal/reporting/domain"
	"github.com/rifqyar/wms-backend/internal/reporting/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

const maxExportRows = 10000

type ExportService struct {
	repo       *repository.ReportingRepository
	reporting  *ReportingUseCase
	outbox     outboxSaver
	heartbeat  heartbeatRecorder
	storageDir string
	jobs       chan domain.ExportJob
	log        *zap.Logger
}

type outboxSaver interface {
	Save(context.Context, *int_domain.IntegrationOutbox) error
}

type heartbeatRecorder interface {
	UpsertHeartbeat(context.Context, string, int16) error
}

func NewExportService(repo *repository.ReportingRepository, reporting *ReportingUseCase, outbox outboxSaver, heartbeat heartbeatRecorder, storageDir string, log *zap.Logger) *ExportService {
	if storageDir == "" {
		storageDir = "./storage/report-exports"
	}
	return &ExportService{
		repo:       repo,
		reporting:  reporting,
		outbox:     outbox,
		heartbeat:  heartbeat,
		storageDir: storageDir,
		jobs:       make(chan domain.ExportJob, 100),
		log:        log,
	}
}

func (s *ExportService) Run(ctx context.Context) {
	s.log.Info("report export worker started")
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	s.recordHeartbeat(ctx, 1)
	for {
		select {
		case <-ctx.Done():
			s.recordHeartbeat(context.Background(), 0)
			s.log.Info("report export worker stopping")
			return
		case <-ticker.C:
			s.recordHeartbeat(ctx, 1)
		case job := <-s.jobs:
			s.process(ctx, job)
		}
	}
}

func (s *ExportService) RequestExport(ctx context.Context, req domain.ExportRequest) (domain.ExportAccepted, error) {
	req.ReportCode = normalizeReportCode(req.ReportCode)
	req.Format = strings.ToLower(strings.TrimSpace(req.Format))
	if req.Format == "" {
		req.Format = domain.ExportFormatCSV
	}
	if !supportedReport(req.ReportCode) {
		return domain.ExportAccepted{}, apperr.ErrBadRequest("unsupported report_code")
	}
	if !supportedFormat(req.Format) {
		return domain.ExportAccepted{}, apperr.ErrBadRequest("unsupported export format")
	}
	if requiresWarehouse(req.ReportCode) && (req.WarehouseID == nil || *req.WarehouseID == uuid.Nil) {
		return domain.ExportAccepted{}, apperr.ErrBadRequest("warehouse_id is required")
	}

	exportID := uuid.New()
	jobID := uuid.New()
	job := domain.ExportJob{ExportID: exportID, JobID: jobID, Request: req}
	if err := s.repo.CreateExport(ctx, job); err != nil {
		return domain.ExportAccepted{}, err
	}
	_ = s.repo.AuditExport(ctx, req.TenantID, req.WarehouseID, req.ReportCode, "ReportExportRequested", exportID, req.RequestedBy)
	s.emitEvent(ctx, req.TenantID, "report_export", exportID, "ReportExportRequested", map[string]any{
		"export_id":    exportID,
		"job_id":       jobID,
		"report_code":  req.ReportCode,
		"format":       req.Format,
		"warehouse_id": req.WarehouseID,
		"requested_by": req.RequestedBy,
	})

	select {
	case s.jobs <- job:
	case <-ctx.Done():
		return domain.ExportAccepted{}, ctx.Err()
	default:
		_ = s.repo.FailExport(context.Background(), req.TenantID, exportID, "report export queue is full")
		return domain.ExportAccepted{}, apperr.ErrConflict("report export queue is full")
	}

	return domain.ExportAccepted{
		ExportID:   exportID,
		JobID:      jobID,
		ReportCode: req.ReportCode,
		Format:     req.Format,
		Status:     domain.ExportStatusQueued,
		QueuedAt:   time.Now().UTC(),
	}, nil
}

func (s *ExportService) process(ctx context.Context, job domain.ExportJob) {
	if err := s.repo.MarkExportRunning(ctx, job.Request.TenantID, job.ExportID); err != nil {
		s.log.Error("mark report export running failed", zap.Error(err), zap.String("export_id", job.ExportID.String()))
		return
	}

	table, q, aggregates, total, err := s.buildTable(ctx, job.Request)
	if err != nil {
		s.fail(ctx, job, err)
		return
	}
	content, mimeType, err := renderByFormat(table, job.Request.Format)
	if err != nil {
		s.fail(ctx, job, err)
		return
	}
	file, err := s.save(job.Request.TenantID, job.Request.ReportCode, job.Request.Format, content, mimeType)
	if err != nil {
		s.fail(ctx, job, err)
		return
	}
	if err := s.repo.CompleteExport(ctx, job.Request.TenantID, job.ExportID, file); err != nil {
		s.fail(ctx, job, err)
		return
	}
	if err := s.repo.CreateReportRun(ctx, job.Request.TenantID, job.Request.WarehouseID, job.Request.ReportCode, q, total, aggregates, job.Request.RequestedBy); err == nil {
		_ = s.repo.AuditExport(ctx, job.Request.TenantID, job.Request.WarehouseID, job.Request.ReportCode, "ReportGenerated", job.ExportID, job.Request.RequestedBy)
		s.emitEvent(ctx, job.Request.TenantID, "report_run", job.ExportID, "ReportGenerated", map[string]any{
			"export_id":    job.ExportID,
			"report_code":  job.Request.ReportCode,
			"row_count":    total,
			"warehouse_id": job.Request.WarehouseID,
			"generated_by": job.Request.RequestedBy,
		})
	}
	_ = s.repo.AuditExport(ctx, job.Request.TenantID, job.Request.WarehouseID, job.Request.ReportCode, "ReportExportCompleted", job.ExportID, job.Request.RequestedBy)
	s.emitEvent(ctx, job.Request.TenantID, "report_export", job.ExportID, "ReportExportCompleted", map[string]any{
		"export_id":    job.ExportID,
		"job_id":       job.JobID,
		"report_code":  job.Request.ReportCode,
		"format":       job.Request.Format,
		"file_name":    file.FileName,
		"file_size":    file.FileSize,
		"warehouse_id": job.Request.WarehouseID,
		"requested_by": job.Request.RequestedBy,
	})
}

func (s *ExportService) buildTable(ctx context.Context, req domain.ExportRequest) (exportTable, domain.ReportQuery, map[string]any, int64, error) {
	q, err := exportRequestToQuery(req)
	if err != nil {
		return exportTable{}, domain.ReportQuery{}, nil, 0, err
	}
	switch req.ReportCode {
	case domain.ReportCodeARAging:
		result, err := s.reporting.GetARAging(ctx, q)
		if err != nil {
			return exportTable{}, q, nil, 0, err
		}
		return arAgingTable(result.Rows), q, result.Aggregates, result.Total, nil
	case domain.ReportCodeAPAging:
		result, err := s.reporting.GetAPAging(ctx, q)
		if err != nil {
			return exportTable{}, q, nil, 0, err
		}
		return apAgingTable(result.Rows), q, result.Aggregates, result.Total, nil
	case domain.ReportCodeInventoryAging:
		result, err := s.reporting.GetInventoryAging(ctx, q)
		if err != nil {
			return exportTable{}, q, nil, 0, err
		}
		return inventoryAgingTable(result.Rows), q, result.Aggregates, result.Total, nil
	case domain.ReportCodeWorkerProductivity:
		result, err := s.reporting.GetWorkerProductivity(ctx, q)
		if err != nil {
			return exportTable{}, q, nil, 0, err
		}
		return workerProductivityTable(result.Rows), q, result.Aggregates, result.Total, nil
	default:
		return exportTable{}, q, nil, 0, apperr.ErrBadRequest("unsupported report_code")
	}
}

func exportRequestToQuery(req domain.ExportRequest) (domain.ReportQuery, error) {
	asOf, err := parseExportDate(req.AsOfDate)
	if err != nil {
		return domain.ReportQuery{}, apperr.ErrBadRequest("as_of_date must use YYYY-MM-DD")
	}
	dateFrom, err := parseExportDate(req.DateFrom)
	if err != nil {
		return domain.ReportQuery{}, apperr.ErrBadRequest("date_from must use YYYY-MM-DD")
	}
	dateTo, err := parseExportDate(req.DateTo)
	if err != nil {
		return domain.ReportQuery{}, apperr.ErrBadRequest("date_to must use YYYY-MM-DD")
	}
	if asOf == nil {
		now := time.Now().UTC()
		t := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		asOf = &t
	}
	timezone := req.Timezone
	if timezone == "" {
		timezone = "UTC"
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		return domain.ReportQuery{}, apperr.ErrBadRequest("invalid timezone")
	}
	cutoff := req.DailyCutoffTime
	if cutoff == "" {
		cutoff = "00:00:00"
	}
	if _, err := time.Parse("15:04:05", cutoff); err != nil {
		if parsed, parseErr := time.Parse("15:04", cutoff); parseErr == nil {
			cutoff = parsed.Format("15:04:05")
		} else {
			return domain.ReportQuery{}, apperr.ErrBadRequest("invalid daily_cutoff_time")
		}
	}
	return domain.ReportQuery{
		TenantID:        req.TenantID,
		WarehouseID:     req.WarehouseID,
		AsOfDate:        *asOf,
		DateFrom:        dateFrom,
		DateTo:          dateTo,
		Timezone:        timezone,
		DailyCutoffTime: cutoff,
		Search:          req.Search,
		Status:          req.Status,
		SortBy:          req.SortBy,
		SortOrder:       req.SortOrder,
		Limit:           maxExportRows,
		Offset:          0,
	}, nil
}

func (s *ExportService) save(tenantID uuid.UUID, reportCode, format string, content []byte, mimeType string) (domain.ExportFile, error) {
	dir := filepath.Join(s.storageDir, tenantID.String())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return domain.ExportFile{}, err
	}
	fileName := fmt.Sprintf("%s-%s.%s", reportCode, time.Now().UTC().Format("20060102-150405"), format)
	path := filepath.Join(dir, fileName)
	if err := os.WriteFile(path, content, 0o644); err != nil {
		return domain.ExportFile{}, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return domain.ExportFile{}, err
	}
	return domain.ExportFile{FileName: fileName, FilePath: path, MimeType: mimeType, FileSize: info.Size()}, nil
}

func (s *ExportService) fail(ctx context.Context, job domain.ExportJob, err error) {
	s.log.Error("report export failed", zap.Error(err), zap.String("export_id", job.ExportID.String()))
	_ = s.repo.FailExport(ctx, job.Request.TenantID, job.ExportID, err.Error())
}

func (s *ExportService) emitEvent(ctx context.Context, tenantID uuid.UUID, aggregateType string, aggregateID uuid.UUID, eventType string, payload any) {
	if s.outbox == nil {
		return
	}
	data, err := json.Marshal(payload)
	if err != nil {
		s.log.Warn("marshal report event failed", zap.Error(err), zap.String("event_type", eventType))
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
		s.log.Warn("save report event failed", zap.Error(err), zap.String("event_type", eventType))
	}
}

func (s *ExportService) recordHeartbeat(ctx context.Context, status int16) {
	if s.heartbeat == nil {
		return
	}
	if err := s.heartbeat.UpsertHeartbeat(ctx, "report_export_worker", status); err != nil {
		s.log.Warn("record report export worker heartbeat failed", zap.Error(err))
	}
}

func renderByFormat(table exportTable, format string) ([]byte, string, error) {
	switch format {
	case domain.ExportFormatCSV:
		out, err := renderCSV(table)
		return out, "text/csv", err
	case domain.ExportFormatXLSX:
		out, err := renderXLSX(table)
		return out, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", err
	case domain.ExportFormatPDF:
		return renderExportPDF(table), "application/pdf", nil
	default:
		return nil, "", apperr.ErrBadRequest("unsupported export format")
	}
}

func parseExportDate(raw string) (*time.Time, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	parsed, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func supportedReport(code string) bool {
	switch code {
	case domain.ReportCodeARAging, domain.ReportCodeAPAging, domain.ReportCodeInventoryAging, domain.ReportCodeWorkerProductivity:
		return true
	default:
		return false
	}
}

func supportedFormat(format string) bool {
	switch format {
	case domain.ExportFormatCSV, domain.ExportFormatXLSX, domain.ExportFormatPDF:
		return true
	default:
		return false
	}
}

func requiresWarehouse(code string) bool {
	return code == domain.ReportCodeInventoryAging || code == domain.ReportCodeWorkerProductivity
}

func normalizeReportCode(code string) string {
	return strings.ToLower(strings.TrimSpace(code))
}
