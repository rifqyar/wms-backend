package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/inventory/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type reservationRepository struct {
	defaultDB *gorm.DB
}

func NewReservationRepository(db *gorm.DB) ReservationRepository {
	return &reservationRepository{defaultDB: db}
}

func (r *reservationRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *reservationRepository) Save(ctx context.Context, res *domain.InventoryReservation) error {
	return r.db(ctx).WithContext(ctx).Create(res).Error
}

func (r *reservationRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.InventoryReservation, error) {
	var res domain.InventoryReservation
	err := r.db(ctx).WithContext(ctx).
		Where("id = ?", id).
		First(&res).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("reservation")
	}
	return &res, err
}

func (r *reservationRepository) FindByReference(
	ctx context.Context,
	tenantID, warehouseID uuid.UUID,
	docType domain.SourceDocumentType,
	docID uuid.UUID,
) ([]*domain.InventoryReservation, error) {
	var reservations []*domain.InventoryReservation
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND source_document_type = ? AND source_document_id = ?",
			tenantID, warehouseID, docType, docID).
		Find(&reservations).Error
	return reservations, err
}

func (r *reservationRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db(ctx).WithContext(ctx).
		Where("id = ?", id).
		Delete(&domain.InventoryReservation{}).Error
}

func (r *reservationRepository) FindBySourceDocument(ctx context.Context, tenantID, warehouseID, sourceDocumentID uuid.UUID) ([]*domain.InventoryReservation, error) {
	var reservations []*domain.InventoryReservation
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND source_document_id = ?", tenantID, warehouseID, sourceDocumentID).
		Find(&reservations).Error
	return reservations, err
}

func (r *reservationRepository) ReleaseBySourceDocument(ctx context.Context, tenantID, warehouseID, sourceDocumentID uuid.UUID) error {
	return r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND source_document_id = ?", tenantID, warehouseID, sourceDocumentID).
		Delete(&domain.InventoryReservation{}).Error
}

func (r *reservationRepository) FetchExpired(ctx context.Context, limit int) ([]*domain.InventoryReservation, error) {
	var reservations []*domain.InventoryReservation
	err := r.db(ctx).WithContext(ctx).
		Where("expiry_date < NOW()").
		Limit(limit).
		Find(&reservations).Error
	return reservations, err
}
