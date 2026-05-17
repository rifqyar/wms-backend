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
}

type outboundRepository struct {
	defaultDB *gorm.DB
}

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
		q = q.Where("outbound_status = ?", *status)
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
