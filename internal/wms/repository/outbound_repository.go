package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	omsDomain "github.com/rifqyar/wms-backend/internal/oms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
)

type OutboundRepository interface {
	SaveHeader(ctx context.Context, header *domain.OutboundHeader) error
	SaveDetail(ctx context.Context, detail *domain.OutboundDetail) error
	FindHeaderByID(ctx context.Context, id uuid.UUID) (*domain.OutboundHeader, error)
	FindHeaderByDetailID(ctx context.Context, tenantID, detailID uuid.UUID) (*domain.OutboundHeader, error)
	FindHeaderBySalesOrderID(ctx context.Context, tenantID, salesOrderID uuid.UUID) (*domain.OutboundHeader, error)
	ListHeaders(ctx context.Context, tenantID, warehouseID uuid.UUID, limit, offset int, status *domain.OutboundStatus) ([]*domain.OutboundHeader, int64, error)
	UpdateHeader(ctx context.Context, header *domain.OutboundHeader) error
	UpdateDetail(ctx context.Context, detail *domain.OutboundDetail) error
	MarkSalesOrderShippedInvoicePending(ctx context.Context, tenantID, salesOrderID uuid.UUID) error
	MarkSalesOrderDelivered(ctx context.Context, tenantID, salesOrderID uuid.UUID) error
	MarkSalesOrderInvoicePaid(ctx context.Context, tenantID, salesOrderID uuid.UUID) error
}

type outboundRepository struct {
	defaultDB *gorm.DB
}

const cancelledSalesOrderStatus = 10
const invoiceStatusPending = 1
const invoiceStatusPaid = 3
const paymentStatusPending = 1
const paymentStatusPaid = 2

func NewOutboundRepository(db *gorm.DB) OutboundRepository {
	return &outboundRepository{defaultDB: db}
}

func (r *outboundRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *outboundRepository) SaveHeader(ctx context.Context, header *domain.OutboundHeader) error {
	return r.db(ctx).WithContext(ctx).Create(header).Error
}

func (r *outboundRepository) SaveDetail(ctx context.Context, detail *domain.OutboundDetail) error {
	return r.db(ctx).WithContext(ctx).Create(detail).Error
}

func (r *outboundRepository) FindHeaderByID(ctx context.Context, id uuid.UUID) (*domain.OutboundHeader, error) {
	var header domain.OutboundHeader
	err := r.db(ctx).WithContext(ctx).
		Preload("Details").
		Where("id = ?", id).
		First(&header).Error
	if err != nil {
		return nil, err
	}
	return &header, nil
}

func (r *outboundRepository) FindHeaderByDetailID(ctx context.Context, tenantID, detailID uuid.UUID) (*domain.OutboundHeader, error) {
	var detail domain.OutboundDetail
	if err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, detailID).
		First(&detail).Error; err != nil {
		return nil, err
	}
	return r.FindHeaderByID(ctx, detail.OutboundHeaderID)
}

func (r *outboundRepository) FindHeaderBySalesOrderID(ctx context.Context, tenantID, salesOrderID uuid.UUID) (*domain.OutboundHeader, error) {
	var header domain.OutboundHeader
	err := r.db(ctx).WithContext(ctx).
		Preload("Details").
		Where("tenant_id = ? AND sales_order_id = ?", tenantID, salesOrderID).
		Where("outbound_status NOT IN ?", []domain.OutboundStatus{domain.OutboundStatusCancelled, domain.OutboundStatusShipped}).
		Order("created_at DESC").
		First(&header).Error
	if err != nil {
		return nil, err
	}
	return &header, nil
}

func (r *outboundRepository) ListHeaders(ctx context.Context, tenantID, warehouseID uuid.UUID, limit, offset int, status *domain.OutboundStatus) ([]*domain.OutboundHeader, int64, error) {
	var (
		rows  []*domain.OutboundHeader
		total int64
	)
	q := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID)
	if status != nil {
		if *status == domain.OutboundStatusCancelled {
			q = q.Where(`outbound_status = ? OR EXISTS (
				SELECT 1
				FROM oms.oms_sales_orders so
				WHERE so.tenant_id = wms.wms_outbound_headers.tenant_id
				  AND so.id = wms.wms_outbound_headers.sales_order_id
				  AND so.order_status = ?
			)`, domain.OutboundStatusCancelled, cancelledSalesOrderStatus)
		} else {
			q = q.Where("outbound_status = ?", *status).
				Where(`sales_order_id IS NULL OR NOT EXISTS (
					SELECT 1
					FROM oms.oms_sales_orders so
					WHERE so.tenant_id = wms.wms_outbound_headers.tenant_id
					  AND so.id = wms.wms_outbound_headers.sales_order_id
					  AND so.order_status = ?
				)`, cancelledSalesOrderStatus)
		}
	} else {
		q = q.Where("outbound_status <> ?", domain.OutboundStatusCancelled).
			Where(`sales_order_id IS NULL OR NOT EXISTS (
				SELECT 1
				FROM oms.oms_sales_orders so
				WHERE so.tenant_id = wms.wms_outbound_headers.tenant_id
				  AND so.id = wms.wms_outbound_headers.sales_order_id
				  AND so.order_status = ?
			)`, cancelledSalesOrderStatus)
	}
	q.Model(&domain.OutboundHeader{}).Count(&total)
	err := q.Preload("Details").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&rows).Error
	return rows, total, err
}

func (r *outboundRepository) UpdateHeader(ctx context.Context, header *domain.OutboundHeader) error {
	return r.db(ctx).WithContext(ctx).Save(header).Error
}

func (r *outboundRepository) UpdateDetail(ctx context.Context, detail *domain.OutboundDetail) error {
	return r.db(ctx).WithContext(ctx).Save(detail).Error
}

func (r *outboundRepository) MarkSalesOrderShippedInvoicePending(ctx context.Context, tenantID, salesOrderID uuid.UUID) error {
	if err := r.refreshSalesOrderFulfillmentQuantities(ctx, tenantID, salesOrderID); err != nil {
		return err
	}
	status, err := r.fulfillmentStatus(ctx, tenantID, salesOrderID)
	if err != nil {
		return err
	}
	return r.db(ctx).WithContext(ctx).Table("oms.oms_sales_orders").
		Where("tenant_id = ? AND id = ?", tenantID, salesOrderID).
		UpdateColumns(map[string]any{"order_status": status, "invoice_status": invoiceStatusPending, "payment_status": paymentStatusPending}).Error
}

func (r *outboundRepository) MarkSalesOrderDelivered(ctx context.Context, tenantID, salesOrderID uuid.UUID) error {
	if err := r.refreshSalesOrderFulfillmentQuantities(ctx, tenantID, salesOrderID); err != nil {
		return err
	}
	status, err := r.fulfillmentStatus(ctx, tenantID, salesOrderID)
	if err != nil {
		return err
	}
	return r.db(ctx).WithContext(ctx).Table("oms.oms_sales_orders").
		Where("tenant_id = ? AND id = ?", tenantID, salesOrderID).
		UpdateColumn("order_status", status).Error
}

func (r *outboundRepository) MarkSalesOrderInvoicePaid(ctx context.Context, tenantID, salesOrderID uuid.UUID) error {
	return r.db(ctx).WithContext(ctx).
		Table("oms.oms_sales_orders").
		Where("tenant_id = ? AND id = ?", tenantID, salesOrderID).
		UpdateColumns(map[string]any{
			"invoice_status": invoiceStatusPaid,
			"payment_status": paymentStatusPaid,
		}).Error
}

// Shipment execution owns the physical fulfillment facts; aggregate those facts onto OMS lines.
func (r *outboundRepository) refreshSalesOrderFulfillmentQuantities(ctx context.Context, tenantID, salesOrderID uuid.UUID) error {
	db := r.db(ctx).WithContext(ctx)
	if err := db.Exec(`
		UPDATE oms.oms_sales_order_details sod
		SET shipped_qty = COALESCE(q.shipped_qty, 0),
		    delivered_qty = COALESCE(q.delivered_qty, 0)
		FROM (
			SELECT od.sales_order_detail_id,
			       SUM(CASE WHEN sh.shipment_status IN (4,5,6,7) THEN sd.shipped_qty ELSE 0 END) AS shipped_qty,
			       SUM(CASE WHEN sh.shipment_status IN (6,7) THEN sd.shipped_qty ELSE 0 END) AS delivered_qty
			FROM wms.wms_outbound_headers oh
			JOIN wms.wms_outbound_details od ON od.outbound_header_id = oh.id AND od.tenant_id = oh.tenant_id
			JOIN wms.wms_shipment_details sd ON sd.outbound_detail_id = od.id AND sd.tenant_id = od.tenant_id
			JOIN wms.wms_shipments sh ON sh.id = sd.shipment_id AND sh.tenant_id = sd.tenant_id
			WHERE oh.tenant_id = ? AND oh.sales_order_id = ? AND od.sales_order_detail_id IS NOT NULL
			GROUP BY od.sales_order_detail_id
		) q
		WHERE sod.tenant_id = ? AND sod.sales_order_id = ? AND sod.id = q.sales_order_detail_id
	`, tenantID, salesOrderID, tenantID, salesOrderID).Error; err != nil {
		return err
	}
	return db.Exec(`
		UPDATE oms.oms_sales_order_details
		SET line_status = CASE
			WHEN line_status = ? THEN ?::smallint
			WHEN backorder_qty > 0 THEN ?::smallint
			WHEN delivered_qty >= ordered_qty - cancelled_qty THEN ?::smallint
			WHEN delivered_qty > 0 THEN ?::smallint
			WHEN shipped_qty >= ordered_qty - cancelled_qty THEN ?::smallint
			WHEN shipped_qty > 0 THEN ?::smallint
			WHEN allocated_qty >= ordered_qty - cancelled_qty THEN ?::smallint
			WHEN allocated_qty > 0 THEN ?::smallint
			ELSE ?::smallint
		END
		WHERE tenant_id = ? AND sales_order_id = ?
	`, omsDomain.LineStatusCancelled, omsDomain.LineStatusCancelled,
		omsDomain.LineStatusBackordered, omsDomain.LineStatusDelivered, omsDomain.LineStatusPartiallyDelivered,
		omsDomain.LineStatusShipped, omsDomain.LineStatusPartiallyShipped, omsDomain.LineStatusAllocated,
		omsDomain.LineStatusPartiallyAllocated, omsDomain.LineStatusOpen, tenantID, salesOrderID).Error
}

func (r *outboundRepository) fulfillmentStatus(ctx context.Context, tenantID, salesOrderID uuid.UUID) (omsDomain.OrderStatus, error) {
	var totals struct {
		Required  float64
		Shipped   float64
		Delivered float64
		Backorder float64
		Payment   omsDomain.PaymentStatus
	}
	err := r.db(ctx).WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(d.ordered_qty - d.cancelled_qty), 0) AS required,
		       COALESCE(SUM(d.shipped_qty), 0) AS shipped,
		       COALESCE(SUM(d.delivered_qty), 0) AS delivered,
		       COALESCE(SUM(d.backorder_qty), 0) AS backorder,
		       so.payment_status AS payment
		FROM oms.oms_sales_orders so
		JOIN oms.oms_sales_order_details d ON d.sales_order_id = so.id AND d.tenant_id = so.tenant_id
		WHERE so.tenant_id = ? AND so.id = ? AND d.line_status <> ?
		GROUP BY so.payment_status
	`, tenantID, salesOrderID, omsDomain.LineStatusCancelled).Scan(&totals).Error
	if err != nil {
		return 0, err
	}
	if totals.Backorder > 0 {
		return omsDomain.OrderStatusBackordered, nil
	}
	if totals.Required > 0 && totals.Delivered >= totals.Required {
		if totals.Payment == omsDomain.PaymentStatusPaid {
			return omsDomain.OrderStatusCompleted, nil
		}
		return omsDomain.OrderStatusDelivered, nil
	}
	if totals.Delivered > 0 {
		return omsDomain.OrderStatusPartiallyDelivered, nil
	}
	if totals.Required > 0 && totals.Shipped >= totals.Required {
		return omsDomain.OrderStatusShipped, nil
	}
	if totals.Shipped > 0 {
		return omsDomain.OrderStatusPartiallyShipped, nil
	}
	return omsDomain.OrderStatusAllocated, nil
}
