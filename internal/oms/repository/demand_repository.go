package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/oms/domain"
)

// DemandRepository provides specialized queries for OMS demand logic, such as cross-docking.
type DemandRepository interface {
	FindUrgentDemand(ctx context.Context, tenantID, productID uuid.UUID) (*domain.SalesOrderDetail, error)
}

type demandRepository struct {
	defaultDB *gorm.DB
}

func NewDemandRepository(db *gorm.DB) DemandRepository {
	return &demandRepository{defaultDB: db}
}

func (r *demandRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

// FindUrgentDemand finds an unfulfilled, confirmed sales order detail that requires the given product.
// It prioritizes orders with the highest PriorityLevel (1 is highest), earliest SLADeadline, and earliest OrderDate.
func (r *demandRepository) FindUrgentDemand(ctx context.Context, tenantID, productID uuid.UUID) (*domain.SalesOrderDetail, error) {
	var detail domain.SalesOrderDetail

	err := r.db(ctx).WithContext(ctx).
		Joins("JOIN oms.oms_sales_orders AS so ON so.id = oms_sales_order_details.sales_order_id").
		Where("oms_sales_order_details.tenant_id = ?", tenantID).
		Where("oms_sales_order_details.product_id = ?", productID).
		Where("so.order_status IN ?", []domain.OrderStatus{domain.OrderStatusConfirmed, domain.OrderStatusPartial}).
		Where("oms_sales_order_details.ordered_qty > (oms_sales_order_details.shipped_qty + oms_sales_order_details.allocated_qty)").
		Order("so.priority_level ASC"). // 1 is highest priority
		Order("so.sla_deadline ASC NULLS LAST").
		Order("so.order_date ASC").
		First(&detail).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil // No demand found
		}
		return nil, err
	}

	return &detail, nil
}
