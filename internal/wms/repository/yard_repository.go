package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
)

type YardRepository interface {
	// Yard Slots
	SaveYardSlot(ctx context.Context, slot *domain.YardSlot) error
	FindAvailableYardSlot(ctx context.Context, tenantID, warehouseID uuid.UUID, slotType domain.YardSlotType) (*domain.YardSlot, error)
	UpdateYardSlot(ctx context.Context, slot *domain.YardSlot) error
	SetYardSlotOccupied(ctx context.Context, tenantID, warehouseID, slotID uuid.UUID, occupied bool) error
	ListYardSlots(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]*domain.YardSlot, error)

	// Trailer Tracking
	SaveTrailer(ctx context.Context, trailer *domain.TrailerTracking) error
	FindTrailer(ctx context.Context, id uuid.UUID) (*domain.TrailerTracking, error)
	UpdateTrailer(ctx context.Context, trailer *domain.TrailerTracking) error
	ListActiveTrailers(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]*domain.TrailerTracking, error)

	// Inbound Transports
	SaveTransport(ctx context.Context, transport *domain.InboundTransport) error
	FindTransport(ctx context.Context, id uuid.UUID) (*domain.InboundTransport, error)
	FindTransportByAppointment(ctx context.Context, tenantID, appointmentID uuid.UUID) (*domain.InboundTransport, error)
	UpdateTransport(ctx context.Context, transport *domain.InboundTransport) error
}

type yardRepository struct {
	defaultDB *gorm.DB
}

func NewYardRepository(db *gorm.DB) YardRepository {
	return &yardRepository{defaultDB: db}
}

func (r *yardRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

// ---- Yard Slots ----

func (r *yardRepository) SaveYardSlot(ctx context.Context, slot *domain.YardSlot) error {
	return r.db(ctx).WithContext(ctx).Create(slot).Error
}

func (r *yardRepository) FindAvailableYardSlot(ctx context.Context, tenantID, warehouseID uuid.UUID, slotType domain.YardSlotType) (*domain.YardSlot, error) {
	var slot domain.YardSlot
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND slot_type = ? AND is_active = true AND is_occupied = false", tenantID, warehouseID, slotType).
		First(&slot).Error
	if err != nil {
		return nil, err
	}
	return &slot, nil
}

func (r *yardRepository) UpdateYardSlot(ctx context.Context, slot *domain.YardSlot) error {
	return r.db(ctx).WithContext(ctx).Save(slot).Error
}

func (r *yardRepository) SetYardSlotOccupied(ctx context.Context, tenantID, warehouseID, slotID uuid.UUID, occupied bool) error {
	return r.db(ctx).WithContext(ctx).
		Model(&domain.YardSlot{}).
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, slotID).
		Update("is_occupied", occupied).Error
}

func (r *yardRepository) ListYardSlots(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]*domain.YardSlot, error) {
	var slots []*domain.YardSlot
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID).
		Order("slot_code ASC").
		Find(&slots).Error
	return slots, err
}

// ---- Trailer Tracking ----

func (r *yardRepository) SaveTrailer(ctx context.Context, trailer *domain.TrailerTracking) error {
	return r.db(ctx).WithContext(ctx).Create(trailer).Error
}

func (r *yardRepository) FindTrailer(ctx context.Context, id uuid.UUID) (*domain.TrailerTracking, error) {
	var t domain.TrailerTracking
	err := r.db(ctx).WithContext(ctx).Where("id = ?", id).First(&t).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *yardRepository) UpdateTrailer(ctx context.Context, trailer *domain.TrailerTracking) error {
	return r.db(ctx).WithContext(ctx).Save(trailer).Error
}

func (r *yardRepository) ListActiveTrailers(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]*domain.TrailerTracking, error) {
	var trailers []*domain.TrailerTracking
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND status < ?", tenantID, warehouseID, domain.TrailerStatusDeparted).
		Order("arrived_at ASC").
		Find(&trailers).Error
	return trailers, err
}

// ---- Inbound Transports ----

func (r *yardRepository) SaveTransport(ctx context.Context, transport *domain.InboundTransport) error {
	return r.db(ctx).WithContext(ctx).Create(transport).Error
}

func (r *yardRepository) FindTransport(ctx context.Context, id uuid.UUID) (*domain.InboundTransport, error) {
	var t domain.InboundTransport
	err := r.db(ctx).WithContext(ctx).Where("id = ?", id).First(&t).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *yardRepository) FindTransportByAppointment(ctx context.Context, tenantID, appointmentID uuid.UUID) (*domain.InboundTransport, error) {
	var t domain.InboundTransport
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND appointment_id = ?", tenantID, appointmentID).
		First(&t).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *yardRepository) UpdateTransport(ctx context.Context, transport *domain.InboundTransport) error {
	return r.db(ctx).WithContext(ctx).Save(transport).Error
}
