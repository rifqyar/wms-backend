package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// ASNRepository defines persistence for Advanced Shipment Notices.
type ASNRepository interface {
	Save(ctx context.Context, asn *domain.ASN) error
	FindByID(ctx context.Context, tenantID, asnID uuid.UUID) (*domain.ASN, error)
	List(ctx context.Context, tenantID, warehouseID uuid.UUID, limit, offset int, status *domain.ASNStatus) ([]*domain.ASN, int64, error)
	UpdateStatus(ctx context.Context, tenantID, asnID uuid.UUID, status domain.ASNStatus) error
	CountByTenantAndDate(ctx context.Context, tenantID uuid.UUID) (int64, error)
}

type asnRepository struct {
	defaultDB *gorm.DB
}

func NewASNRepository(db *gorm.DB) ASNRepository {
	return &asnRepository{defaultDB: db}
}

func (r *asnRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *asnRepository) Save(ctx context.Context, asn *domain.ASN) error {
	return r.db(ctx).WithContext(ctx).Create(asn).Error
}

func (r *asnRepository) FindByID(ctx context.Context, tenantID, asnID uuid.UUID) (*domain.ASN, error) {
	var asn domain.ASN
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, asnID).
		First(&asn).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("ASN")
	}
	return &asn, err
}

func (r *asnRepository) List(ctx context.Context, tenantID, warehouseID uuid.UUID, limit, offset int, status *domain.ASNStatus) ([]*domain.ASN, int64, error) {
	var (
		rows  []*domain.ASN
		total int64
	)
	q := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID)
	if status != nil {
		q = q.Where("asn_status = ?", *status)
	}
	q.Model(&domain.ASN{}).Count(&total)

	err := q.Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&rows).Error
	return rows, total, err
}

func (r *asnRepository) UpdateStatus(ctx context.Context, tenantID, asnID uuid.UUID, status domain.ASNStatus) error {
	result := r.db(ctx).WithContext(ctx).
		Model(&domain.ASN{}).
		Where("tenant_id = ? AND id = ?", tenantID, asnID).
		Update("asn_status", status)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound("ASN")
	}
	return nil
}

func (r *asnRepository) CountByTenantAndDate(ctx context.Context, tenantID uuid.UUID) (int64, error) {
	var count int64
	err := r.db(ctx).WithContext(ctx).
		Model(&domain.ASN{}).
		Where("tenant_id = ?", tenantID).
		Count(&count).Error
	return count, err
}
