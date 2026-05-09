// Package repository defines OMS persistence interfaces and implementations.
package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/oms/domain"
	"github.com/rifqyar/wms-backend/internal/shared"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/pagination"
)

// OrderRepository defines the OMS order persistence contract.
type OrderRepository interface {
	Save(ctx context.Context, order *domain.Order) error
	FindByID(ctx context.Context, orderID string) (*domain.Order, error)
	FindByOrderNumber(ctx context.Context, orderNumber string) (*domain.Order, error)
	List(ctx context.Context, page pagination.Request, status domain.OrderStatus) ([]*domain.Order, int64, error)
	Update(ctx context.Context, order *domain.Order) error
}

// GORMOrderRepository implements OrderRepository using GORM.
type GORMOrderRepository struct {
	shared.BaseRepository
}

// NewGORMOrderRepository creates a new GORMOrderRepository.
func NewGORMOrderRepository(db *gorm.DB) *GORMOrderRepository {
	return &GORMOrderRepository{BaseRepository: shared.NewBaseRepository(db)}
}

func (r *GORMOrderRepository) Save(ctx context.Context, order *domain.Order) error {
	return r.DB(ctx).Create(order).Error
}

func (r *GORMOrderRepository) FindByID(ctx context.Context, orderID string) (*domain.Order, error) {
	var order domain.Order
	err := r.DB(ctx).Preload("Lines").Where("id = ?", orderID).First(&order).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("order")
	}
	return &order, err
}

func (r *GORMOrderRepository) FindByOrderNumber(ctx context.Context, num string) (*domain.Order, error) {
	var order domain.Order
	err := r.DB(ctx).Preload("Lines").Where("order_number = ?", num).First(&order).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("order")
	}
	return &order, err
}

func (r *GORMOrderRepository) List(
	ctx context.Context,
	page pagination.Request,
	status domain.OrderStatus,
) ([]*domain.Order, int64, error) {
	var (
		orders []*domain.Order
		total  int64
	)
	q := r.DB(ctx)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	q.Model(&domain.Order{}).Count(&total)
	err := q.Preload("Lines").
		Order("created_at DESC").
		Limit(page.Limit).
		Offset(page.Offset()).
		Find(&orders).Error
	return orders, total, err
}

func (r *GORMOrderRepository) Update(ctx context.Context, order *domain.Order) error {
	return r.DB(ctx).Save(order).Error
}
