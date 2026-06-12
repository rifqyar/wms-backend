package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/customerportal/domain"
	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	omsdomain "github.com/rifqyar/wms-backend/internal/oms/domain"
	wmsdomain "github.com/rifqyar/wms-backend/internal/wms/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type Repository interface {
	GetDashboard(ctx context.Context, tenantID, customerID uuid.UUID) (*domain.Dashboard, error)
	ListOrders(ctx context.Context, tenantID, customerID uuid.UUID, limit, offset int, status *omsdomain.OrderStatus) ([]domain.OrderSummary, int64, error)
	GetOrder(ctx context.Context, tenantID, customerID, orderID uuid.UUID) (*domain.OrderDetail, error)
	ListShipments(ctx context.Context, tenantID, customerID uuid.UUID, limit, offset int, status *wmsdomain.WmsShipmentStatus) ([]domain.Shipment, int64, error)
	GetInventory(ctx context.Context, tenantID, customerID uuid.UUID) (*domain.InventorySummary, error)
	ListInventoryBySKU(ctx context.Context, tenantID, customerID uuid.UUID, limit, offset int) ([]domain.InventorySKU, int64, error)
	ListInvoices(ctx context.Context, tenantID, customerID uuid.UUID, limit, offset int, status string) ([]domain.CustomerInvoice, int64, error)
	ListDocuments(ctx context.Context, tenantID, customerID uuid.UUID, limit, offset int, documentType string) ([]domain.CustomerDocument, int64, error)
	GetDocumentDownload(ctx context.Context, tenantID, customerID, documentID uuid.UUID) (*domain.CustomerDocumentDownload, error)
	MarkDocumentDownloaded(ctx context.Context, tenantID, documentID, userID uuid.UUID) error
}

type customerPortalRepository struct {
	coreDB     *gorm.DB
	platformDB *gorm.DB
}

func NewRepository(coreDB, platformDB *gorm.DB) Repository {
	return &customerPortalRepository{coreDB: coreDB, platformDB: platformDB}
}

func (r *customerPortalRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.coreDB)
}

func (r *customerPortalRepository) GetDashboard(ctx context.Context, tenantID, customerID uuid.UUID) (*domain.Dashboard, error) {
	db := r.db(ctx).WithContext(ctx)
	var result domain.Dashboard
	if err := db.Raw(`
		SELECT
			COUNT(*) FILTER (WHERE order_status NOT IN (?, ?, ?)) AS open_orders,
			COUNT(*) FILTER (WHERE order_status IN (?, ?)) AS delivered_orders,
			COUNT(*) FILTER (WHERE order_status = ? OR EXISTS (
				SELECT 1 FROM oms.oms_sales_order_details sod
				WHERE sod.tenant_id = so.tenant_id
				  AND sod.sales_order_id = so.id
				  AND sod.backorder_qty > 0
			)) AS backorders
		FROM oms.oms_sales_orders so
		WHERE so.tenant_id = ? AND so.customer_id = ?
	`,
		omsdomain.OrderStatusCompleted,
		omsdomain.OrderStatusCancelled,
		omsdomain.OrderStatusDelivered,
		omsdomain.OrderStatusDelivered,
		omsdomain.OrderStatusCompleted,
		omsdomain.OrderStatusBackordered,
		tenantID,
		customerID,
	).Scan(&result).Error; err != nil {
		return nil, err
	}

	if err := db.Raw(`
		SELECT COUNT(*)
		FROM wms.wms_shipments s
		JOIN wms.wms_outbound_headers oh
		  ON oh.tenant_id = s.tenant_id AND oh.id = s.outbound_header_id
		WHERE s.tenant_id = ?
		  AND oh.customer_id = ?
		  AND s.shipment_status NOT IN (?, ?, ?)
	`,
		tenantID,
		customerID,
		wmsdomain.WmsShipmentStatusDelivered,
		wmsdomain.WmsShipmentStatusClosed,
		wmsdomain.WmsShipmentStatusCancelled,
	).Scan(&result.PendingShipments).Error; err != nil {
		return nil, err
	}

	if err := db.Raw(`
		SELECT
			COUNT(*) FILTER (WHERE invoice_status NOT IN ('PAID', 'CANCELLED')) AS open_invoices,
			COALESCE(SUM(GREATEST(total_amount - paid_amount, 0)) FILTER (WHERE invoice_status NOT IN ('PAID', 'CANCELLED')), 0) AS outstanding_balance
		FROM oms.ar_invoices
		WHERE tenant_id = ? AND customer_id = ?
	`, tenantID, customerID).Scan(&result).Error; err != nil {
		return nil, err
	}

	activity, err := r.listRecentActivity(ctx, tenantID, customerID, 8)
	if err != nil {
		return nil, err
	}
	result.RecentActivity = activity
	result.GeneratedAt = time.Now().UTC()
	return &result, nil
}

func (r *customerPortalRepository) ListOrders(ctx context.Context, tenantID, customerID uuid.UUID, limit, offset int, status *omsdomain.OrderStatus) ([]domain.OrderSummary, int64, error) {
	db := r.db(ctx).WithContext(ctx)
	q := db.Table("oms.oms_sales_orders AS so").
		Where("so.tenant_id = ? AND so.customer_id = ?", tenantID, customerID)
	if status != nil {
		q = q.Where("so.order_status = ?", *status)
	}

	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []domain.OrderSummary
	err := q.Select(`
			so.id,
			so.order_no,
			so.order_status,
			CASE so.order_status
				WHEN 0 THEN 'DRAFT'
				WHEN 1 THEN 'SUBMITTED'
				WHEN 2 THEN 'APPROVED'
				WHEN 3 THEN 'ALLOCATED'
				WHEN 4 THEN 'PARTIALLY_ALLOCATED'
				WHEN 5 THEN 'PICKING'
				WHEN 6 THEN 'PACKING'
				WHEN 7 THEN 'SHIPPED'
				WHEN 8 THEN 'PARTIALLY_SHIPPED'
				WHEN 9 THEN 'COMPLETED'
				WHEN 10 THEN 'CANCELLED'
				WHEN 11 THEN 'ON_HOLD'
				WHEN 12 THEN 'RETURNED'
				WHEN 13 THEN 'DELIVERED'
				WHEN 14 THEN 'PARTIALLY_DELIVERED'
				WHEN 15 THEN 'BACKORDERED'
				ELSE 'UNKNOWN'
			END AS order_status_name,
			so.order_date,
			so.requested_ship_date,
			so.warehouse_id,
			COUNT(sod.id) AS total_lines,
			COALESCE(SUM(sod.ordered_qty), 0) AS ordered_qty,
			COALESCE(SUM(sod.allocated_qty), 0) AS allocated_qty,
			COALESCE(SUM(sod.shipped_qty), 0) AS shipped_qty,
			COALESCE(SUM(sod.delivered_qty), 0) AS delivered_qty,
			COALESCE(SUM(sod.backorder_qty), 0) AS backorder_qty,
			COALESCE(SUM((sod.ordered_qty * sod.unit_price) + sod.tax_amount - sod.discount_amount), 0) AS order_value
		`).
		Joins("LEFT JOIN oms.oms_sales_order_details sod ON sod.tenant_id = so.tenant_id AND sod.sales_order_id = so.id").
		Group("so.id").
		Order("so.created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&rows).Error
	return rows, total, err
}

func (r *customerPortalRepository) GetOrder(ctx context.Context, tenantID, customerID, orderID uuid.UUID) (*domain.OrderDetail, error) {
	db := r.db(ctx).WithContext(ctx)
	var owner struct {
		CustomerID uuid.UUID
	}
	err := db.Table("oms.oms_sales_orders").
		Select("customer_id").
		Where("tenant_id = ? AND id = ?", tenantID, orderID).
		First(&owner).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("sales order")
	}
	if err != nil {
		return nil, err
	}
	if owner.CustomerID != customerID {
		return nil, apperr.ErrForbidden("sales order does not belong to this customer account")
	}

	var order domain.OrderDetail
	if err := db.Raw(`
		SELECT
			so.id,
			so.order_no,
			so.customer_id,
			so.customer_code,
			so.order_status,
			CASE so.order_status
				WHEN 0 THEN 'DRAFT'
				WHEN 1 THEN 'SUBMITTED'
				WHEN 2 THEN 'APPROVED'
				WHEN 3 THEN 'ALLOCATED'
				WHEN 4 THEN 'PARTIALLY_ALLOCATED'
				WHEN 5 THEN 'PICKING'
				WHEN 6 THEN 'PACKING'
				WHEN 7 THEN 'SHIPPED'
				WHEN 8 THEN 'PARTIALLY_SHIPPED'
				WHEN 9 THEN 'COMPLETED'
				WHEN 10 THEN 'CANCELLED'
				WHEN 11 THEN 'ON_HOLD'
				WHEN 12 THEN 'RETURNED'
				WHEN 13 THEN 'DELIVERED'
				WHEN 14 THEN 'PARTIALLY_DELIVERED'
				WHEN 15 THEN 'BACKORDERED'
				ELSE 'UNKNOWN'
			END AS order_status_name,
			so.order_date,
			so.requested_ship_date,
			so.warehouse_id,
			so.invoice_status,
			so.payment_status,
			so.priority_level,
			so.sla_deadline,
			so.delivery_address,
			so.billing_address,
			COUNT(sod.id) AS total_lines,
			COALESCE(SUM(sod.ordered_qty), 0) AS ordered_qty,
			COALESCE(SUM(sod.allocated_qty), 0) AS allocated_qty,
			COALESCE(SUM(sod.shipped_qty), 0) AS shipped_qty,
			COALESCE(SUM(sod.delivered_qty), 0) AS delivered_qty,
			COALESCE(SUM(sod.backorder_qty), 0) AS backorder_qty,
			COALESCE(SUM((sod.ordered_qty * sod.unit_price) + sod.tax_amount - sod.discount_amount), 0) AS order_value
		FROM oms.oms_sales_orders so
		LEFT JOIN oms.oms_sales_order_details sod
		  ON sod.tenant_id = so.tenant_id AND sod.sales_order_id = so.id
		WHERE so.tenant_id = ? AND so.id = ? AND so.customer_id = ?
		GROUP BY so.id
	`, tenantID, orderID, customerID).Scan(&order).Error; err != nil {
		return nil, err
	}

	var lines []domain.OrderLine
	if err := db.Raw(`
		SELECT
			id,
			line_no,
			product_id,
			ordered_qty,
			allocated_qty,
			shipped_qty,
			delivered_qty,
			cancelled_qty,
			backorder_qty,
			line_status,
			CASE line_status
				WHEN 0 THEN 'OPEN'
				WHEN 1 THEN 'ALLOCATED'
				WHEN 2 THEN 'PARTIALLY_ALLOCATED'
				WHEN 3 THEN 'BACKORDERED'
				WHEN 4 THEN 'PICKED'
				WHEN 5 THEN 'PACKED'
				WHEN 6 THEN 'SHIPPED'
				WHEN 7 THEN 'CLOSED'
				WHEN 8 THEN 'CANCELLED'
				WHEN 9 THEN 'ON_HOLD'
				WHEN 10 THEN 'PARTIALLY_SHIPPED'
				WHEN 11 THEN 'PARTIALLY_DELIVERED'
				WHEN 12 THEN 'DELIVERED'
				ELSE 'UNKNOWN'
			END AS line_status_name,
			unit_price,
			tax_amount,
			discount_amount,
			((ordered_qty * unit_price) + tax_amount - discount_amount) AS line_value,
			product_snapshot
		FROM oms.oms_sales_order_details
		WHERE tenant_id = ? AND sales_order_id = ?
		ORDER BY line_no ASC
	`, tenantID, orderID).Scan(&lines).Error; err != nil {
		return nil, err
	}
	order.Lines = lines
	return &order, nil
}

func (r *customerPortalRepository) ListShipments(ctx context.Context, tenantID, customerID uuid.UUID, limit, offset int, status *wmsdomain.WmsShipmentStatus) ([]domain.Shipment, int64, error) {
	db := r.db(ctx).WithContext(ctx)
	q := db.Table("wms.wms_shipments AS s").
		Joins("JOIN wms.wms_outbound_headers oh ON oh.tenant_id = s.tenant_id AND oh.id = s.outbound_header_id").
		Where("s.tenant_id = ? AND oh.customer_id = ?", tenantID, customerID)
	if status != nil {
		q = q.Where("s.shipment_status = ?", *status)
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []domain.Shipment
	err := q.Select(`
			s.id,
			s.shipment_no,
			oh.sales_order_id,
			so.order_no,
			s.carrier_id,
			COALESCE(c.carrier_name, '') AS carrier_name,
			COALESCE(s.label_data->>'tracking_no', s.pod_reference, s.shipment_no) AS tracking_number,
			COALESCE(s.tracking_url, '') AS tracking_url,
			s.shipment_status AS current_status,
			CASE s.shipment_status
				WHEN 0 THEN 'DRAFT'
				WHEN 1 THEN 'PLANNED'
				WHEN 2 THEN 'READY_TO_DISPATCH'
				WHEN 3 THEN 'DISPATCHED'
				WHEN 4 THEN 'DEPARTED'
				WHEN 5 THEN 'IN_TRANSIT'
				WHEN 6 THEN 'DELIVERED'
				WHEN 7 THEN 'CLOSED'
				WHEN 9 THEN 'CANCELLED'
				ELSE 'UNKNOWN'
			END AS current_status_name,
			oh.shipment_date AS eta,
			s.created_at
		`).
		Joins("LEFT JOIN oms.oms_sales_orders so ON so.tenant_id = oh.tenant_id AND so.id = oh.sales_order_id").
		Joins("LEFT JOIN master.ms_carriers c ON c.tenant_id = s.tenant_id AND c.id = s.carrier_id").
		Order("s.created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}

	for i := range rows {
		rows[i].DeliveryHistory = shipmentHistory(ctx, db, rows[i].ID)
	}
	return rows, total, nil
}

func (r *customerPortalRepository) GetInventory(ctx context.Context, tenantID, customerID uuid.UUID) (*domain.InventorySummary, error) {
	db := r.db(ctx).WithContext(ctx)
	var summary domain.InventorySummary
	if err := db.Raw(`
		SELECT
			COUNT(DISTINCT product_id) AS total_sku,
			COALESCE(SUM(qty_on_hand), 0) AS qty_on_hand,
			COALESCE(SUM(qty_available), 0) AS available_qty,
			COALESCE(SUM(qty_allocated), 0) AS allocated_qty,
			COALESCE(SUM(qty_on_hand) FILTER (WHERE inventory_status <> 1), 0) AS quarantine_qty
		FROM inventory.inv_inventory_balance
		WHERE tenant_id = ? AND owner_id = ?
	`, tenantID, customerID).Scan(&summary).Error; err != nil {
		return nil, err
	}

	if err := db.Raw(`
		SELECT
			ib.warehouse_id,
			COALESCE(w.warehouse_code, '') AS warehouse_code,
			COALESCE(w.warehouse_name, '') AS warehouse_name,
			COALESCE(SUM(ib.qty_on_hand), 0) AS qty_on_hand,
			COALESCE(SUM(ib.qty_available), 0) AS available_qty,
			COALESCE(SUM(ib.qty_allocated), 0) AS allocated_qty,
			COALESCE(SUM(ib.qty_on_hand) FILTER (WHERE ib.inventory_status <> 1), 0) AS quarantine_qty
		FROM inventory.inv_inventory_balance ib
		LEFT JOIN shared.shared_warehouses w ON w.tenant_id = ib.tenant_id AND w.id = ib.warehouse_id
		WHERE ib.tenant_id = ? AND ib.owner_id = ?
		GROUP BY ib.warehouse_id, w.warehouse_code, w.warehouse_name
		ORDER BY warehouse_code
	`, tenantID, customerID).Scan(&summary.ByWarehouse).Error; err != nil {
		return nil, err
	}

	if err := db.Raw(`
		SELECT
			ib.inventory_status,
			COALESCE(s.status_code, ib.inventory_status::text) AS status_code,
			COALESCE(s.status_name, 'Unknown') AS status_name,
			COALESCE(SUM(ib.qty_on_hand), 0) AS qty_on_hand,
			COALESCE(SUM(ib.qty_available), 0) AS available_qty,
			COALESCE(SUM(ib.qty_allocated), 0) AS allocated_qty
		FROM inventory.inv_inventory_balance ib
		LEFT JOIN inventory.inv_inventory_statuses s ON s.id = ib.inventory_status
		WHERE ib.tenant_id = ? AND ib.owner_id = ?
		GROUP BY ib.inventory_status, s.status_code, s.status_name
		ORDER BY ib.inventory_status
	`, tenantID, customerID).Scan(&summary.ByStatus).Error; err != nil {
		return nil, err
	}
	summary.GeneratedAt = time.Now().UTC()
	return &summary, nil
}

func (r *customerPortalRepository) ListInventoryBySKU(ctx context.Context, tenantID, customerID uuid.UUID, limit, offset int) ([]domain.InventorySKU, int64, error) {
	db := r.db(ctx).WithContext(ctx)
	var total int64
	if err := db.Raw(`
		SELECT COUNT(1)
		FROM (
			SELECT 1
			FROM inventory.inv_inventory_balance
			WHERE tenant_id = ? AND owner_id = ?
			GROUP BY warehouse_id, product_id, inventory_status
		) t
	`, tenantID, customerID).Scan(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []domain.InventorySKU
	err := db.Raw(`
		SELECT
			ib.warehouse_id,
			COALESCE(w.warehouse_code, '') AS warehouse_code,
			ib.product_id,
			COALESCE(p.sku_code, '') AS sku_code,
			COALESCE(p.sku_name, '') AS sku_name,
			ib.inventory_status,
			COALESCE(s.status_name, 'Unknown') AS status_name,
			COALESCE(SUM(ib.qty_on_hand), 0) AS qty_on_hand,
			COALESCE(SUM(ib.qty_available), 0) AS available_qty,
			COALESCE(SUM(ib.qty_allocated), 0) AS allocated_qty,
			COALESCE(SUM(ib.qty_on_hand) FILTER (WHERE ib.inventory_status <> 1), 0) AS quarantine_qty,
			MIN(ib.expiry_date) AS oldest_expiry_date
		FROM inventory.inv_inventory_balance ib
		LEFT JOIN shared.shared_warehouses w ON w.tenant_id = ib.tenant_id AND w.id = ib.warehouse_id
		LEFT JOIN master.ms_products p ON p.tenant_id = ib.tenant_id AND p.id = ib.product_id
		LEFT JOIN inventory.inv_inventory_statuses s ON s.id = ib.inventory_status
		WHERE ib.tenant_id = ? AND ib.owner_id = ?
		GROUP BY ib.warehouse_id, w.warehouse_code, ib.product_id, p.sku_code, p.sku_name, ib.inventory_status, s.status_name
		ORDER BY p.sku_code, w.warehouse_code, ib.inventory_status
		LIMIT ? OFFSET ?
	`, tenantID, customerID, limit, offset).Scan(&rows).Error
	return rows, total, err
}

func (r *customerPortalRepository) ListInvoices(ctx context.Context, tenantID, customerID uuid.UUID, limit, offset int, status string) ([]domain.CustomerInvoice, int64, error) {
	db := r.db(ctx).WithContext(ctx)
	q := db.Table("oms.ar_invoices").Where("tenant_id = ? AND customer_id = ?", tenantID, customerID)
	if status != "" {
		q = q.Where("invoice_status = ?", status)
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []domain.CustomerInvoice
	err := q.Select(`
			id,
			invoice_no,
			sales_order_id,
			order_no,
			shipment_id,
			shipment_no,
			invoice_status,
			currency_code,
			subtotal_amount,
			discount_amount,
			tax_amount,
			total_amount,
			paid_amount,
			GREATEST(total_amount - paid_amount, 0) AS outstanding_amount,
			issued_at,
			created_at
		`).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&rows).Error
	return rows, total, err
}

func (r *customerPortalRepository) ListDocuments(ctx context.Context, tenantID, customerID uuid.UUID, limit, offset int, documentType string) ([]domain.CustomerDocument, int64, error) {
	where := "gd.tenant_id = ?"
	args := []any{tenantID}
	if documentType != "" {
		where += " AND gd.document_type = ?"
		args = append(args, documentType)
	}
	var candidates []domain.CustomerDocument
	err := r.platformDB.WithContext(ctx).Raw(`
		SELECT
			gd.id,
			COALESCE(gd.document_type, '') AS document_type,
			COALESCE(gd.document_no, '') AS document_no,
			COALESCE(gd.reference_type, '') AS reference_type,
			COALESCE(gd.reference_id, '00000000-0000-0000-0000-000000000000'::uuid) AS reference_id,
			COALESCE(f.file_name, '') AS file_name,
			COALESCE(f.mime_type, '') AS mime_type,
			COALESCE(f.file_size, 0) AS file_size,
			COALESCE(gd.generation_status, '') AS generation_status,
			gd.generated_at,
			gd.downloaded_at
		FROM document.generated_documents gd
		LEFT JOIN document.files f ON f.tenant_id = gd.tenant_id AND f.id = gd.file_id
		WHERE `+where+`
		ORDER BY gd.generated_at DESC`, args...).Scan(&candidates).Error
	if err != nil {
		return nil, 0, err
	}

	filtered := make([]domain.CustomerDocument, 0, len(candidates))
	for _, candidate := range candidates {
		ok, err := r.documentBelongsToCustomer(ctx, tenantID, customerID, candidate.ReferenceType, candidate.ReferenceID)
		if err != nil {
			return nil, 0, err
		}
		if ok {
			filtered = append(filtered, candidate)
		}
	}

	total := int64(len(filtered))
	if offset >= len(filtered) {
		return []domain.CustomerDocument{}, total, nil
	}
	end := offset + limit
	if end > len(filtered) {
		end = len(filtered)
	}
	return filtered[offset:end], total, nil
}

func (r *customerPortalRepository) GetDocumentDownload(ctx context.Context, tenantID, customerID, documentID uuid.UUID) (*domain.CustomerDocumentDownload, error) {
	var row struct {
		ID               uuid.UUID
		DocumentType     string
		DocumentNo       string
		ReferenceType    string
		ReferenceID      uuid.UUID
		FileName         string
		MimeType         string
		FileSize         int64
		GenerationStatus string
		GeneratedAt      time.Time
		DownloadedAt     *time.Time
		FilePath         string
	}
	err := r.platformDB.WithContext(ctx).Raw(`
		SELECT
			gd.id,
			COALESCE(gd.document_type, '') AS document_type,
			COALESCE(gd.document_no, '') AS document_no,
			COALESCE(gd.reference_type, '') AS reference_type,
			COALESCE(gd.reference_id, '00000000-0000-0000-0000-000000000000'::uuid) AS reference_id,
			COALESCE(f.file_name, '') AS file_name,
			COALESCE(f.mime_type, 'application/pdf') AS mime_type,
			COALESCE(f.file_size, 0) AS file_size,
			COALESCE(gd.generation_status, '') AS generation_status,
			gd.generated_at,
			gd.downloaded_at,
			COALESCE(f.file_path, '') AS file_path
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
	ok, err := r.documentBelongsToCustomer(ctx, tenantID, customerID, row.ReferenceType, row.ReferenceID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, apperr.ErrForbidden("document does not belong to this customer account")
	}
	if row.GenerationStatus != "COMPLETED" || row.FilePath == "" {
		return nil, apperr.ErrConflict("document is not ready for download")
	}
	return &domain.CustomerDocumentDownload{
		Document: domain.CustomerDocument{
			ID:               row.ID,
			DocumentType:     row.DocumentType,
			DocumentNo:       row.DocumentNo,
			ReferenceType:    row.ReferenceType,
			ReferenceID:      row.ReferenceID,
			FileName:         row.FileName,
			MimeType:         row.MimeType,
			FileSize:         row.FileSize,
			GenerationStatus: row.GenerationStatus,
			GeneratedAt:      row.GeneratedAt,
			DownloadedAt:     row.DownloadedAt,
		},
		FilePath: row.FilePath,
		FileName: row.FileName,
		MimeType: row.MimeType,
	}, nil
}

func (r *customerPortalRepository) MarkDocumentDownloaded(ctx context.Context, tenantID, documentID, userID uuid.UUID) error {
	return r.platformDB.WithContext(ctx).Exec(`
		UPDATE document.generated_documents
		SET downloaded_at = NOW(), downloaded_by = ?, updated_at = NOW()
		WHERE tenant_id = ? AND id = ?
	`, userID, tenantID, documentID).Error
}

func (r *customerPortalRepository) documentBelongsToCustomer(ctx context.Context, tenantID, customerID uuid.UUID, referenceType string, referenceID uuid.UUID) (bool, error) {
	var count int64
	switch referenceType {
	case "AR_INVOICE":
		err := r.db(ctx).WithContext(ctx).Table("oms.ar_invoices").
			Where("tenant_id = ? AND id = ? AND customer_id = ?", tenantID, referenceID, customerID).
			Count(&count).Error
		return count > 0, err
	case "SHIPMENT":
		err := r.db(ctx).WithContext(ctx).Table("wms.wms_shipments AS s").
			Joins("JOIN wms.wms_outbound_headers oh ON oh.tenant_id = s.tenant_id AND oh.id = s.outbound_header_id").
			Where("s.tenant_id = ? AND s.id = ? AND oh.customer_id = ?", tenantID, referenceID, customerID).
			Count(&count).Error
		return count > 0, err
	case "PACKING":
		err := r.db(ctx).WithContext(ctx).Table("wms.wms_packing AS p").
			Joins("JOIN wms.wms_outbound_headers oh ON oh.tenant_id = p.tenant_id AND oh.id = p.outbound_header_id").
			Where("p.tenant_id = ? AND p.id = ? AND oh.customer_id = ?", tenantID, referenceID, customerID).
			Count(&count).Error
		return count > 0, err
	default:
		return false, nil
	}
}

func (r *customerPortalRepository) listRecentActivity(ctx context.Context, tenantID, customerID uuid.UUID, limit int) ([]domain.ActivityItem, error) {
	var rows []domain.ActivityItem
	err := r.db(ctx).WithContext(ctx).Raw(`
		SELECT * FROM (
			SELECT
				so.id::text AS id,
				'ORDER' AS type,
				'Sales order ' || so.order_no AS title,
				'Order status is ' ||
				CASE so.order_status
					WHEN 0 THEN 'DRAFT'
					WHEN 1 THEN 'SUBMITTED'
					WHEN 2 THEN 'APPROVED'
					WHEN 3 THEN 'ALLOCATED'
					WHEN 4 THEN 'PARTIALLY_ALLOCATED'
					WHEN 5 THEN 'PICKING'
					WHEN 6 THEN 'PACKING'
					WHEN 7 THEN 'SHIPPED'
					WHEN 8 THEN 'PARTIALLY_SHIPPED'
					WHEN 9 THEN 'COMPLETED'
					WHEN 10 THEN 'CANCELLED'
					WHEN 11 THEN 'ON_HOLD'
					WHEN 12 THEN 'RETURNED'
					WHEN 13 THEN 'DELIVERED'
					WHEN 14 THEN 'PARTIALLY_DELIVERED'
					WHEN 15 THEN 'BACKORDERED'
					ELSE 'UNKNOWN'
				END AS description,
				so.order_status::text AS status,
				so.created_at AS occurred_at
			FROM oms.oms_sales_orders so
			WHERE so.tenant_id = ? AND so.customer_id = ?
			UNION ALL
			SELECT
				s.id::text AS id,
				'SHIPMENT' AS type,
				'Shipment ' || s.shipment_no AS title,
				'Shipment status is ' ||
				CASE s.shipment_status
					WHEN 0 THEN 'DRAFT'
					WHEN 1 THEN 'PLANNED'
					WHEN 2 THEN 'READY_TO_DISPATCH'
					WHEN 3 THEN 'DISPATCHED'
					WHEN 4 THEN 'DEPARTED'
					WHEN 5 THEN 'IN_TRANSIT'
					WHEN 6 THEN 'DELIVERED'
					WHEN 7 THEN 'CLOSED'
					WHEN 9 THEN 'CANCELLED'
					ELSE 'UNKNOWN'
				END AS description,
				s.shipment_status::text AS status,
				s.created_at AS occurred_at
			FROM wms.wms_shipments s
			JOIN wms.wms_outbound_headers oh
			  ON oh.tenant_id = s.tenant_id AND oh.id = s.outbound_header_id
			WHERE s.tenant_id = ? AND oh.customer_id = ?
		) activity
		ORDER BY occurred_at DESC
		LIMIT ?
	`, tenantID, customerID, tenantID, customerID, limit).Scan(&rows).Error
	return rows, err
}

func shipmentHistory(ctx context.Context, db *gorm.DB, shipmentID uuid.UUID) []domain.ShipmentEvent {
	var row struct {
		CreatedAt        time.Time
		DepartureTime    *time.Time
		InTransitAt      *time.Time
		DeliveredAt      *time.Time
		DeliveryFailedAt *time.Time
		ReturnedAt       *time.Time
	}
	if err := db.WithContext(ctx).Table("wms.wms_shipments").
		Select("created_at", "departure_time", "in_transit_at", "delivered_at", "delivery_failed_at", "returned_at").
		Where("id = ?", shipmentID).
		First(&row).Error; err != nil {
		return nil
	}
	events := []domain.ShipmentEvent{{Status: "CREATED", OccurredAt: &row.CreatedAt}}
	if row.DepartureTime != nil {
		events = append(events, domain.ShipmentEvent{Status: "DEPARTED", OccurredAt: row.DepartureTime})
	}
	if row.InTransitAt != nil {
		events = append(events, domain.ShipmentEvent{Status: "IN_TRANSIT", OccurredAt: row.InTransitAt})
	}
	if row.DeliveredAt != nil {
		events = append(events, domain.ShipmentEvent{Status: "DELIVERED", OccurredAt: row.DeliveredAt})
	}
	if row.DeliveryFailedAt != nil {
		events = append(events, domain.ShipmentEvent{Status: "DELIVERY_FAILED", OccurredAt: row.DeliveryFailedAt})
	}
	if row.ReturnedAt != nil {
		events = append(events, domain.ShipmentEvent{Status: "RETURNED", OccurredAt: row.ReturnedAt})
	}
	return events
}
