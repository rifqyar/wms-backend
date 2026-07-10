// Package repository defines OMS persistence interfaces and implementations.
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	invDomain "github.com/rifqyar/wms-backend/internal/inventory/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/oms/domain"
	wmsDomain "github.com/rifqyar/wms-backend/internal/wms/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// OrderRepository defines the OMS order persistence contract.
type OrderRepository interface {
	Save(ctx context.Context, order *domain.SalesOrder) error
	FindByID(ctx context.Context, tenantID, orderID uuid.UUID) (*domain.SalesOrder, error)
	FindByOrderNumber(ctx context.Context, tenantID uuid.UUID, orderNumber string) (*domain.SalesOrder, error)
	FindBySourceDocument(ctx context.Context, tenantID uuid.UUID, sourceType string, sourceID uuid.UUID) (*domain.SalesOrder, error)
	List(ctx context.Context, tenantID uuid.UUID, limit, offset int, status *domain.OrderStatus) ([]*domain.SalesOrder, int64, error)
	Update(ctx context.Context, order *domain.SalesOrder) error
	ReplaceSalesOrderDetails(ctx context.Context, tenantID, orderID uuid.UUID, details []domain.SalesOrderDetail) error
	SaveStatusHistory(ctx context.Context, history *domain.OrderStatusHistory) error
	SaveOrderHold(ctx context.Context, hold *domain.OrderHold) error
	FindActiveHold(ctx context.Context, tenantID, orderID uuid.UUID) (*domain.OrderHold, error)
	ReleaseActiveHolds(ctx context.Context, tenantID, orderID uuid.UUID, releasedBy *uuid.UUID, releaseReason string) error
	MarkSalesOrderLinesOnHold(ctx context.Context, tenantID, orderID uuid.UUID) error
	ReleaseOutboundAllocationsForHold(ctx context.Context, tenantID, orderID uuid.UUID, heldBy *uuid.UUID, reason string) error
	RestoreSalesOrderLinesAfterHold(ctx context.Context, tenantID, orderID uuid.UUID) error
	GetSoftAvailableQty(ctx context.Context, tenantID, warehouseID, productID uuid.UUID) (float64, error)
	SaveAllocations(ctx context.Context, allocations []domain.Allocation) error
	UpdateSalesOrderDetailAllocation(ctx context.Context, detail *domain.SalesOrderDetail) error
	UpdateSalesOrderStatus(ctx context.Context, tenantID, orderID uuid.UUID, status domain.OrderStatus) error
	CreateOutboundFromSalesOrder(ctx context.Context, outbound *wmsDomain.OutboundHeader) error
	CancelOutboundForSalesOrder(ctx context.Context, tenantID, orderID uuid.UUID, cancelledBy *uuid.UUID, reason string) error
	SavePurchaseOrder(ctx context.Context, order *domain.PurchaseOrder) error
	FindPurchaseOrderByID(ctx context.Context, tenantID, orderID uuid.UUID) (*domain.PurchaseOrder, error)
	UpdatePurchaseOrderStatus(ctx context.Context, tenantID, orderID uuid.UUID, status domain.POStatus) error
	UpdatePurchaseOrderIntercompanyLink(ctx context.Context, tenantID, poID, soID uuid.UUID, soNo string, sellerTenantID uuid.UUID) error
	IncrementPurchaseOrderReceivedQty(ctx context.Context, tenantID, orderID, productID uuid.UUID, qty float64) error
	RefreshPurchaseOrderReceiptStatus(ctx context.Context, tenantID, orderID uuid.UUID) error
	ListPurchaseOrders(ctx context.Context, tenantID uuid.UUID, limit, offset int, status *domain.POStatus) ([]*domain.PurchaseOrder, int64, error)
	ListAllocations(ctx context.Context, tenantID uuid.UUID, limit, offset int, salesOrderID, warehouseID *uuid.UUID, status *domain.AllocationStatus) ([]*domain.Allocation, int64, error)
	ListOrderStatusHistory(ctx context.Context, tenantID, orderID uuid.UUID) ([]*domain.OrderStatusHistory, error)
	ListReturnOrders(ctx context.Context, tenantID uuid.UUID, limit, offset int, status *domain.RMALifecycle) ([]*domain.ReturnOrder, int64, error)
	FindReturnOrderByID(ctx context.Context, tenantID, returnID uuid.UUID) (*domain.ReturnOrder, error)
	SaveReturnOrder(ctx context.Context, order *domain.ReturnOrder) error
	UpdateReturnOrder(ctx context.Context, order *domain.ReturnOrder) error
	UpdateReturnOrderStatus(ctx context.Context, tenantID, returnID uuid.UUID, status domain.RMALifecycle) error
	UpdateReturnOrderDetails(ctx context.Context, details []domain.ReturnOrderDetail) error
	SaveReturnOrderNote(ctx context.Context, note *domain.ReturnOrderNote) error
	ListReturnOrderNotes(ctx context.Context, tenantID, returnID uuid.UUID) ([]*domain.ReturnOrderNote, error)
	SaveReturnStatusHistory(ctx context.Context, history *domain.ReturnStatusHistory) error
	ListReturnStatusHistory(ctx context.Context, tenantID, returnID uuid.UUID) ([]*domain.ReturnStatusHistory, error)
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
		Where("tenant_id = ? AND order_no = ?", tenantID, num).
		First(&order).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("sales order")
	}
	return &order, err
}

func (r *orderRepository) FindBySourceDocument(ctx context.Context, tenantID uuid.UUID, sourceType string, sourceID uuid.UUID) (*domain.SalesOrder, error) {
	var order domain.SalesOrder
	err := r.db(ctx).WithContext(ctx).
		Preload("Details").
		Where("tenant_id = ? AND source_document_type = ? AND source_document_id = ?", tenantID, sourceType, sourceID).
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

func (r *orderRepository) ReplaceSalesOrderDetails(ctx context.Context, tenantID, orderID uuid.UUID, details []domain.SalesOrderDetail) error {
	db := r.db(ctx).WithContext(ctx)
	if err := db.Where("tenant_id = ? AND sales_order_id = ?", tenantID, orderID).
		Delete(&domain.SalesOrderDetail{}).Error; err != nil {
		return err
	}
	if len(details) == 0 {
		return nil
	}
	return db.Create(&details).Error
}

func (r *orderRepository) SaveStatusHistory(ctx context.Context, history *domain.OrderStatusHistory) error {
	return r.db(ctx).WithContext(ctx).Create(history).Error
}

func (r *orderRepository) SaveOrderHold(ctx context.Context, hold *domain.OrderHold) error {
	return r.db(ctx).WithContext(ctx).Create(hold).Error
}

func (r *orderRepository) FindActiveHold(ctx context.Context, tenantID, orderID uuid.UUID) (*domain.OrderHold, error) {
	var hold domain.OrderHold
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND sales_order_id = ? AND released_at IS NULL", tenantID, orderID).
		Order("created_at DESC").
		First(&hold).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("active order hold")
	}
	return &hold, err
}

func (r *orderRepository) ReleaseActiveHolds(ctx context.Context, tenantID, orderID uuid.UUID, releasedBy *uuid.UUID, releaseReason string) error {
	updates := map[string]any{
		"released_at":    gorm.Expr("NOW()"),
		"release_reason": releaseReason,
	}
	if releasedBy != nil {
		updates["released_by"] = *releasedBy
	}
	res := r.db(ctx).WithContext(ctx).
		Model(&domain.OrderHold{}).
		Where("tenant_id = ? AND sales_order_id = ? AND released_at IS NULL", tenantID, orderID).
		Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apperr.ErrConflict("sales order has no active hold to release")
	}
	return nil
}

func (r *orderRepository) MarkSalesOrderLinesOnHold(ctx context.Context, tenantID, orderID uuid.UUID) error {
	return r.db(ctx).WithContext(ctx).
		Model(&domain.SalesOrderDetail{}).
		Where("tenant_id = ? AND sales_order_id = ?", tenantID, orderID).
		Where("line_status NOT IN ?", []domain.LineStatus{domain.LineStatusShipped, domain.LineStatusClosed, domain.LineStatusCancelled}).
		Update("line_status", domain.LineStatusOnHold).Error
}

func (r *orderRepository) activeOutboundIDsForSalesOrder(ctx context.Context, tenantID, orderID uuid.UUID) ([]uuid.UUID, error) {
	db := r.db(ctx).WithContext(ctx)
	var outboundIDs []uuid.UUID
	err := db.Model(&wmsDomain.OutboundHeader{}).
		Where("tenant_id = ? AND sales_order_id = ?", tenantID, orderID).
		Where("outbound_status NOT IN ?", []wmsDomain.OutboundStatus{wmsDomain.OutboundStatusCancelled, wmsDomain.OutboundStatusShipped}).
		Pluck("id", &outboundIDs).Error
	return outboundIDs, err
}

func (r *orderRepository) releaseOutboundReservationsForSalesOrder(ctx context.Context, tenantID, orderID uuid.UUID, actorID *uuid.UUID, movementPrefix string) ([]uuid.UUID, error) {
	db := r.db(ctx).WithContext(ctx)
	outboundIDs, err := r.activeOutboundIDsForSalesOrder(ctx, tenantID, orderID)
	if err != nil {
		return nil, err
	}
	if len(outboundIDs) == 0 {
		return outboundIDs, nil
	}

	var reservations []invDomain.InventoryReservation
	if err := db.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("tenant_id = ? AND source_document_id IN ?", tenantID, outboundIDs).
		Find(&reservations).Error; err != nil {
		return outboundIDs, err
	}

	now := time.Now().UTC()
	for i := range reservations {
		res := &reservations[i]
		if res.SourceBinID == nil {
			return outboundIDs, fmt.Errorf("cannot release reservation %s: source bin is empty", res.ID)
		}

		var balance invDomain.InventoryBalance
		if err := db.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("tenant_id = ? AND warehouse_id = ? AND product_id = ? AND bin_location_id = ? AND inventory_status = ? AND batch_no = ? AND serial_no = ?",
				res.TenantID, res.WarehouseID, res.ProductID, *res.SourceBinID, invDomain.InventoryStatusAvailable, res.BatchNo, res.SerialNo).
			First(&balance).Error; err != nil {
			return outboundIDs, fmt.Errorf("find reserved stock for release: %w", err)
		}
		if err := balance.ReleaseAllocation(res.QtyReserved); err != nil {
			return outboundIDs, fmt.Errorf("release allocation: %w", err)
		}
		if err := db.Model(&invDomain.InventoryBalance{}).
			Where("tenant_id = ? AND warehouse_id = ? AND product_id = ? AND bin_location_id = ? AND inventory_status = ? AND batch_no = ? AND serial_no = ?",
				balance.TenantID, balance.WarehouseID, balance.ProductID, balance.BinLocationID, balance.InventoryStatus, balance.BatchNo, balance.SerialNo).
			Updates(map[string]any{
				"qty_on_hand":   balance.QtyOnHand,
				"qty_allocated": balance.QtyAllocated,
				"qty_available": balance.QtyAvailable,
				"updated_at":    balance.UpdatedAt,
			}).Error; err != nil {
			return outboundIDs, fmt.Errorf("update stock balance on release: %w", err)
		}

		movement := invDomain.NewInventoryMovement(
			res.TenantID,
			res.WarehouseID,
			res.ProductID,
			res.SourceDocumentID,
			fmt.Sprintf("%s-%s-%s", movementPrefix, now.Format("20060102"), res.ID.String()[:8]),
			invDomain.MovementTypeRelease,
			invDomain.ReferenceTypeOutbound,
			res.SourceBinID,
			*res.SourceBinID,
			balance.InventoryStatus,
			res.BatchNo,
			res.SerialNo,
			res.QtyReserved,
			"EA",
			now,
			actorID,
		)
		if err := db.Create(movement).Error; err != nil {
			return outboundIDs, fmt.Errorf("append release movement: %w", err)
		}
	}

	if err := db.Where("tenant_id = ? AND source_document_id IN ?", tenantID, outboundIDs).
		Delete(&invDomain.InventoryReservation{}).Error; err != nil {
		return outboundIDs, err
	}

	return outboundIDs, nil
}

func (r *orderRepository) ReleaseOutboundAllocationsForHold(ctx context.Context, tenantID, orderID uuid.UUID, heldBy *uuid.UUID, reason string) error {
	db := r.db(ctx).WithContext(ctx)

	outboundIDs, err := r.releaseOutboundReservationsForSalesOrder(ctx, tenantID, orderID, heldBy, "REL-HOLD")
	if err != nil {
		return err
	}

	if err := db.Model(&domain.Allocation{}).
		Where("tenant_id = ? AND sales_order_id = ?", tenantID, orderID).
		Where("allocation_status IN ?", []domain.AllocationStatus{domain.AllocationStatusPending, domain.AllocationStatusAllocated}).
		Update("allocation_status", domain.AllocationStatusReleased).Error; err != nil {
		return err
	}

	updates := map[string]any{
		"outbound_status": wmsDomain.OutboundStatusCancelled,
		"cancelled_at":    gorm.Expr("NOW()"),
		"cancel_reason":   "sales order on hold: " + reason,
	}
	if heldBy != nil {
		updates["cancelled_by"] = *heldBy
	}
	if err := db.Model(&wmsDomain.OutboundHeader{}).
		Where("tenant_id = ? AND sales_order_id = ?", tenantID, orderID).
		Where("outbound_status NOT IN ?", []wmsDomain.OutboundStatus{wmsDomain.OutboundStatusCancelled, wmsDomain.OutboundStatusShipped}).
		Updates(updates).Error; err != nil {
		return err
	}
	if len(outboundIDs) == 0 {
		return nil
	}
	return db.Model(&wmsDomain.OutboundDetail{}).
		Where("tenant_id = ? AND outbound_header_id IN (?)", tenantID, outboundIDs).
		Where("line_status NOT IN ?", []wmsDomain.OutboundLineStatus{wmsDomain.OutboundLineShipped, wmsDomain.OutboundLineCancelled}).
		Update("line_status", wmsDomain.OutboundLineOnHold).Error
}

func (r *orderRepository) RestoreSalesOrderLinesAfterHold(ctx context.Context, tenantID, orderID uuid.UUID) error {
	return r.db(ctx).WithContext(ctx).Exec(`
		UPDATE oms.oms_sales_order_details
		SET line_status = CASE
			WHEN shipped_qty >= ordered_qty THEN ?::smallint
			WHEN allocated_qty >= ordered_qty THEN ?::smallint
			WHEN allocated_qty > 0 THEN ?::smallint
			ELSE ?::smallint
		END
		WHERE tenant_id = ?
		  AND sales_order_id = ?
		  AND line_status = ?
	`, domain.LineStatusClosed, domain.LineStatusAllocated, domain.LineStatusPartiallyAllocated, domain.LineStatusOpen, tenantID, orderID, domain.LineStatusOnHold).Error
}

func (r *orderRepository) GetSoftAvailableQty(ctx context.Context, tenantID, warehouseID, productID uuid.UUID) (float64, error) {
	tx := r.db(ctx).WithContext(ctx)

	var availableQty float64
	if err := tx.Table("inventory.inv_inventory_balance AS ib").
		Joins("JOIN shared.shared_bin_locations AS b ON b.id = ib.bin_location_id AND b.tenant_id = ib.tenant_id AND b.warehouse_id = ib.warehouse_id").
		Select("COALESCE(SUM(ib.qty_available), 0)").
		Where("ib.tenant_id = ? AND ib.warehouse_id = ? AND ib.product_id = ?", tenantID, warehouseID, productID).
		Where("ib.inventory_status = ?", 1).
		Where("b.bin_type = ? AND b.is_active = ?", 2, true).
		Scan(&availableQty).Error; err != nil {
		return 0, fmt.Errorf("read live availability: %w", err)
	}

	var softAllocated float64
	if err := tx.Model(&domain.Allocation{}).
		Select("COALESCE(SUM(allocated_qty), 0)").
		Where("tenant_id = ? AND warehouse_id = ? AND product_id = ?", tenantID, warehouseID, productID).
		Where("allocation_status IN ?", []domain.AllocationStatus{domain.AllocationStatusPending, domain.AllocationStatusAllocated}).
		Scan(&softAllocated).Error; err != nil {
		return 0, err
	}

	qty := availableQty - softAllocated
	if qty < 0 {
		return 0, nil
	}
	return qty, nil
}

func (r *orderRepository) SaveAllocations(ctx context.Context, allocations []domain.Allocation) error {
	if len(allocations) == 0 {
		return nil
	}
	return r.db(ctx).WithContext(ctx).Create(&allocations).Error
}

func (r *orderRepository) UpdateSalesOrderDetailAllocation(ctx context.Context, detail *domain.SalesOrderDetail) error {
	return r.db(ctx).WithContext(ctx).
		Model(&domain.SalesOrderDetail{}).
		Where("tenant_id = ? AND id = ?", detail.TenantID, detail.ID).
		Updates(map[string]any{
			"allocated_qty": detail.AllocatedQty,
			"backorder_qty": detail.BackorderQty,
			"line_status":   detail.LineStatus,
		}).Error
}

func (r *orderRepository) UpdateSalesOrderStatus(ctx context.Context, tenantID, orderID uuid.UUID, status domain.OrderStatus) error {
	res := r.db(ctx).WithContext(ctx).
		Model(&domain.SalesOrder{}).
		Where("tenant_id = ? AND id = ?", tenantID, orderID).
		Update("order_status", status)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apperr.ErrNotFound("sales order")
	}
	return nil
}

func (r *orderRepository) CreateOutboundFromSalesOrder(ctx context.Context, outbound *wmsDomain.OutboundHeader) error {
	return r.db(ctx).WithContext(ctx).Create(outbound).Error
}

func (r *orderRepository) CancelOutboundForSalesOrder(ctx context.Context, tenantID, orderID uuid.UUID, cancelledBy *uuid.UUID, reason string) error {
	db := r.db(ctx).WithContext(ctx)
	outboundIDs, err := r.releaseOutboundReservationsForSalesOrder(ctx, tenantID, orderID, cancelledBy, "REL-CANCEL")
	if err != nil {
		return err
	}

	updates := map[string]any{
		"outbound_status": wmsDomain.OutboundStatusCancelled,
		"cancelled_at":    gorm.Expr("NOW()"),
		"cancel_reason":   reason,
	}
	if cancelledBy != nil {
		updates["cancelled_by"] = *cancelledBy
	}

	if err := db.Model(&wmsDomain.OutboundHeader{}).
		Where("tenant_id = ? AND sales_order_id = ?", tenantID, orderID).
		Where("outbound_status <> ?", wmsDomain.OutboundStatusShipped).
		Updates(updates).Error; err != nil {
		return err
	}
	if len(outboundIDs) > 0 {
		if err := db.Model(&wmsDomain.OutboundDetail{}).
			Where("tenant_id = ? AND outbound_header_id IN ?", tenantID, outboundIDs).
			Where("line_status <> ?", wmsDomain.OutboundLineShipped).
			Update("line_status", wmsDomain.OutboundLineCancelled).Error; err != nil {
			return err
		}
	}
	return db.Model(&domain.Allocation{}).
		Where("tenant_id = ? AND sales_order_id = ?", tenantID, orderID).
		Where("allocation_status IN ?", []domain.AllocationStatus{domain.AllocationStatusPending, domain.AllocationStatusAllocated}).
		Update("allocation_status", domain.AllocationStatusCancelled).Error
}

func (r *orderRepository) SavePurchaseOrder(ctx context.Context, order *domain.PurchaseOrder) error {
	return r.db(ctx).WithContext(ctx).Create(order).Error
}

func (r *orderRepository) FindPurchaseOrderByID(ctx context.Context, tenantID, orderID uuid.UUID) (*domain.PurchaseOrder, error) {
	var order domain.PurchaseOrder
	err := r.db(ctx).WithContext(ctx).
		Preload("Details").
		Where("tenant_id = ? AND id = ?", tenantID, orderID).
		First(&order).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("purchase order")
	}
	return &order, err
}

func (r *orderRepository) UpdatePurchaseOrderStatus(ctx context.Context, tenantID, orderID uuid.UUID, status domain.POStatus) error {
	res := r.db(ctx).WithContext(ctx).
		Model(&domain.PurchaseOrder{}).
		Where("tenant_id = ? AND id = ?", tenantID, orderID).
		Update("po_status", status)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apperr.ErrNotFound("purchase order")
	}
	return nil
}

func (r *orderRepository) UpdatePurchaseOrderIntercompanyLink(ctx context.Context, tenantID, poID, soID uuid.UUID, soNo string, sellerTenantID uuid.UUID) error {
	res := r.db(ctx).WithContext(ctx).
		Model(&domain.PurchaseOrder{}).
		Where("tenant_id = ? AND id = ?", tenantID, poID).
		Updates(map[string]any{
			"linked_sales_order_id": soID,
			"linked_document_type":  "SALES_ORDER",
			"linked_document_id":    soID,
			"linked_document_no":    soNo,
			"intercompany":          true,
			"buying_tenant_id":      tenantID,
			"selling_tenant_id":     sellerTenantID,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apperr.ErrNotFound("purchase order")
	}
	return nil
}

func (r *orderRepository) IncrementPurchaseOrderReceivedQty(ctx context.Context, tenantID, orderID, productID uuid.UUID, qty float64) error {
	res := r.db(ctx).WithContext(ctx).
		Model(&domain.PurchaseOrderDetail{}).
		Where("tenant_id = ? AND purchase_order_id = ? AND product_id = ?", tenantID, orderID, productID).
		Where("received_qty + ? <= ordered_qty", qty).
		UpdateColumn("received_qty", gorm.Expr("received_qty + ?", qty))
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apperr.ErrValidation("purchase order received quantity exceeds ordered quantity")
	}
	return nil
}

func (r *orderRepository) RefreshPurchaseOrderReceiptStatus(ctx context.Context, tenantID, orderID uuid.UUID) error {
	var totals struct {
		Ordered  float64
		Received float64
	}
	if err := r.db(ctx).WithContext(ctx).
		Model(&domain.PurchaseOrderDetail{}).
		Select("COALESCE(SUM(ordered_qty), 0) AS ordered, COALESCE(SUM(received_qty), 0) AS received").
		Where("tenant_id = ? AND purchase_order_id = ?", tenantID, orderID).
		Scan(&totals).Error; err != nil {
		return err
	}

	status := domain.POStatusReceiving
	if totals.Ordered > 0 && totals.Received >= totals.Ordered {
		status = domain.POStatusFulfilled
	}
	return r.UpdatePurchaseOrderStatus(ctx, tenantID, orderID, status)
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

func (r *orderRepository) ListAllocations(
	ctx context.Context,
	tenantID uuid.UUID,
	limit, offset int,
	salesOrderID, warehouseID *uuid.UUID,
	status *domain.AllocationStatus,
) ([]*domain.Allocation, int64, error) {
	var (
		rows  []*domain.Allocation
		total int64
	)
	q := r.db(ctx).WithContext(ctx).Where("tenant_id = ?", tenantID)
	if salesOrderID != nil {
		q = q.Where("sales_order_id = ?", *salesOrderID)
	}
	if warehouseID != nil {
		q = q.Where("warehouse_id = ?", *warehouseID)
	}
	if status != nil {
		q = q.Where("allocation_status = ?", *status)
	}
	q.Model(&domain.Allocation{}).Count(&total)

	err := q.Order("allocated_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&rows).Error
	return rows, total, err
}

func (r *orderRepository) ListOrderStatusHistory(ctx context.Context, tenantID, orderID uuid.UUID) ([]*domain.OrderStatusHistory, error) {
	var rows []*domain.OrderStatusHistory
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND sales_order_id = ?", tenantID, orderID).
		Order("changed_at ASC").
		Find(&rows).Error
	return rows, err
}

func (r *orderRepository) ListReturnOrders(
	ctx context.Context,
	tenantID uuid.UUID,
	limit, offset int,
	status *domain.RMALifecycle,
) ([]*domain.ReturnOrder, int64, error) {
	var (
		rows  []*domain.ReturnOrder
		total int64
	)
	q := r.db(ctx).WithContext(ctx).Where("tenant_id = ?", tenantID)
	if status != nil {
		q = q.Where("return_status = ?", *status)
	}
	q.Model(&domain.ReturnOrder{}).Count(&total)

	err := q.Preload("Details").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&rows).Error
	return rows, total, err
}

func (r *orderRepository) FindReturnOrderByID(ctx context.Context, tenantID, returnID uuid.UUID) (*domain.ReturnOrder, error) {
	var order domain.ReturnOrder
	err := r.db(ctx).WithContext(ctx).
		Preload("Details").
		Where("tenant_id = ? AND id = ?", tenantID, returnID).
		First(&order).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("return order")
	}
	return &order, err
}

func (r *orderRepository) SaveReturnOrder(ctx context.Context, order *domain.ReturnOrder) error {
	return r.db(ctx).WithContext(ctx).Create(order).Error
}

func (r *orderRepository) UpdateReturnOrder(ctx context.Context, order *domain.ReturnOrder) error {
	return r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND id = ?", order.TenantID, order.ID).
		Save(order).Error
}

func (r *orderRepository) UpdateReturnOrderStatus(ctx context.Context, tenantID, returnID uuid.UUID, status domain.RMALifecycle) error {
	res := r.db(ctx).WithContext(ctx).
		Model(&domain.ReturnOrder{}).
		Where("tenant_id = ? AND id = ?", tenantID, returnID).
		Update("return_status", status)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apperr.ErrNotFound("return order")
	}
	return nil
}

func (r *orderRepository) UpdateReturnOrderDetails(ctx context.Context, details []domain.ReturnOrderDetail) error {
	for _, d := range details {
		if err := r.db(ctx).WithContext(ctx).
			Where("tenant_id = ? AND id = ?", d.TenantID, d.ID).
			Updates(map[string]any{
				"accepted_qty":     d.AcceptedQty,
				"rejected_qty":     d.RejectedQty,
				"disposition_code": d.DispositionCode,
				"reason_code":      d.ReasonCode,
				"line_status":      d.LineStatus,
			}).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *orderRepository) SaveReturnOrderNote(ctx context.Context, note *domain.ReturnOrderNote) error {
	return r.db(ctx).WithContext(ctx).Create(note).Error
}

func (r *orderRepository) ListReturnOrderNotes(ctx context.Context, tenantID, returnID uuid.UUID) ([]*domain.ReturnOrderNote, error) {
	var rows []*domain.ReturnOrderNote
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND return_order_id = ?", tenantID, returnID).
		Order("created_at ASC").
		Find(&rows).Error
	return rows, err
}

func (r *orderRepository) SaveReturnStatusHistory(ctx context.Context, history *domain.ReturnStatusHistory) error {
	return r.db(ctx).WithContext(ctx).Create(history).Error
}

func (r *orderRepository) ListReturnStatusHistory(ctx context.Context, tenantID, returnID uuid.UUID) ([]*domain.ReturnStatusHistory, error) {
	var rows []*domain.ReturnStatusHistory
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND return_order_id = ?", tenantID, returnID).
		Order("changed_at ASC").
		Find(&rows).Error
	return rows, err
}
