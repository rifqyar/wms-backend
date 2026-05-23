package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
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
const shippedSalesOrderStatus = 7
const deliveredSalesOrderStatus = 13
const invoiceStatusPending = 1
const invoiceStatusIssued = 2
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
		Where("outbound_status <> ?", domain.OutboundStatusCancelled).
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
	return r.db(ctx).WithContext(ctx).
		Table("oms.oms_sales_orders").
		Where("tenant_id = ? AND id = ?", tenantID, salesOrderID).
		UpdateColumns(map[string]any{
			"order_status":   shippedSalesOrderStatus,
			"invoice_status": invoiceStatusPending,
			"payment_status": paymentStatusPending,
		}).Error
}

func (r *outboundRepository) MarkSalesOrderDelivered(ctx context.Context, tenantID, salesOrderID uuid.UUID) error {
	var paymentStatus int
	r.db(ctx).Table("oms.oms_sales_orders").Select("payment_status").Where("id = ?", salesOrderID).Scan(&paymentStatus)
	
	statusToSet := deliveredSalesOrderStatus
	if paymentStatus == 2 { // Paid
		statusToSet = 9 // Completed
	}
	
	return r.db(ctx).WithContext(ctx).
		Table("oms.oms_sales_orders").
		Where("tenant_id = ? AND id = ?", tenantID, salesOrderID).
		UpdateColumns(map[string]any{
			"order_status": statusToSet,
		}).Error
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

