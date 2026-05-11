// Package repository defines OMS persistence interfaces and implementations.
package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/oms/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// OrderRepository defines the OMS order persistence contract.
type OrderRepository interface {
	Save(ctx context.Context, order *domain.SalesOrder) error
	FindByID(ctx context.Context, tenantID, orderID uuid.UUID) (*domain.SalesOrder, error)
	FindByOrderNumber(ctx context.Context, tenantID uuid.UUID, orderNumber string) (*domain.SalesOrder, error)
	List(ctx context.Context, tenantID uuid.UUID, limit, offset int, status *domain.OrderStatus) ([]*domain.SalesOrder, int64, error)
	Update(ctx context.Context, order *domain.SalesOrder) error
	SavePurchaseOrder(ctx context.Context, order *domain.PurchaseOrder) error
	ListPurchaseOrders(ctx context.Context, tenantID uuid.UUID, limit, offset int, status *domain.POStatus) ([]*domain.PurchaseOrder, int64, error)
}

// orderRepository implements OrderRepository using GORM.
type orderRepository struct {
	defaultDB *gorm.DB
}

// NewOrderRepository creates a new OrderRepository.
func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepository{defaultDB: db}
}

func (r *orderRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *orderRepository) Save(ctx context.Context, order *domain.SalesOrder) error {
	return r.db(ctx).WithContext(ctx).Create(order).Error
}

func (r *orderRepository) FindByID(ctx context.Context, tenantID, orderID uuid.UUID) (*domain.SalesOrder, error) {
	var order domain.SalesOrder
	err := r.db(ctx).WithContext(ctx).
		Preload("Details").
		Where("tenant_id = ? AND id = ?", tenantID, orderID).
		First(&order).Error
		
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("sales order")
	}
	return &order, err
}

func (r *orderRepository) FindByOrderNumber(ctx context.Context, tenantID uuid.UUID, num string) (*domain.SalesOrder, error) {
	var order domain.SalesOrder
	err := r.db(ctx).WithContext(ctx).
		Preload("Details").
		Where("tenant_id = ? AND order_number = ?", tenantID, num).
		First(&order).Error
		
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("sales order")
	}
	return &order, err
}

func (r *orderRepository) List(
	ctx context.Context,
	tenantID uuid.UUID,
	limit, offset int,
	status *domain.OrderStatus,
) ([]*domain.SalesOrder, int64, error) {
	var (
		orders []*domain.SalesOrder
		total  int64
	)
	q := r.db(ctx).WithContext(ctx).Where("tenant_id = ?", tenantID)
	
	if status != nil {
		q = q.Where("order_status = ?", *status)
	}
	q.Model(&domain.SalesOrder{}).Count(&total)
	
	err := q.Preload("Details").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&orders).Error
		
	return orders, total, err
}

func (r *orderRepository) Update(ctx context.Context, order *domain.SalesOrder) error {
	return r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND id = ?", order.TenantID, order.ID).
		Save(order).Error
}

func (r *orderRepository) SavePurchaseOrder(ctx context.Context, order *domain.PurchaseOrder) error {
	return r.db(ctx).WithContext(ctx).Create(order).Error
}

func (r *orderRepository) ListPurchaseOrders(
	ctx context.Context,
	tenantID uuid.UUID,
	limit, offset int,
	status *domain.POStatus,
) ([]*domain.PurchaseOrder, int64, error) {
	var (
		orders []*domain.PurchaseOrder
		total  int64
	)
	q := r.db(ctx).WithContext(ctx).Where("tenant_id = ?", tenantID)
	if status != nil {
		q = q.Where("po_status = ?", *status)
	}
	q.Model(&domain.PurchaseOrder{}).Count(&total)

	err := q.Preload("Details").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&orders).Error
	return orders, total, err
}
