package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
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
	COALESCE(p.sku_name, '') AS description, COALESCE(p.uom, '') AS uom, sd.shipped_qty AS quantity, 0 AS unit_price, 0 AS line_total
FROM wms.wms_shipment_details sd
LEFT JOIN wms.wms_outbound_details od ON od.tenant_id = sd.tenant_id AND od.id = sd.outbound_detail_id
LEFT JOIN master.ms_products p ON p.tenant_id = sd.tenant_id AND p.id = od.product_id
WHERE sd.tenant_id = ? AND sd.shipment_id = ?`, tenantID, shipmentID).Scan(&lines).Error; err != nil {
		return domain.DocumentData{}, err
	}
	return domain.DocumentData{DocumentType: domain.TypeDeliveryOrder, Title: "Delivery Order / Surat Jalan", ReferenceNo: h.ShipmentNo, Header: map[string]any{"driver": h.DriverName, "vehicle": h.VehicleNo, "document_purpose": "Outbound delivery confirmation"}, Lines: lines}, nil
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
	COALESCE(p.uom, '') AS uom, pod.ordered_qty AS quantity, COALESCE(pod.unit_price, 0) AS unit_price, pod.ordered_qty * COALESCE(pod.unit_price, 0) AS line_total
FROM oms.oms_purchase_order_details pod
LEFT JOIN master.ms_products p ON p.tenant_id = pod.tenant_id AND p.id = pod.product_id
WHERE pod.tenant_id = ? AND pod.purchase_order_id = ?
ORDER BY pod.line_no`, tenantID, poID).Scan(&lines).Error; err != nil {
		return domain.DocumentData{}, err
	}
	return domain.DocumentData{DocumentType: domain.TypePurchaseNote, Title: "Purchase Note / Nota Pembelian", ReferenceNo: h.PONo, PartyCode: h.SupplierCode, PartyName: h.SupplierName, Header: map[string]any{"document_purpose": "Procurement receiving reference"}, Lines: lines}, nil
}

func (r *Repository) loadSalesInvoice(ctx context.Context, tenantID, invoiceID uuid.UUID) (domain.DocumentData, error) {
	var h struct {
		InvoiceNo, OrderNo, ShipmentNo, CustomerCode, CustomerName, BillToCode, SoldToCode, ShipToCode, CurrencyCode, InvoiceStatus, PaymentTerms, Notes string
		SubtotalAmount, DiscountAmount, TaxAmount, TotalAmount, PaidAmount                                                                               float64
		BillingAddress, ShippingAddress                                                                                                                  []byte
		IssuedAt, DueAt                                                                                                                                  *time.Time
		CreatedAt                                                                                                                                        time.Time
	}
	if err := r.core.WithContext(ctx).Raw(`
SELECT i.invoice_no, i.order_no, COALESCE(i.shipment_no, '') AS shipment_no,
	COALESCE(i.customer_code, c.customer_code, '') AS customer_code,
	COALESCE(NULLIF(i.customer_name, ''), c.customer_name, i.customer_code, '') AS customer_name,
	COALESCE(i.bill_to_code, '') AS bill_to_code,
	COALESCE(i.sold_to_code, '') AS sold_to_code,
	COALESCE(i.ship_to_code, '') AS ship_to_code,
	i.currency_code, i.invoice_status, COALESCE(i.payment_terms, '') AS payment_terms,
	COALESCE(i.notes, '') AS notes, i.subtotal_amount, i.discount_amount, i.tax_amount,
	i.total_amount, i.paid_amount, COALESCE(i.billing_address, '{}'::jsonb) AS billing_address,
	COALESCE(i.shipping_address, '{}'::jsonb) AS shipping_address, i.issued_at, i.due_at, i.created_at
FROM oms.ar_invoices i
LEFT JOIN master.ms_customers c ON c.tenant_id = i.tenant_id AND c.id = i.customer_id
WHERE i.tenant_id = ? AND i.id = ?`, tenantID, invoiceID).Scan(&h).Error; err != nil {
		return domain.DocumentData{}, err
	}
	var lines []domain.DocumentLine
	if err := r.core.WithContext(ctx).Raw(`
SELECT line_no, COALESCE(product_code, '') AS product_code, COALESCE(description, '') AS description,
	COALESCE(uom, '') AS uom, invoiced_qty AS quantity, unit_price, discount_amount, tax_amount, line_total
FROM oms.ar_invoice_lines
WHERE tenant_id = ? AND ar_invoice_id = ?
ORDER BY line_no`, tenantID, invoiceID).Scan(&lines).Error; err != nil {
		return domain.DocumentData{}, err
	}
	invoiceDate := dateString(h.IssuedAt)
	if invoiceDate == "-" && !h.CreatedAt.IsZero() {
		invoiceDate = h.CreatedAt.UTC().Format("2006-01-02")
	}
	return domain.DocumentData{
		DocumentType: domain.TypeSalesInvoice,
		Title:        "AR Invoice",
		ReferenceNo:  h.InvoiceNo,
		PartyCode:    firstNonBlank(h.BillToCode, h.CustomerCode),
		PartyName:    firstNonBlank(h.CustomerName, h.CustomerCode),
		CurrencyCode: h.CurrencyCode,
		TotalAmount:  h.TotalAmount,
		Header: map[string]any{
			"company_name":        "WMS Billing",
			"company_tagline":     "Order-to-cash document",
			"company_footer":      "This AR Invoice is generated from approved OMS billing data.",
			"invoice_no":          h.InvoiceNo,
			"invoice_status":      h.InvoiceStatus,
			"customer_code":       h.CustomerCode,
			"customer_name":       firstNonBlank(h.CustomerName, h.CustomerCode),
			"bill_to":             firstNonBlank(h.BillToCode, h.CustomerCode),
			"sold_to":             emptyDash(h.SoldToCode),
			"ship_to":             firstNonBlank(h.ShipToCode, h.CustomerCode),
			"bill_to_address":     addressLines(h.BillingAddress),
			"ship_to_address":     addressLines(h.ShippingAddress),
			"sales_order":         h.OrderNo,
			"shipment_no":         emptyDash(h.ShipmentNo),
			"invoice_date":        invoiceDate,
			"due_date":            dateString(h.DueAt),
			"subtotal":            h.SubtotalAmount,
			"discount":            h.DiscountAmount,
			"tax":                 h.TaxAmount,
			"grand_total":         h.TotalAmount,
			"amount_words":        amountWords(h.CurrencyCode, h.TotalAmount),
			"payment_terms":       emptyDash(h.PaymentTerms),
			"payment_instruction": "Please pay according to the agreed payment terms and include the invoice number as payment reference.",
			"terms":               "Goods and services are billed according to the approved sales order, shipment confirmation, and commercial billing calculation.",
			"notes":               emptyDash(h.Notes),
			"paid":                h.PaidAmount,
		},
		Lines: lines,
	}, nil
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
	COALESCE(p.sku_name, '') AS description, COALESCE(p.uom, '') AS uom, pd.packed_qty AS quantity, 0 AS unit_price, 0 AS line_total
FROM wms.wms_packing_details pd
LEFT JOIN wms.wms_outbound_details od ON od.tenant_id = pd.tenant_id AND od.id = pd.outbound_detail_id
LEFT JOIN master.ms_products p ON p.tenant_id = pd.tenant_id AND p.id = od.product_id
WHERE pd.tenant_id = ? AND pd.packing_id = ?`, tenantID, packingID).Scan(&lines).Error; err != nil {
		return domain.DocumentData{}, err
	}
	return domain.DocumentData{DocumentType: domain.TypePackingList, Title: "Packing List", ReferenceNo: h.PackingNo, Header: map[string]any{"document_purpose": "Warehouse packing confirmation"}, Lines: lines}, nil
}

func firstNonBlank(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" && strings.TrimSpace(value) != "-" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func emptyDash(value string) string {
	if strings.TrimSpace(value) == "" {
		return "-"
	}
	return strings.TrimSpace(value)
}

func dateString(value *time.Time) string {
	if value == nil {
		return "-"
	}
	return value.UTC().Format("2006-01-02")
}

func addressLines(raw []byte) []string {
	if len(raw) == 0 || string(raw) == "{}" || string(raw) == "null" {
		return nil
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		text := strings.TrimSpace(string(raw))
		if text == "" || text == "{}" || text == "null" {
			return nil
		}
		return []string{text}
	}
	lines := make([]string, 0, 6)
	switch v := value.(type) {
	case map[string]any:
		for _, key := range []string{"name", "contact_name", "company", "address_line1", "address_line_1", "address1", "address", "street", "address_line2", "address_line_2", "address2", "city", "province", "state", "postal_code", "zip_code", "country", "phone"} {
			if text := strings.TrimSpace(fmt.Sprint(v[key])); text != "" && text != "<nil>" {
				lines = append(lines, text)
			}
		}
	case []any:
		for _, item := range v {
			if text := strings.TrimSpace(fmt.Sprint(item)); text != "" && text != "<nil>" {
				lines = append(lines, text)
			}
		}
	case string:
		for _, line := range strings.Split(v, "\n") {
			if text := strings.TrimSpace(line); text != "" {
				lines = append(lines, text)
			}
		}
	}
	if len(lines) == 0 {
		return nil
	}
	return lines
}

func amountWords(currency string, amount float64) string {
	whole := int64(math.Floor(amount + 0.00001))
	cents := int64(math.Round((amount - float64(whole)) * 100))
	if cents > 0 {
		return fmt.Sprintf("%s %s and %02d/100", strings.TrimSpace(currency), numberWords(whole), cents)
	}
	return fmt.Sprintf("%s %s only", strings.TrimSpace(currency), numberWords(whole))
}

func numberWords(n int64) string {
	if n == 0 {
		return "zero"
	}
	units := []string{"", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen"}
	tens := []string{"", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety"}
	var chunk func(int64) string
	chunk = func(v int64) string {
		parts := []string{}
		if v >= 100 {
			parts = append(parts, units[v/100]+" hundred")
			v %= 100
		}
		if v >= 20 {
			word := tens[v/10]
			if v%10 > 0 {
				word += "-" + units[v%10]
			}
			parts = append(parts, word)
		} else if v > 0 {
			parts = append(parts, units[v])
		}
		return strings.Join(parts, " ")
	}
	scales := []struct {
		value int64
		name  string
	}{
		{1_000_000_000, "billion"},
		{1_000_000, "million"},
		{1_000, "thousand"},
	}
	parts := []string{}
	for _, scale := range scales {
		if n >= scale.value {
			parts = append(parts, chunk(n/scale.value)+" "+scale.name)
			n %= scale.value
		}
	}
	if n > 0 {
		parts = append(parts, chunk(n))
	}
	return strings.Join(parts, " ")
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
