package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rifqyar/wms-backend/internal/inventory/domain"
	"github.com/rifqyar/wms-backend/internal/shared"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// GORMReservationRepository implements ReservationRepository.
type GORMReservationRepository struct {
	shared.BaseRepository
}

func NewGORMReservationRepository(db *gorm.DB) *GORMReservationRepository {
	return &GORMReservationRepository{BaseRepository: shared.NewBaseRepository(db)}
}

func (r *GORMReservationRepository) Save(ctx context.Context, res *domain.Reservation) error {
	return r.DB(ctx).Create(res).Error
}

func (r *GORMReservationRepository) FindByID(ctx context.Context, id string) (*domain.Reservation, error) {
	var res domain.Reservation
	err := r.DB(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", id).First(&res).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("reservation")
	}
	return &res, err
}

func (r *GORMReservationRepository) FindByReference(
	ctx context.Context, referenceType, referenceID string,
) ([]*domain.Reservation, error) {
	var reservations []*domain.Reservation
	err := r.DB(ctx).
		Where("reference_type = ? AND reference_id = ?", referenceType, referenceID).
		Find(&reservations).Error
	return reservations, err
}

func (r *GORMReservationRepository) Update(ctx context.Context, res *domain.Reservation) error {
	return r.DB(ctx).Save(res).Error
}

func (r *GORMReservationRepository) FetchExpired(ctx context.Context, limit int) ([]*domain.Reservation, error) {
	var reservations []*domain.Reservation
	err := r.DB(ctx).
		Where("status IN ? AND expires_at < NOW()",
			[]domain.ReservationStatus{domain.ReservationPending, domain.ReservationConfirmed}).
		Limit(limit).
		Set("gorm:query_option", "FOR UPDATE SKIP LOCKED").
		Find(&reservations).Error
	return reservations, err
}
