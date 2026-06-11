package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/document/domain"
	"github.com/rifqyar/wms-backend/internal/document/storage"
)

type Repository struct {
	core     *gorm.DB
	platform *gorm.DB
}

func NewRepository(core, platform *gorm.DB) *Repository {
	return &Repository{core: core, platform: platform}
}

func (r *Repository) CreateQueued(ctx context.Context, req domain.GenerateDocumentRequest, documentID, jobID uuid.UUID, documentNo string) error {
	return r.platform.WithContext(ctx).Exec(`
INSERT INTO document.generated_documents (
	id, tenant_id, warehouse_id, document_type, document_no, reference_type, reference_id,
	document_status, generation_status, job_id, generated_by, generated_at, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, 'GENERATED', 'QUEUED', ?, ?, NOW(), NOW(), NOW())`,
		documentID, req.TenantID, req.WarehouseID, req.DocumentType, documentNo, req.ReferenceType, req.ReferenceID, jobID, req.GeneratedBy).Error
}

func (r *Repository) MarkRunning(ctx context.Context, tenantID, documentID uuid.UUID) error {
	return r.platform.WithContext(ctx).Exec(`
UPDATE document.generated_documents
SET generation_status = 'RUNNING', updated_at = NOW()
WHERE tenant_id = ? AND id = ?`, tenantID, documentID).Error
}

func (r *Repository) MarkFailed(ctx context.Context, tenantID, documentID uuid.UUID, message string) error {
	return r.platform.WithContext(ctx).Exec(`
UPDATE document.generated_documents
SET generation_status = 'FAILED', error_message = ?, updated_at = NOW()
WHERE tenant_id = ? AND id = ?`, message, tenantID, documentID).Error
}

func (r *Repository) Complete(ctx context.Context, tenantID, documentID uuid.UUID, file storage.StoredFile, userID uuid.UUID) error {
	return r.platform.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		fileID := uuid.New()
		if err := tx.Exec(`
INSERT INTO document.files (
	id, tenant_id, file_name, file_path, mime_type, file_size, uploaded_by, uploaded_at,
	storage_provider, metadata, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, NOW(), 'local', '{}'::jsonb, NOW())`,
			fileID, tenantID, file.FileName, file.FilePath, file.MimeType, file.FileSize, userID).Error; err != nil {
			return err
		}
		return tx.Exec(`
UPDATE document.generated_documents
SET file_id = ?, generation_status = 'COMPLETED', updated_at = NOW()
WHERE tenant_id = ? AND id = ?`, fileID, tenantID, documentID).Error
	})
}

func (r *Repository) List(ctx context.Context, q domain.DocumentListQuery) ([]domain.GeneratedDocument, int64, error) {
	where := "gd.tenant_id = ?"
	args := []any{q.TenantID}
	if q.WarehouseID != nil {
		where += " AND gd.warehouse_id = ?"
		args = append(args, *q.WarehouseID)
	}
	if q.DocumentType != "" {
		where += " AND gd.document_type = ?"
		args = append(args, q.DocumentType)
	}
	if q.Status != "" {
		where += " AND gd.generation_status = ?"
		args = append(args, q.Status)
	}
	if q.ReferenceType != "" {
		where += " AND gd.reference_type = ?"
		args = append(args, q.ReferenceType)
	}

	var total int64
	if err := r.platform.WithContext(ctx).Raw("SELECT COUNT(1) FROM document.generated_documents gd WHERE "+where, args...).Scan(&total).Error; err != nil {
		return nil, 0, err
	}

	args = append(args, q.Limit, q.Offset)
	var rows []domain.GeneratedDocument
	err := r.platform.WithContext(ctx).Raw(`
SELECT
	gd.id, gd.tenant_id, gd.warehouse_id, COALESCE(gd.document_type, '') AS document_type,
	COALESCE(gd.document_no, '') AS document_no, COALESCE(gd.reference_type, '') AS reference_type,
	COALESCE(gd.reference_id, '00000000-0000-0000-0000-000000000000'::uuid) AS reference_id,
	gd.file_id, COALESCE(f.file_name, '') AS file_name, COALESCE(f.mime_type, '') AS mime_type,
	COALESCE(f.file_size, 0) AS file_size, gd.document_status, gd.generation_status,
	COALESCE(gd.job_id, '00000000-0000-0000-0000-000000000000'::uuid) AS job_id,
	gd.generated_at, gd.downloaded_at
FROM document.generated_documents gd
LEFT JOIN document.files f ON f.tenant_id = gd.tenant_id AND f.id = gd.file_id
WHERE `+where+`
ORDER BY gd.generated_at DESC
LIMIT ? OFFSET ?`, args...).Scan(&rows).Error
	return rows, total, err
}

func (r *Repository) GetDownload(ctx context.Context, tenantID, documentID uuid.UUID) (*domain.DownloadFile, error) {
	var row struct {
		ID               uuid.UUID
		TenantID         uuid.UUID
		WarehouseID      *uuid.UUID
		DocumentType     string
		DocumentNo       string
		ReferenceType    string
		ReferenceID      uuid.UUID
		FileID           *uuid.UUID
		FileName         string
		MimeType         string
		FileSize         int64
		DocumentStatus   string
		GenerationStatus string
		JobID            uuid.UUID
		GeneratedAt      time.Time
		DownloadedAt     *time.Time
		FilePath         string
	}
	err := r.platform.WithContext(ctx).Raw(`
SELECT
	gd.id, gd.tenant_id, gd.warehouse_id, COALESCE(gd.document_type, '') AS document_type,
	COALESCE(gd.document_no, '') AS document_no, COALESCE(gd.reference_type, '') AS reference_type,
	COALESCE(gd.reference_id, '00000000-0000-0000-0000-000000000000'::uuid) AS reference_id,
	gd.file_id, COALESCE(f.file_name, '') AS file_name, COALESCE(f.mime_type, 'application/pdf') AS mime_type,
	COALESCE(f.file_size, 0) AS file_size, gd.document_status, gd.generation_status,
	COALESCE(gd.job_id, '00000000-0000-0000-0000-000000000000'::uuid) AS job_id,
	gd.generated_at, gd.downloaded_at,
	COALESCE(f.file_path, '') AS file_path
FROM document.generated_documents gd
LEFT JOIN document.files f ON f.tenant_id = gd.tenant_id AND f.id = gd.file_id
WHERE gd.tenant_id = ? AND gd.id = ?`, tenantID, documentID).Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.ID == uuid.Nil {
		return nil, gorm.ErrRecordNotFound
	}
	out := domain.DownloadFile{
		Document: domain.GeneratedDocument{
			ID:               row.ID,
			TenantID:         row.TenantID,
			WarehouseID:      row.WarehouseID,
			DocumentType:     row.DocumentType,
			DocumentNo:       row.DocumentNo,
			ReferenceType:    row.ReferenceType,
			ReferenceID:      row.ReferenceID,
			FileID:           row.FileID,
			FileName:         row.FileName,
			MimeType:         row.MimeType,
			FileSize:         row.FileSize,
			DocumentStatus:   row.DocumentStatus,
			GenerationStatus: row.GenerationStatus,
			JobID:            row.JobID,
			GeneratedAt:      row.GeneratedAt,
			DownloadedAt:     row.DownloadedAt,
		},
		FilePath: row.FilePath,
		FileName: row.FileName,
		MimeType: row.MimeType,
	}
	return &out, nil
}

func (r *Repository) MarkDownloaded(ctx context.Context, tenantID, documentID, userID uuid.UUID) error {
	return r.platform.WithContext(ctx).Exec(`
UPDATE document.generated_documents
SET downloaded_at = NOW(), downloaded_by = ?, updated_at = NOW()
WHERE tenant_id = ? AND id = ?`, userID, tenantID, documentID).Error
}

func (r *Repository) Audit(ctx context.Context, tenantID uuid.UUID, warehouseID *uuid.UUID, documentID uuid.UUID, documentType, documentNo, action string, actorID uuid.UUID) error {
	return r.platform.WithContext(ctx).Exec(`
INSERT INTO document.document_audit_logs (
	tenant_id, warehouse_id, document_id, document_type, document_no, action, actor_id, metadata, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, '{}'::jsonb, NOW())`,
		tenantID, warehouseID, documentID, documentType, documentNo, action, actorID).Error
}

func (r *Repository) LoadDocumentData(ctx context.Context, tenantID uuid.UUID, documentType string, referenceID uuid.UUID) (domain.DocumentData, error) {
	switch documentType {
	case domain.TypeDeliveryOrder:
		return r.loadDeliveryOrder(ctx, tenantID, referenceID)
	case domain.TypePurchaseNote:
		return r.loadPurchaseNote(ctx, tenantID, referenceID)
	case domain.TypeSalesInvoice:
		return r.loadSalesInvoice(ctx, tenantID, referenceID)
	case domain.TypePackingList:
		return r.loadPackingList(ctx, tenantID, referenceID)
	default:
		return domain.DocumentData{}, fmt.Errorf("unsupported document type: %s", documentType)
	}
}

func (r *Repository) LoadTemplate(ctx context.Context, tenantID uuid.UUID, documentType string) (string, error) {
	var row struct{ TemplateBody string }
	err := r.platform.WithContext(ctx).Raw(`
SELECT template_body
FROM document.document_templates
WHERE document_type = ? AND is_active = TRUE AND (tenant_id = ? OR tenant_id IS NULL)
ORDER BY tenant_id NULLS LAST, version DESC
LIMIT 1`, documentType, tenantID).Scan(&row).Error
	if err != nil {
		return "", err
	}
	return row.TemplateBody, nil
}

func (r *Repository) loadDeliveryOrder(ctx context.Context, tenantID, shipmentID uuid.UUID) (domain.DocumentData, error) {
	var h struct {
		ShipmentNo string
		DriverName string
		VehicleNo  string
	}
	if err := r.core.WithContext(ctx).Raw(`
SELECT shipment_no, COALESCE(driver_name, '') AS driver_name, COALESCE(vehicle_no, '') AS vehicle_no
FROM wms.wms_shipments
WHERE tenant_id = ? AND id = ?`, tenantID, shipmentID).Scan(&h).Error; err != nil {
		return domain.DocumentData{}, err
	}
	var lines []domain.DocumentLine
	if err := r.core.WithContext(ctx).Raw(`
SELECT ROW_NUMBER() OVER (ORDER BY sd.id)::int AS line_no, COALESCE(p.sku_code, '') AS product_code,
	COALESCE(p.sku_name, '') AS description, sd.shipped_qty AS quantity, 0 AS unit_price, 0 AS line_total
FROM wms.wms_shipment_details sd
LEFT JOIN wms.wms_outbound_details od ON od.tenant_id = sd.tenant_id AND od.id = sd.outbound_detail_id
LEFT JOIN master.ms_products p ON p.tenant_id = sd.tenant_id AND p.id = od.product_id
WHERE sd.tenant_id = ? AND sd.shipment_id = ?`, tenantID, shipmentID).Scan(&lines).Error; err != nil {
		return domain.DocumentData{}, err
	}
	return domain.DocumentData{DocumentType: domain.TypeDeliveryOrder, Title: "Delivery Order / Surat Jalan", ReferenceNo: h.ShipmentNo, Header: map[string]any{"driver": h.DriverName, "vehicle": h.VehicleNo}, Lines: lines}, nil
}

func (r *Repository) loadPurchaseNote(ctx context.Context, tenantID, poID uuid.UUID) (domain.DocumentData, error) {
	var h struct{ PONo, SupplierCode, SupplierName string }
	if err := r.core.WithContext(ctx).Raw(`
SELECT po.po_no, COALESCE(s.supplier_code, '') AS supplier_code, COALESCE(s.supplier_name, '') AS supplier_name
FROM oms.oms_purchase_orders po
LEFT JOIN master.ms_suppliers s ON s.tenant_id = po.tenant_id AND s.id = po.supplier_id
WHERE po.tenant_id = ? AND po.id = ?`, tenantID, poID).Scan(&h).Error; err != nil {
		return domain.DocumentData{}, err
	}
	var lines []domain.DocumentLine
	if err := r.core.WithContext(ctx).Raw(`
SELECT pod.line_no, COALESCE(p.sku_code, '') AS product_code, COALESCE(p.sku_name, '') AS description,
	pod.ordered_qty AS quantity, COALESCE(pod.unit_price, 0) AS unit_price, pod.ordered_qty * COALESCE(pod.unit_price, 0) AS line_total
FROM oms.oms_purchase_order_details pod
LEFT JOIN master.ms_products p ON p.tenant_id = pod.tenant_id AND p.id = pod.product_id
WHERE pod.tenant_id = ? AND pod.purchase_order_id = ?
ORDER BY pod.line_no`, tenantID, poID).Scan(&lines).Error; err != nil {
		return domain.DocumentData{}, err
	}
	return domain.DocumentData{DocumentType: domain.TypePurchaseNote, Title: "Purchase Note / Nota Pembelian", ReferenceNo: h.PONo, PartyCode: h.SupplierCode, PartyName: h.SupplierName, Header: map[string]any{}, Lines: lines}, nil
}

func (r *Repository) loadSalesInvoice(ctx context.Context, tenantID, invoiceID uuid.UUID) (domain.DocumentData, error) {
	var h struct {
		InvoiceNo, OrderNo, CustomerCode, CustomerName, CurrencyCode string
		TotalAmount                                                  float64
	}
	if err := r.core.WithContext(ctx).Raw(`
SELECT i.invoice_no, i.order_no, COALESCE(c.customer_code, i.customer_code, '') AS customer_code,
	COALESCE(c.customer_name, '') AS customer_name, i.currency_code, i.total_amount
FROM oms.ar_invoices i
LEFT JOIN master.ms_customers c ON c.tenant_id = i.tenant_id AND c.id = i.customer_id
WHERE i.tenant_id = ? AND i.id = ?`, tenantID, invoiceID).Scan(&h).Error; err != nil {
		return domain.DocumentData{}, err
	}
	var lines []domain.DocumentLine
	if err := r.core.WithContext(ctx).Raw(`
SELECT line_no, COALESCE(product_code, '') AS product_code, COALESCE(description, '') AS description,
	invoiced_qty AS quantity, unit_price, line_total
FROM oms.ar_invoice_lines
WHERE tenant_id = ? AND ar_invoice_id = ?
ORDER BY line_no`, tenantID, invoiceID).Scan(&lines).Error; err != nil {
		return domain.DocumentData{}, err
	}
	return domain.DocumentData{DocumentType: domain.TypeSalesInvoice, Title: "Sales Invoice", ReferenceNo: h.InvoiceNo, PartyCode: h.CustomerCode, PartyName: h.CustomerName, CurrencyCode: h.CurrencyCode, TotalAmount: h.TotalAmount, Header: map[string]any{"order_no": h.OrderNo}, Lines: lines}, nil
}

func (r *Repository) loadPackingList(ctx context.Context, tenantID, packingID uuid.UUID) (domain.DocumentData, error) {
	var h struct{ PackingNo string }
	if err := r.core.WithContext(ctx).Raw(`
SELECT packing_no FROM wms.wms_packing WHERE tenant_id = ? AND id = ?`, tenantID, packingID).Scan(&h).Error; err != nil {
		return domain.DocumentData{}, err
	}
	var lines []domain.DocumentLine
	if err := r.core.WithContext(ctx).Raw(`
SELECT ROW_NUMBER() OVER (ORDER BY pd.id)::int AS line_no, COALESCE(p.sku_code, '') AS product_code,
	COALESCE(p.sku_name, '') AS description, pd.packed_qty AS quantity, 0 AS unit_price, 0 AS line_total
FROM wms.wms_packing_details pd
LEFT JOIN wms.wms_outbound_details od ON od.tenant_id = pd.tenant_id AND od.id = pd.outbound_detail_id
LEFT JOIN master.ms_products p ON p.tenant_id = pd.tenant_id AND p.id = od.product_id
WHERE pd.tenant_id = ? AND pd.packing_id = ?`, tenantID, packingID).Scan(&lines).Error; err != nil {
		return domain.DocumentData{}, err
	}
	return domain.DocumentData{DocumentType: domain.TypePackingList, Title: "Packing List", ReferenceNo: h.PackingNo, Header: map[string]any{}, Lines: lines}, nil
}

func NewDocumentNo(documentType string, now time.Time, id uuid.UUID) string {
	prefix := map[string]string{
		domain.TypeDeliveryOrder: "DO",
		domain.TypePurchaseNote:  "PN",
		domain.TypeSalesInvoice:  "INV",
		domain.TypePackingList:   "PL",
	}[documentType]
	if prefix == "" {
		prefix = "DOC"
	}
	return fmt.Sprintf("%s-%s-%s", prefix, now.UTC().Format("20060102"), id.String()[:8])
}
