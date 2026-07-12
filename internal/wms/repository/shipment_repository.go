package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
)

type ShipmentRepository interface {
	Save(ctx context.Context, shipment *domain.WmsShipment) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.WmsShipment, error)
	FindByOutboundHeaderID(ctx context.Context, tenantID, outboundHeaderID uuid.UUID) ([]*domain.WmsShipment, error)
	List(ctx context.Context, tenantID, warehouseID uuid.UUID, limit, offset int, status *domain.WmsShipmentStatus) ([]*domain.WmsShipment, int64, error)
	Update(ctx context.Context, shipment *domain.WmsShipment) error
}

type shipmentRepository struct {
	defaultDB *gorm.DB
}

func NewShipmentRepository(db *gorm.DB) ShipmentRepository {
	return &shipmentRepository{defaultDB: db}
}

func (r *shipmentRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *shipmentRepository) Save(ctx context.Context, shipment *domain.WmsShipment) error {
	return r.db(ctx).WithContext(ctx).Create(shipment).Error
}

func (r *shipmentRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.WmsShipment, error) {
	var shipment domain.WmsShipment
	err := r.db(ctx).WithContext(ctx).
		Preload("Details").
		Where("id = ?", id).
		First(&shipment).Error
	if err != nil {
		return nil, err
	}
	return &shipment, nil
}

func (r *shipmentRepository) FindByOutboundHeaderID(ctx context.Context, tenantID, outboundHeaderID uuid.UUID) ([]*domain.WmsShipment, error) {
	var rows []*domain.WmsShipment
	err := r.db(ctx).WithContext(ctx).
		Preload("Details").
		Where("tenant_id = ? AND outbound_header_id = ?", tenantID, outboundHeaderID).
		Order("created_at DESC").
		Find(&rows).Error
	return rows, err
}

func (r *shipmentRepository) List(ctx context.Context, tenantID, warehouseID uuid.UUID, limit, offset int, status *domain.WmsShipmentStatus) ([]*domain.WmsShipment, int64, error) {
	var (
		rows  []*domain.WmsShipment
		total int64
	)
	q := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID)
	if status != nil {
		q = q.Where("shipment_status = ?", *status)
	}
	q.Model(&domain.WmsShipment{}).Count(&total)
	err := q.Preload("Details").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&rows).Error
	return rows, total, err
}

func (r *shipmentRepository) Update(ctx context.Context, shipment *domain.WmsShipment) error {
	return r.db(ctx).WithContext(ctx).Save(shipment).Error
}
