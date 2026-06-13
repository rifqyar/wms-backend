package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/supplierportal/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type Repository interface {
	GetDashboard(ctx context.Context, tenantID, supplierID uuid.UUID) (*domain.Dashboard, error)
	ListPurchaseOrders(ctx context.Context, tenantID, supplierID uuid.UUID, limit, offset int, status string) ([]domain.PurchaseOrder, int64, error)
	GetPurchaseOrder(ctx context.Context, tenantID, supplierID, poID uuid.UUID) (*domain.PurchaseOrder, error)
	ListASNs(ctx context.Context, tenantID, supplierID uuid.UUID, limit, offset int, status string) ([]domain.ASN, int64, error)
	CreateASN(ctx context.Context, tenantID, supplierID, userID uuid.UUID, input domain.CreateASNInput) (*domain.ASN, error)
	ListReceiving(ctx context.Context, tenantID, supplierID uuid.UUID, limit, offset int) ([]domain.Receiving, int64, error)
	ListReturns(ctx context.Context, tenantID, supplierID uuid.UUID, limit, offset int, status string) ([]domain.SupplierReturn, int64, error)
	GetPerformance(ctx context.Context, tenantID, supplierID uuid.UUID) (*domain.Performance, error)
	ListDocuments(ctx context.Context, tenantID, supplierID uuid.UUID, limit, offset int, documentType string) ([]domain.Document, int64, error)
	GetDocumentDownload(ctx context.Context, tenantID, supplierID, documentID uuid.UUID) (*domain.DocumentDownload, error)
	MarkDocumentDownloaded(ctx context.Context, tenantID, documentID, userID uuid.UUID) error
	ListAlerts(ctx context.Context, tenantID, supplierID uuid.UUID, limit, offset int, status string) ([]domain.PortalAlert, int64, error)
	ListNotifications(ctx context.Context, tenantID, userID uuid.UUID, limit, offset int, unreadOnly bool) ([]domain.PortalNotification, int64, error)
}

type supplierPortalRepository struct {
	coreDB     *gorm.DB
	platformDB *gorm.DB
	iamDB      *gorm.DB
}

func NewRepository(coreDB, platformDB *gorm.DB, iamDB ...*gorm.DB) Repository {
	var auditDB *gorm.DB
	if len(iamDB) > 0 {
		auditDB = iamDB[0]
	}
	return &supplierPortalRepository{coreDB: coreDB, platformDB: platformDB, iamDB: auditDB}
}

func (r *supplierPortalRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.coreDB)
}

func (r *supplierPortalRepository) GetDashboard(ctx context.Context, tenantID, supplierID uuid.UUID) (*domain.Dashboard, error) {
	db := r.db(ctx).WithContext(ctx)
	result := &domain.Dashboard{GeneratedAt: time.Now().UTC()}
	if err := db.Raw(`
		SELECT
			COUNT(*) FILTER (WHERE po_status NOT IN (4, 5)) AS open_purchase_orders,
			COUNT(*) FILTER (WHERE EXISTS (
				SELECT 1 FROM wms.wms_asn a
				WHERE a.tenant_id = po.tenant_id AND a.supplier_id = po.supplier_id AND a.asn_status IN (0, 1)
			)) AS pending_asn
		FROM oms.oms_purchase_orders po
		WHERE po.tenant_id = ? AND po.supplier_id = ?
	`, tenantID, supplierID).Scan(result).Error; err != nil {
		return nil, err
	}
	if err := db.Raw(`
		SELECT COUNT(*)
		FROM wms.wms_inbound_headers
		WHERE tenant_id = ? AND supplier_id = ? AND inbound_status IN (1, 2, 3, 4)
	`, tenantID, supplierID).Scan(&result.InboundSchedule).Error; err != nil {
		return nil, err
	}
	if err := db.Raw(`
		SELECT COUNT(*)
		FROM oms.oms_return_orders
		WHERE tenant_id = ? AND supplier_id = ? AND return_type = 2
	`, tenantID, supplierID).Scan(&result.SupplierReturns).Error; err != nil {
		return nil, err
	}
	perf, err := r.GetPerformance(ctx, tenantID, supplierID)
	if err != nil {
		return nil, err
	}
	result.PerformanceScore = (perf.OnTimeDeliveryPct + perf.ASNAccuracyPct + perf.FillRatePct + perf.AcceptanceRatePct - perf.DefectRatePct) / 4
	result.RecentActivity, err = r.listRecentActivity(ctx, tenantID, supplierID, 8)
	return result, err
}

func (r *supplierPortalRepository) ListPurchaseOrders(ctx context.Context, tenantID, supplierID uuid.UUID, limit, offset int, status string) ([]domain.PurchaseOrder, int64, error) {
	db := r.db(ctx).WithContext(ctx)
	q := db.Table("oms.oms_purchase_orders AS po").Where("po.tenant_id = ? AND po.supplier_id = ?", tenantID, supplierID)
	if status != "" {
		q = q.Where("po.po_status = ?", status)
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []domain.PurchaseOrder
	err := q.Select(`
			po.id, po.po_no, po.po_status, ` + poStatusCase("po.po_status") + ` AS po_status_name,
			po.warehouse_id, po.order_date, po.expected_arrival_date,
			COUNT(pod.id) AS total_lines,
			COALESCE(SUM(pod.ordered_qty), 0) AS ordered_qty,
			COALESCE(SUM(pod.received_qty), 0) AS received_qty,
			COALESCE(SUM(GREATEST(pod.ordered_qty - pod.received_qty, 0)), 0) AS open_qty,
			COALESCE(SUM(pod.ordered_qty * pod.unit_price), 0) AS order_value
		`).
		Joins("LEFT JOIN oms.oms_purchase_order_details pod ON pod.tenant_id = po.tenant_id AND pod.purchase_order_id = po.id").
		Group("po.id").
		Order("po.created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&rows).Error
	return rows, total, err
}

func (r *supplierPortalRepository) GetPurchaseOrder(ctx context.Context, tenantID, supplierID, poID uuid.UUID) (*domain.PurchaseOrder, error) {
	if err := r.assertPOBelongsToSupplier(ctx, tenantID, supplierID, poID); err != nil {
		return nil, err
	}
	rows, _, err := r.ListPurchaseOrders(ctx, tenantID, supplierID, 1, 0, "")
	if err != nil {
		return nil, err
	}
	var po domain.PurchaseOrder
	for _, row := range rows {
		if row.ID == poID {
			po = row
			break
		}
	}
	if po.ID == uuid.Nil {
		if err := r.db(ctx).WithContext(ctx).Raw(`
			SELECT po.id, po.po_no, po.po_status, `+poStatusCase("po.po_status")+` AS po_status_name,
				po.warehouse_id, po.order_date, po.expected_arrival_date,
				COUNT(pod.id) AS total_lines,
				COALESCE(SUM(pod.ordered_qty), 0) AS ordered_qty,
				COALESCE(SUM(pod.received_qty), 0) AS received_qty,
				COALESCE(SUM(GREATEST(pod.ordered_qty - pod.received_qty, 0)), 0) AS open_qty,
				COALESCE(SUM(pod.ordered_qty * pod.unit_price), 0) AS order_value
			FROM oms.oms_purchase_orders po
			LEFT JOIN oms.oms_purchase_order_details pod ON pod.tenant_id = po.tenant_id AND pod.purchase_order_id = po.id
			WHERE po.tenant_id = ? AND po.supplier_id = ? AND po.id = ?
			GROUP BY po.id
		`, tenantID, supplierID, poID).Scan(&po).Error; err != nil {
			return nil, err
		}
	}
	var lines []domain.POLine
	if err := r.db(ctx).WithContext(ctx).Raw(`
		SELECT pod.id, pod.line_no, pod.product_id, COALESCE(p.sku_code, '') AS sku_code,
			COALESCE(p.sku_name, '') AS sku_name, pod.ordered_qty, pod.received_qty,
			GREATEST(pod.ordered_qty - pod.received_qty, 0) AS open_qty,
			pod.unit_price, pod.line_status
		FROM oms.oms_purchase_order_details pod
		LEFT JOIN master.ms_products p ON p.tenant_id = pod.tenant_id AND p.id = pod.product_id
		WHERE pod.tenant_id = ? AND pod.purchase_order_id = ?
		ORDER BY pod.line_no
	`, tenantID, poID).Scan(&lines).Error; err != nil {
		return nil, err
	}
	po.Lines = lines
	return &po, nil
}

func (r *supplierPortalRepository) ListASNs(ctx context.Context, tenantID, supplierID uuid.UUID, limit, offset int, status string) ([]domain.ASN, int64, error) {
	db := r.db(ctx).WithContext(ctx)
	q := db.Table("wms.wms_asn AS a").Where("a.tenant_id = ? AND a.supplier_id = ?", tenantID, supplierID)
	if status != "" {
		q = q.Where("a.asn_status = ?", status)
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []domain.ASN
	err := q.Select(`
			a.id, a.asn_no, a.warehouse_id, a.expected_arrival, a.asn_status,
			` + asnStatusCase("a.asn_status") + ` AS asn_status_name,
			NULLIF(a.extension_data->>'purchase_order_id', '')::uuid AS purchase_order_id,
			COALESCE(po.po_no, '') AS po_no,
			COALESCE(a.extension_data->>'carrier', '') AS carrier,
			COALESCE(a.extension_data->>'vehicle', '') AS vehicle,
			COALESCE(a.extension_data->>'driver', '') AS driver,
			a.created_at
		`).
		Joins("LEFT JOIN oms.oms_purchase_orders po ON po.tenant_id = a.tenant_id AND po.id = NULLIF(a.extension_data->>'purchase_order_id', '')::uuid").
		Order("a.created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&rows).Error
	return rows, total, err
}

func (r *supplierPortalRepository) CreateASN(ctx context.Context, tenantID, supplierID, userID uuid.UUID, input domain.CreateASNInput) (*domain.ASN, error) {
	po, err := r.GetPurchaseOrder(ctx, tenantID, supplierID, input.PurchaseOrderID)
	if err != nil {
		return nil, err
	}
	if len(input.Items) == 0 {
		return nil, apperr.ErrBadRequest("ASN must have at least one item")
	}
	if po.WarehouseID == nil {
		return nil, apperr.ErrBadRequest("purchase order must have a warehouse before ASN submission")
	}
	for _, item := range input.Items {
		if item.ExpectedQty <= 0 {
			return nil, apperr.ErrBadRequest("expected_qty must be greater than zero for every ASN item")
		}
		if err := r.assertPOItem(ctx, tenantID, input.PurchaseOrderID, item.ProductID, item.ExpectedQty); err != nil {
			return nil, err
		}
	}
	now := time.Now().UTC()
	asnID := uuid.New()
	asnNo := fmt.Sprintf("ASN-%s-%05d", now.Format("20060102"), now.Nanosecond()%100000)
	extensionData := map[string]any{
		"purchase_order_id": input.PurchaseOrderID,
		"carrier":           input.Carrier,
		"vehicle":           input.Vehicle,
		"driver":            input.Driver,
		"items":             input.Items,
		"documents":         input.DocumentIDs,
	}
	payload, _ := json.Marshal(extensionData)
	if err := r.db(ctx).WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`
			INSERT INTO wms.wms_asn (
				id, tenant_id, warehouse_id, asn_no, supplier_id, expected_arrival, asn_status, extension_data, created_at
			) VALUES (?, ?, ?, ?, ?, ?, 1, ?::jsonb, ?)
		`, asnID, tenantID, *po.WarehouseID, asnNo, supplierID, input.ExpectedArrival, string(payload), now).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return nil, err
	}
	r.audit(ctx, &tenantID, &userID, "SupplierASNSubmitted", "ASN", &asnID, map[string]any{
		"supplier_id": supplierID,
		"asn_no":      asnNo,
		"po_id":       input.PurchaseOrderID,
	})
	r.outbox(ctx, tenantID, "ASN", asnID, "SupplierASNSubmitted", map[string]any{
		"tenant_id":   tenantID,
		"supplier_id": supplierID,
		"asn_id":      asnID,
		"asn_no":      asnNo,
		"po_id":       input.PurchaseOrderID,
	})
	return r.getASN(ctx, tenantID, supplierID, asnID)
}

func (r *supplierPortalRepository) ListReceiving(ctx context.Context, tenantID, supplierID uuid.UUID, limit, offset int) ([]domain.Receiving, int64, error) {
	db := r.db(ctx).WithContext(ctx)
	q := db.Table("wms.wms_receiving AS rcv").
		Joins("JOIN wms.wms_inbound_headers ih ON ih.tenant_id = rcv.tenant_id AND ih.id = rcv.inbound_header_id").
		Where("rcv.tenant_id = ? AND ih.supplier_id = ?", tenantID, supplierID)
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []domain.Receiving
	err := q.Select(`
			rcv.id, rcv.receiving_no, ih.purchase_order_id, COALESCE(po.po_no, '') AS po_no,
			ih.id AS inbound_id, ih.inbound_no, rcv.warehouse_id, rcv.receiving_status,
			CASE rcv.receiving_status WHEN 0 THEN 'PENDING' WHEN 1 THEN 'PARTIAL' WHEN 2 THEN 'COMPLETED' ELSE 'UNKNOWN' END AS receiving_status_name,
			COALESCE(SUM(idt.expected_qty), 0) AS expected_qty,
			COALESCE(SUM(rd.received_qty), 0) AS accepted_qty,
			COALESCE(SUM(rd.rejected_qty + rd.damaged_qty), 0) AS rejected_qty,
			GREATEST(COALESCE(SUM(idt.expected_qty), 0) - COALESCE(SUM(rd.received_qty), 0), 0) AS pending_qty,
			CASE WHEN COALESCE(SUM(rd.rejected_qty + rd.damaged_qty), 0) > 0 THEN 'FAILED' WHEN rcv.receiving_status = 2 THEN 'PASSED' ELSE 'PENDING' END AS inspection_status,
			rcv.received_at, rcv.created_at
		`).
		Joins("LEFT JOIN oms.oms_purchase_orders po ON po.tenant_id = ih.tenant_id AND po.id = ih.purchase_order_id").
		Joins("LEFT JOIN wms.wms_inbound_details idt ON idt.tenant_id = ih.tenant_id AND idt.inbound_header_id = ih.id").
		Joins("LEFT JOIN wms.wms_receiving_details rd ON rd.tenant_id = rcv.tenant_id AND rd.receiving_id = rcv.id").
		Group("rcv.id, ih.id, po.po_no").
		Order("rcv.created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&rows).Error
	return rows, total, err
}

func (r *supplierPortalRepository) ListReturns(ctx context.Context, tenantID, supplierID uuid.UUID, limit, offset int, status string) ([]domain.SupplierReturn, int64, error) {
	db := r.db(ctx).WithContext(ctx)
	q := db.Table("oms.oms_return_orders AS ro").
		Where("ro.tenant_id = ? AND ro.supplier_id = ? AND ro.return_type = 2", tenantID, supplierID)
	if status != "" {
		q = q.Where("ro.return_status = ?", status)
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []domain.SupplierReturn
	err := q.Select(`
			ro.id, ro.return_no, ro.return_status, ` + rmaStatusCase("ro.return_status") + ` AS return_status_name,
			ro.purchase_order_id, COALESCE(po.po_no, '') AS po_no,
			COALESCE(ro.tracking_number, '') AS shipment_no,
			CASE WHEN COALESCE(SUM(rod.rejected_qty), 0) > 0 THEN 'FAILED' WHEN ro.return_status IN (7, 9) THEN 'PASSED' ELSE 'PENDING' END AS inspection_result,
			COALESCE(ro.disposition, '') AS disposition,
			ro.created_at
		`).
		Joins("LEFT JOIN oms.oms_purchase_orders po ON po.tenant_id = ro.tenant_id AND po.id = ro.purchase_order_id").
		Joins("LEFT JOIN oms.oms_return_order_details rod ON rod.tenant_id = ro.tenant_id AND rod.return_order_id = ro.id").
		Group("ro.id, po.po_no").
		Order("ro.created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&rows).Error
	return rows, total, err
}

func (r *supplierPortalRepository) GetPerformance(ctx context.Context, tenantID, supplierID uuid.UUID) (*domain.Performance, error) {
	var p domain.Performance
	err := r.db(ctx).WithContext(ctx).Raw(`
		WITH po AS (
			SELECT *
			FROM oms.oms_purchase_orders
			WHERE tenant_id = ? AND supplier_id = ?
		), qty AS (
			SELECT COALESCE(SUM(pod.ordered_qty), 0) AS ordered_qty, COALESCE(SUM(pod.received_qty), 0) AS received_qty
			FROM oms.oms_purchase_order_details pod
			JOIN po ON po.tenant_id = pod.tenant_id AND po.id = pod.purchase_order_id
		), rcv AS (
			SELECT
				COALESCE(SUM(rd.received_qty), 0) AS accepted_qty,
				COALESCE(SUM(rd.rejected_qty + rd.damaged_qty), 0) AS rejected_qty
			FROM wms.wms_receiving_details rd
			JOIN wms.wms_receiving r ON r.tenant_id = rd.tenant_id AND r.id = rd.receiving_id
			JOIN wms.wms_inbound_headers ih ON ih.tenant_id = r.tenant_id AND ih.id = r.inbound_header_id
			WHERE ih.tenant_id = ? AND ih.supplier_id = ?
		)
		SELECT
			COALESCE(AVG(CASE WHEN expected_arrival_date IS NULL OR po_status < 4 THEN NULL WHEN expected_arrival_date >= COALESCE(approved_at, order_date) THEN 100 ELSE 0 END), 100) AS on_time_delivery_pct,
			COALESCE((SELECT CASE WHEN COUNT(*) = 0 THEN 100 ELSE 100 END FROM wms.wms_asn WHERE tenant_id = ? AND supplier_id = ?), 100) AS asn_accuracy_pct,
			CASE WHEN (SELECT ordered_qty FROM qty) = 0 THEN 100 ELSE (SELECT received_qty FROM qty) / (SELECT ordered_qty FROM qty) * 100 END AS fill_rate_pct,
			CASE WHEN (SELECT accepted_qty + rejected_qty FROM rcv) = 0 THEN 0 ELSE (SELECT rejected_qty FROM rcv) / (SELECT accepted_qty + rejected_qty FROM rcv) * 100 END AS defect_rate_pct,
			COALESCE(AVG(EXTRACT(EPOCH FROM (COALESCE(expected_arrival_date, order_date) - order_date)) / 86400), 0) AS avg_lead_time_days,
			CASE WHEN (SELECT accepted_qty + rejected_qty FROM rcv) = 0 THEN 100 ELSE (SELECT accepted_qty FROM rcv) / (SELECT accepted_qty + rejected_qty FROM rcv) * 100 END AS acceptance_rate_pct
		FROM po
	`, tenantID, supplierID, tenantID, supplierID, tenantID, supplierID).Scan(&p).Error
	return &p, err
}

func (r *supplierPortalRepository) ListDocuments(ctx context.Context, tenantID, supplierID uuid.UUID, limit, offset int, documentType string) ([]domain.Document, int64, error) {
	where := "gd.tenant_id = ?"
	args := []any{tenantID}
	if documentType != "" {
		where += " AND gd.document_type = ?"
		args = append(args, documentType)
	}
	var candidates []domain.Document
	err := r.platformDB.WithContext(ctx).Raw(`
		SELECT gd.id, COALESCE(gd.document_type, '') AS document_type, COALESCE(gd.document_no, '') AS document_no,
			COALESCE(gd.reference_type, '') AS reference_type,
			COALESCE(gd.reference_id, '00000000-0000-0000-0000-000000000000'::uuid) AS reference_id,
			COALESCE(f.file_name, '') AS file_name, COALESCE(f.mime_type, '') AS mime_type,
			COALESCE(f.file_size, 0) AS file_size, COALESCE(gd.generation_status, '') AS generation_status,
			gd.generated_at, gd.downloaded_at
		FROM document.generated_documents gd
		LEFT JOIN document.files f ON f.tenant_id = gd.tenant_id AND f.id = gd.file_id
		WHERE `+where+`
		ORDER BY gd.generated_at DESC
	`, args...).Scan(&candidates).Error
	if err != nil {
		return nil, 0, err
	}
	filtered := make([]domain.Document, 0, len(candidates))
	for _, candidate := range candidates {
		ok, err := r.documentBelongsToSupplier(ctx, tenantID, supplierID, candidate.ReferenceType, candidate.ReferenceID)
		if err != nil {
			return nil, 0, err
		}
		if ok {
			filtered = append(filtered, candidate)
		}
	}
	total := int64(len(filtered))
	if offset >= len(filtered) {
		return []domain.Document{}, total, nil
	}
	end := offset + limit
	if end > len(filtered) {
		end = len(filtered)
	}
	return filtered[offset:end], total, nil
}

func (r *supplierPortalRepository) GetDocumentDownload(ctx context.Context, tenantID, supplierID, documentID uuid.UUID) (*domain.DocumentDownload, error) {
	var row struct {
		domain.Document
		FilePath string
	}
	err := r.platformDB.WithContext(ctx).Raw(`
		SELECT gd.id, COALESCE(gd.document_type, '') AS document_type, COALESCE(gd.document_no, '') AS document_no,
			COALESCE(gd.reference_type, '') AS reference_type,
			COALESCE(gd.reference_id, '00000000-0000-0000-0000-000000000000'::uuid) AS reference_id,
			COALESCE(f.file_name, '') AS file_name, COALESCE(f.mime_type, 'application/pdf') AS mime_type,
			COALESCE(f.file_size, 0) AS file_size, COALESCE(gd.generation_status, '') AS generation_status,
			gd.generated_at, gd.downloaded_at, COALESCE(f.file_path, '') AS file_path
		FROM document.generated_documents gd
		LEFT JOIN document.files f ON f.tenant_id = gd.tenant_id AND f.id = gd.file_id
		WHERE gd.tenant_id = ? AND gd.id = ?
	`, tenantID, documentID).Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.ID == uuid.Nil {
		return nil, apperr.ErrNotFound("document")
	}
	ok, err := r.documentBelongsToSupplier(ctx, tenantID, supplierID, row.ReferenceType, row.ReferenceID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, apperr.ErrForbidden("document does not belong to this supplier account")
	}
	if row.GenerationStatus != "COMPLETED" || row.FilePath == "" {
		return nil, apperr.ErrConflict("document is not ready for download")
	}
	return &domain.DocumentDownload{Document: row.Document, FilePath: row.FilePath, FileName: row.FileName, MimeType: row.MimeType}, nil
}

func (r *supplierPortalRepository) MarkDocumentDownloaded(ctx context.Context, tenantID, documentID, userID uuid.UUID) error {
	if err := r.platformDB.WithContext(ctx).Exec(`
		UPDATE document.generated_documents
		SET downloaded_at = NOW(), downloaded_by = ?, updated_at = NOW()
		WHERE tenant_id = ? AND id = ?
	`, userID, tenantID, documentID).Error; err != nil {
		return err
	}
	r.audit(ctx, &tenantID, &userID, "SupplierDocumentDownloaded", "GeneratedDocument", &documentID, map[string]any{"portal": "supplier"})
	r.outbox(ctx, tenantID, "GeneratedDocument", documentID, "SupplierDocumentDownloaded", map[string]any{
		"tenant_id": tenantID, "document_id": documentID, "downloaded_by": userID, "portal": "supplier",
	})
	return nil
}

func (r *supplierPortalRepository) ListAlerts(ctx context.Context, tenantID, supplierID uuid.UUID, limit, offset int, status string) ([]domain.PortalAlert, int64, error) {
	q := r.db(ctx).WithContext(ctx).Table("projection.alerts").
		Where(`
			tenant_id = ? AND (
				metadata->>'supplier_id' = ?
				OR entity_id IN (SELECT id::text FROM oms.oms_purchase_orders WHERE tenant_id = ? AND supplier_id = ?)
				OR entity_id IN (SELECT id::text FROM wms.wms_asn WHERE tenant_id = ? AND supplier_id = ?)
				OR entity_id IN (SELECT id::text FROM wms.wms_inbound_headers WHERE tenant_id = ? AND supplier_id = ?)
			)
		`, tenantID, supplierID.String(), tenantID, supplierID, tenantID, supplierID, tenantID, supplierID)
	if status != "" {
		q = q.Where("status = ?", status)
	} else {
		q = q.Where("status IN ?", []string{"OPEN", "ACKNOWLEDGED"})
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []domain.PortalAlert
	err := q.Select("id, alert_type, severity, entity_type, entity_id, title, description, status, created_at, last_triggered_at, occurrence_count").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&rows).Error
	return rows, total, err
}

func (r *supplierPortalRepository) ListNotifications(ctx context.Context, tenantID, userID uuid.UUID, limit, offset int, unreadOnly bool) ([]domain.PortalNotification, int64, error) {
	q := r.platformDB.WithContext(ctx).Table("notification.push_notifications").Where("tenant_id = ? AND user_id = ?", tenantID, userID)
	if unreadOnly {
		q = q.Where("is_read = FALSE")
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []domain.PortalNotification
	err := q.Select("id, title, message, is_read, created_at").Order("created_at DESC").Limit(limit).Offset(offset).Scan(&rows).Error
	return rows, total, err
}

func (r *supplierPortalRepository) getASN(ctx context.Context, tenantID, supplierID, asnID uuid.UUID) (*domain.ASN, error) {
	var row domain.ASN
	err := r.db(ctx).WithContext(ctx).Raw(`
		SELECT a.id, a.asn_no, a.warehouse_id, a.expected_arrival, a.asn_status,
			`+asnStatusCase("a.asn_status")+` AS asn_status_name,
			NULLIF(a.extension_data->>'purchase_order_id', '')::uuid AS purchase_order_id,
			COALESCE(po.po_no, '') AS po_no,
			COALESCE(a.extension_data->>'carrier', '') AS carrier,
			COALESCE(a.extension_data->>'vehicle', '') AS vehicle,
			COALESCE(a.extension_data->>'driver', '') AS driver,
			a.created_at
		FROM wms.wms_asn a
		LEFT JOIN oms.oms_purchase_orders po ON po.tenant_id = a.tenant_id AND po.id = NULLIF(a.extension_data->>'purchase_order_id', '')::uuid
		WHERE a.tenant_id = ? AND a.supplier_id = ? AND a.id = ?
	`, tenantID, supplierID, asnID).Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.ID == uuid.Nil {
		return nil, apperr.ErrNotFound("ASN")
	}
	return &row, nil
}

func (r *supplierPortalRepository) assertPOBelongsToSupplier(ctx context.Context, tenantID, supplierID, poID uuid.UUID) error {
	var count int64
	err := r.db(ctx).WithContext(ctx).Table("oms.oms_purchase_orders").
		Where("tenant_id = ? AND supplier_id = ? AND id = ?", tenantID, supplierID, poID).
		Count(&count).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return apperr.ErrNotFound("purchase order")
	}
	if err != nil {
		return err
	}
	if count == 0 {
		return apperr.ErrForbidden("purchase order does not belong to this supplier account")
	}
	return nil
}

func (r *supplierPortalRepository) assertPOItem(ctx context.Context, tenantID, poID, productID uuid.UUID, expectedQty float64) error {
	var row struct{ OpenQty float64 }
	err := r.db(ctx).WithContext(ctx).Table("oms.oms_purchase_order_details").
		Select("COALESCE(SUM(GREATEST(ordered_qty - received_qty, 0)), 0) AS open_qty").
		Where("tenant_id = ? AND purchase_order_id = ? AND product_id = ?", tenantID, poID, productID).
		Scan(&row).Error
	if err != nil {
		return err
	}
	if row.OpenQty <= 0 {
		return apperr.ErrBadRequest("ASN item product is not open on the purchase order")
	}
	if expectedQty > row.OpenQty {
		return apperr.ErrBadRequest("ASN item expected_qty cannot exceed open purchase order quantity")
	}
	return nil
}

func (r *supplierPortalRepository) documentBelongsToSupplier(ctx context.Context, tenantID, supplierID uuid.UUID, referenceType string, referenceID uuid.UUID) (bool, error) {
	var count int64
	switch referenceType {
	case "PURCHASE_ORDER", "PO":
		err := r.db(ctx).WithContext(ctx).Table("oms.oms_purchase_orders").
			Where("tenant_id = ? AND id = ? AND supplier_id = ?", tenantID, referenceID, supplierID).
			Count(&count).Error
		return count > 0, err
	case "RECEIVING":
		err := r.db(ctx).WithContext(ctx).Table("wms.wms_receiving AS rcv").
			Joins("JOIN wms.wms_inbound_headers ih ON ih.tenant_id = rcv.tenant_id AND ih.id = rcv.inbound_header_id").
			Where("rcv.tenant_id = ? AND rcv.id = ? AND ih.supplier_id = ?", tenantID, referenceID, supplierID).
			Count(&count).Error
		return count > 0, err
	case "SUPPLIER_RETURN":
		err := r.db(ctx).WithContext(ctx).Table("oms.oms_return_orders").
			Where("tenant_id = ? AND id = ? AND supplier_id = ? AND return_type = 2", tenantID, referenceID, supplierID).
			Count(&count).Error
		return count > 0, err
	default:
		return false, nil
	}
}

func (r *supplierPortalRepository) listRecentActivity(ctx context.Context, tenantID, supplierID uuid.UUID, limit int) ([]domain.ActivityItem, error) {
	var rows []domain.ActivityItem
	err := r.db(ctx).WithContext(ctx).Raw(`
		SELECT * FROM (
			SELECT po.id::text AS id, 'PURCHASE_ORDER' AS type, 'Purchase order ' || po.po_no AS title,
				'PO status is ' || `+poStatusCase("po.po_status")+` AS description, po.po_status::text AS status, po.created_at AS occurred_at
			FROM oms.oms_purchase_orders po
			WHERE po.tenant_id = ? AND po.supplier_id = ?
			UNION ALL
			SELECT a.id::text AS id, 'ASN' AS type, 'ASN ' || a.asn_no AS title,
				'ASN status is ' || `+asnStatusCase("a.asn_status")+` AS description, a.asn_status::text AS status, a.created_at AS occurred_at
			FROM wms.wms_asn a
			WHERE a.tenant_id = ? AND a.supplier_id = ?
		) activity
		ORDER BY occurred_at DESC
		LIMIT ?
	`, tenantID, supplierID, tenantID, supplierID, limit).Scan(&rows).Error
	return rows, err
}

func (r *supplierPortalRepository) audit(ctx context.Context, tenantID *uuid.UUID, userID *uuid.UUID, action, entityType string, entityID *uuid.UUID, payload map[string]any) {
	if r.iamDB == nil {
		return
	}
	body, _ := json.Marshal(payload)
	_ = r.iamDB.WithContext(ctx).Exec(`
		INSERT INTO audit.audit_logs (id, tenant_id, user_id, action_type, entity_type, entity_id, new_values, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?::jsonb, NOW())
	`, uuid.New(), tenantID, userID, action, entityType, entityID, string(body)).Error
}

func (r *supplierPortalRepository) outbox(ctx context.Context, tenantID uuid.UUID, aggregateType string, aggregateID uuid.UUID, eventType string, payload map[string]any) {
	body, _ := json.Marshal(payload)
	_ = r.db(ctx).WithContext(ctx).Exec(`
		INSERT INTO integration.integration_outbox (id, tenant_id, aggregate_type, aggregate_id, event_type, event_payload, publish_status, retry_count, created_at)
		VALUES (?, ?, ?, ?, ?, ?::jsonb, 0, 0, NOW())
	`, uuid.New(), tenantID, aggregateType, aggregateID, eventType, string(body)).Error
}

func poStatusCase(column string) string {
	return `CASE ` + column + `
		WHEN 0 THEN 'OPEN'
		WHEN 1 THEN 'OPEN'
		WHEN 2 THEN 'APPROVED'
		WHEN 3 THEN 'PARTIALLY_RECEIVED'
		WHEN 4 THEN 'RECEIVED'
		WHEN 5 THEN 'CANCELLED'
		ELSE 'UNKNOWN'
	END`
}

func asnStatusCase(column string) string {
	return `CASE ` + column + `
		WHEN 0 THEN 'DRAFT'
		WHEN 1 THEN 'SUBMITTED'
		WHEN 2 THEN 'ARRIVED'
		WHEN 3 THEN 'CANCELLED'
		ELSE 'UNKNOWN'
	END`
}

func rmaStatusCase(column string) string {
	return `CASE ` + column + `
		WHEN 0 THEN 'REQUESTED'
		WHEN 1 THEN 'PENDING_APPROVAL'
		WHEN 2 THEN 'APPROVED'
		WHEN 3 THEN 'IN_TRANSIT'
		WHEN 4 THEN 'RECEIVED'
		WHEN 5 THEN 'INSPECTION'
		WHEN 6 THEN 'PARTIALLY_ACCEPTED'
		WHEN 7 THEN 'ACCEPTED'
		WHEN 8 THEN 'REJECTED'
		WHEN 9 THEN 'COMPLETED'
		WHEN 10 THEN 'CANCELLED'
		ELSE 'UNKNOWN'
	END`
}
