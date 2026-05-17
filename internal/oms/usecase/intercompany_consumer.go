package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	"github.com/rifqyar/wms-backend/internal/oms/domain"
	"github.com/rifqyar/wms-backend/internal/oms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

const (
	EventPurchaseOrderCreated          = "PurchaseOrderCreated"
	EventPurchaseOrderCreatedLegacy    = "PurchaseOrderCreatedEvent"
	EventIntercompanySalesOrderCreated = "IntercompanySalesOrderCreated"
	EventIntercompanySalesOrderFailed  = "IntercompanySalesOrderFailed"
)

type purchaseOrderCreatedPayload struct {
	TenantID        uuid.UUID `json:"tenant_id"`
	PurchaseOrderID uuid.UUID `json:"purchase_order_id"`
	SupplierID      uuid.UUID `json:"supplier_id"`
	PONo            string    `json:"po_no"`
}

// IntercompanyPurchaseOrderConsumer asynchronously creates supplier-side SOs
// from buyer-side POs. It never runs inside the original PO transaction.
type IntercompanyPurchaseOrderConsumer struct {
	uow        transaction.UnitOfWork
	orderRepo  repository.OrderRepository
	lookupRepo repository.MasterLookupRepository
	log        *zap.Logger
}

func NewIntercompanyPurchaseOrderConsumer(
	uow transaction.UnitOfWork,
	orderRepo repository.OrderRepository,
	lookupRepo repository.MasterLookupRepository,
	log *zap.Logger,
) *IntercompanyPurchaseOrderConsumer {
	return &IntercompanyPurchaseOrderConsumer{uow: uow, orderRepo: orderRepo, lookupRepo: lookupRepo, log: log}
}

func (c *IntercompanyPurchaseOrderConsumer) Handle(ctx context.Context, record *int_domain.IntegrationOutbox) error {
	var payload purchaseOrderCreatedPayload
	if err := json.Unmarshal(record.EventPayload, &payload); err != nil {
		return fmt.Errorf("decode purchase order event: %w", err)
	}
	if payload.TenantID == uuid.Nil {
		payload.TenantID = record.TenantID
	}
	if payload.PurchaseOrderID == uuid.Nil {
		payload.PurchaseOrderID = record.AggregateID
	}

	err := c.uow.Do(ctx, func(txCtx context.Context) error {
		return c.createSupplierSalesOrder(txCtx, payload)
	})
	if err != nil {
		c.publishFailure(ctx, payload, err)
		return err
	}
	return nil
}

func (c *IntercompanyPurchaseOrderConsumer) createSupplierSalesOrder(ctx context.Context, payload purchaseOrderCreatedPayload) error {
	po, err := c.orderRepo.FindPurchaseOrderByID(ctx, payload.TenantID, payload.PurchaseOrderID)
	if err != nil {
		return err
	}

	supplier, err := c.lookupRepo.FindSupplierByID(ctx, po.TenantID, po.SupplierID)
	if err != nil {
		return err
	}
	if supplier.InternalTenantID == nil {
		c.log.Debug("intercompany: supplier is external, skipping",
			zap.String("purchase_order_id", po.ID.String()),
			zap.String("supplier_id", po.SupplierID.String()),
		)
		return nil
	}
	sellerTenantID := *supplier.InternalTenantID

	existing, err := c.orderRepo.FindBySourceDocument(ctx, sellerTenantID, "PURCHASE_ORDER", po.ID)
	if err == nil {
		if po.LinkedSalesOrderID == nil {
			return c.orderRepo.UpdatePurchaseOrderIntercompanyLink(ctx, po.TenantID, po.ID, existing.ID, existing.OrderNo, sellerTenantID)
		}
		return nil
	}
	if !isNotFound(err) {
		return err
	}

	customer, err := c.lookupRepo.FindCustomerByInternalTenant(ctx, sellerTenantID, po.TenantID)
	if err != nil {
		return fmt.Errorf("buyer tenant customer mapping missing in seller tenant: %w", err)
	}

	salesOrder := &domain.SalesOrder{
		ID:                    uuid.New(),
		TenantID:              sellerTenantID,
		OrderNo:               generateSalesOrderNo(time.Now().UTC()),
		CustomerID:            customer.ID,
		CustomerCode:          customer.CustomerCode,
		OrderStatus:           domain.OrderStatusDraft,
		OrderDate:             time.Now().UTC(),
		RequestedShipDate:     po.ExpectedArrivalDate,
		PriorityLevel:         domain.PriorityNormal,
		DeliveryAddress:       po.DeliveryAddress,
		BillingAddress:        po.BillingAddress,
		SourceDocumentType:    "PURCHASE_ORDER",
		SourceDocumentID:      &po.ID,
		SourceDocumentNo:      po.PONo,
		LinkedPurchaseOrderID: &po.ID,
		LinkedDocumentType:    "PURCHASE_ORDER",
		LinkedDocumentID:      &po.ID,
		LinkedDocumentNo:      po.PONo,
		Intercompany:          true,
		BuyingTenantID:        &po.TenantID,
		SellingTenantID:       &sellerTenantID,
		CreatedBy:             po.CreatedBy,
	}

	for i, poLine := range po.Details {
		buyerProduct, err := c.lookupRepo.FindProductByID(ctx, po.TenantID, poLine.ProductID)
		if err != nil {
			return fmt.Errorf("buyer product lookup failed: %w", err)
		}
		sellerProduct, err := c.lookupRepo.FindProductBySKU(ctx, sellerTenantID, buyerProduct.SKUCode)
		if err != nil {
			return fmt.Errorf("seller product sku mapping missing for %s: %w", buyerProduct.SKUCode, err)
		}
		snapshot, _ := json.Marshal(map[string]any{
			"buyer_product_id":  poLine.ProductID,
			"sku_code":          sellerProduct.SKUCode,
			"sku_name":          sellerProduct.SKUName,
			"uom":               sellerProduct.UOM,
			"source_po_line_id": poLine.ID,
		})
		salesOrder.Details = append(salesOrder.Details, domain.SalesOrderDetail{
			ID:              uuid.New(),
			TenantID:        sellerTenantID,
			SalesOrderID:    salesOrder.ID,
			LineNo:          i + 1,
			ProductID:       sellerProduct.ID,
			OrderedQty:      poLine.OrderedQty,
			LineStatus:      domain.LineStatusOpen,
			ProductSnapshot: snapshot,
		})
	}
	if len(salesOrder.Details) == 0 {
		return apperr.ErrBadRequest("purchase order must have at least one line")
	}

	if err := c.orderRepo.Save(ctx, salesOrder); err != nil {
		return err
	}
	if err := c.orderRepo.UpdatePurchaseOrderIntercompanyLink(ctx, po.TenantID, po.ID, salesOrder.ID, salesOrder.OrderNo, sellerTenantID); err != nil {
		return err
	}
	return saveSalesOrderEvent(ctx, sellerTenantID, salesOrder.ID, EventIntercompanySalesOrderCreated, map[string]any{
		"buying_tenant_id":     po.TenantID,
		"selling_tenant_id":    sellerTenantID,
		"purchase_order_id":    po.ID,
		"purchase_order_no":    po.PONo,
		"sales_order_id":       salesOrder.ID,
		"sales_order_no":       salesOrder.OrderNo,
		"source_document_type": "PURCHASE_ORDER",
	})
}

func (c *IntercompanyPurchaseOrderConsumer) publishFailure(ctx context.Context, payload purchaseOrderCreatedPayload, cause error) {
	eventPayload, _ := json.Marshal(map[string]any{
		"tenant_id":         payload.TenantID,
		"purchase_order_id": payload.PurchaseOrderID,
		"supplier_id":       payload.SupplierID,
		"error":             cause.Error(),
	})
	err := c.uow.Do(ctx, func(txCtx context.Context) error {
		return transaction.GetTx(txCtx, nil).Create(&int_domain.IntegrationOutbox{
			ID:            uuid.New(),
			TenantID:      payload.TenantID,
			AggregateType: "PurchaseOrder",
			AggregateID:   payload.PurchaseOrderID,
			EventType:     EventIntercompanySalesOrderFailed,
			EventPayload:  eventPayload,
		}).Error
	})
	if err != nil {
		c.log.Error("intercompany: failed to publish failure event", zap.Error(err), zap.NamedError("cause", cause))
	}
}

func isNotFound(err error) bool {
	var appErr *apperr.AppError
	return errors.As(err, &appErr) && appErr.Code == apperr.CodeNotFound
}
