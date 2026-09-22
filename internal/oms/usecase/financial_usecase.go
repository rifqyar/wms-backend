package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/oms/domain"
	"github.com/rifqyar/wms-backend/internal/oms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type GenerateCreditMemoInput struct {
	TenantID  uuid.UUID
	ReturnID  uuid.UUID
	CreatedBy *uuid.UUID
}

type GenerateCreditMemoOutput struct {
	CreditMemoID uuid.UUID
	CreditMemoNo string
	TotalAmount  float64
}

type GenerateCreditMemoFromRMAUseCase struct {
	uow       transaction.UnitOfWork
	orderRepo repository.OrderRepository
	billingRepo repository.BillingRepository
	log       *zap.Logger
}

func NewGenerateCreditMemoFromRMAUseCase(
	uow transaction.UnitOfWork,
	orderRepo repository.OrderRepository,
	billingRepo repository.BillingRepository,
	log *zap.Logger,
) *GenerateCreditMemoFromRMAUseCase {
	return &GenerateCreditMemoFromRMAUseCase{uow: uow, orderRepo: orderRepo, billingRepo: billingRepo, log: log}
}

func (uc *GenerateCreditMemoFromRMAUseCase) Execute(ctx context.Context, input GenerateCreditMemoInput) (*GenerateCreditMemoOutput, error) {
	var output *GenerateCreditMemoOutput
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		returnOrder, err := uc.orderRepo.FindReturnOrderByID(txCtx, input.TenantID, input.ReturnID)
		if err != nil {
			return err
		}
		if returnOrder.ReturnStatus != domain.RMACompleted && returnOrder.ReturnStatus != domain.RMAAccepted && returnOrder.ReturnStatus != domain.RMAPartiallyAccepted {
			return apperr.ErrBadRequest("RMA must be completed, accepted, or partially accepted before generating a credit memo")
		}

		idempotencyKey := fmt.Sprintf("CM:%s", returnOrder.ID)
		existing, err := uc.billingRepo.FindExistingARCreditMemoByIdempotency(txCtx, input.TenantID, idempotencyKey)
		if err == nil && existing != nil {
			output = &GenerateCreditMemoOutput{
				CreditMemoID: existing.ID,
				CreditMemoNo: existing.CreditMemoNo,
				TotalAmount:  existing.TotalAmount,
			}
			return nil
		}
		if err != nil && !isNotFound(err) {
			return err
		}

		var salesOrder *domain.SalesOrder
		var soLines []domain.SalesOrderDetail
		if returnOrder.SalesOrderID != nil {
			salesOrder, err = uc.orderRepo.FindByID(txCtx, input.TenantID, *returnOrder.SalesOrderID)
			if err != nil {
				uc.log.Warn("sales order not found for credit memo pricing, defaulting to zero unit price", zap.Error(err))
			} else {
				soLines = salesOrder.Details
			}
		}

		lines := make([]domain.ARCreditMemoLine, 0, len(returnOrder.Details))
		var subtotal, totalTax, totalDiscount, total float64
		for i, detail := range returnOrder.Details {
			creditedQty := detail.AcceptedQty
			if creditedQty <= 0 {
				creditedQty = detail.ReturnedQty
			}
			if creditedQty <= 0 {
				continue
			}

			var unitPrice float64
			var soDetailID *uuid.UUID
			for _, soLine := range soLines {
				if detail.SalesOrderDetailID != nil && soLine.ID == *detail.SalesOrderDetailID {
					unitPrice = soLine.UnitPrice
					soDetailID = &soLine.ID
					break
				}
			}

			lineDiscount := prorate(0, 0, creditedQty)
			if len(soLines) > 0 && detail.SalesOrderDetailID != nil {
				for _, soLine := range soLines {
					if soLine.ID == *detail.SalesOrderDetailID {
						lineDiscount = prorate(soLine.DiscountAmount, soLine.OrderedQty, creditedQty)
						break
					}
				}
			}
			lineTax := prorate(0, 0, creditedQty)
			if len(soLines) > 0 && detail.SalesOrderDetailID != nil {
				for _, soLine := range soLines {
					if soLine.ID == *detail.SalesOrderDetailID {
						lineTax = prorate(soLine.TaxAmount, soLine.OrderedQty, creditedQty)
						break
					}
				}
			}

			baseAmount := creditedQty * unitPrice
			lineTotal := baseAmount - lineDiscount + lineTax
			breakdown, _ := json.Marshal(map[string]any{
				"source":             "rma_credit_memo",
				"return_order_id":    returnOrder.ID,
				"product_id":         detail.ProductID,
				"credited_qty":       creditedQty,
				"unit_price":         unitPrice,
				"base_amount":        baseAmount,
				"discount_amount":    lineDiscount,
				"tax_amount":         lineTax,
			})

			var returnDetailID *uuid.UUID
			returnDetailID = &detail.ID

			lines = append(lines, domain.ARCreditMemoLine{
				ID:                   uuid.New(),
				TenantID:             input.TenantID,
				ARCreditMemoID:      uuid.Nil,
				ReturnOrderDetailID: returnDetailID,
				SalesOrderDetailID:  soDetailID,
				ProductID:           detail.ProductID,
				LineNo:              i + 1,
				CreditedQty:         creditedQty,
				UnitPrice:           unitPrice,
				DiscountAmount:      lineDiscount,
				TaxAmount:           lineTax,
				LineTotal:           lineTotal,
				CalculationBreakdown: breakdown,
			})
			subtotal += baseAmount
			totalDiscount += lineDiscount
			totalTax += lineTax
			total += lineTotal
		}
		if len(lines) == 0 {
			return apperr.ErrBadRequest("no accepted quantities available for credit memo generation")
		}

		creditMemoNo, err := uc.billingRepo.NextDocumentNumber(txCtx, input.TenantID, "AR_CREDIT_MEMO", "ARCR", time.Now().UTC())
		if err != nil {
			return err
		}

		breakdown, _ := json.Marshal(map[string]any{
			"source":          "rma_credit_memo",
			"return_order_id": returnOrder.ID,
			"line_count":      len(lines),
		})

		memo := &domain.ARCreditMemo{
			ID:                uuid.New(),
			TenantID:          input.TenantID,
			CreditMemoNo:     creditMemoNo,
			ReturnOrderID:     returnOrder.ID,
			ReturnNo:         returnOrder.ReturnNo,
			SalesOrderID:     returnOrder.SalesOrderID,
			CustomerID:        returnOrder.CustomerID,
			CreditMemoStatus: domain.CreditMemoStatusGenerated,
			CurrencyCode:     "IDR",
			SubtotalAmount:   subtotal,
			DiscountAmount:   totalDiscount,
			TaxAmount:        totalTax,
			TotalAmount:      total,
			CalculationBreakdown: breakdown,
			IdempotencyKey:   idempotencyKey,
			CreatedBy:        input.CreatedBy,
			Lines:            lines,
		}
		if salesOrder != nil {
			memo.CustomerCode = salesOrder.CustomerCode
		}

		for i := range memo.Lines {
			memo.Lines[i].ARCreditMemoID = memo.ID
		}

		if err := uc.billingRepo.SaveARCreditMemo(txCtx, memo); err != nil {
			return err
		}

		eventPayload, _ := json.Marshal(map[string]any{
			"tenant_id":       input.TenantID,
			"credit_memo_id":  memo.ID,
			"credit_memo_no":  memo.CreditMemoNo,
			"return_order_id": returnOrder.ID,
			"return_no":       returnOrder.ReturnNo,
			"total_amount":    total,
		})
		if err := transaction.GetTx(txCtx, nil).Exec(`
			INSERT INTO integration.integration_outbox
				(id, tenant_id, aggregate_type, aggregate_id, event_type, event_payload, publish_status, retry_count, created_at)
			VALUES (?, ?, ?, ?, ?, ?::jsonb, 0, 0, NOW())`,
			uuid.New(), input.TenantID, "ARCreditMemo", memo.ID, "ARCreditMemoGenerated", string(eventPayload),
		).Error; err != nil {
			uc.log.Error("failed to create credit memo generated outbox event", zap.Error(err))
			return fmt.Errorf("failed to persist credit memo generated outbox event: %w", err)
		}

		output = &GenerateCreditMemoOutput{
			CreditMemoID: memo.ID,
			CreditMemoNo: memo.CreditMemoNo,
			TotalAmount:  memo.TotalAmount,
		}
		return nil
	})
	return output, err
}

type ApproveCreditMemoInput struct {
	TenantID  uuid.UUID
	Ref       string
	ApprovedBy *uuid.UUID
}

type CancelCreditMemoInput struct {
	TenantID    uuid.UUID
	Ref         string
	CancelledBy *uuid.UUID
	Reason      string
}

type CreditMemoStatusUpdateUseCase struct {
	uow         transaction.UnitOfWork
	billingRepo repository.BillingRepository
	log         *zap.Logger
}

func NewCreditMemoStatusUpdateUseCase(
	uow transaction.UnitOfWork,
	billingRepo repository.BillingRepository,
	log *zap.Logger,
) *CreditMemoStatusUpdateUseCase {
	return &CreditMemoStatusUpdateUseCase{uow: uow, billingRepo: billingRepo, log: log}
}

func (uc *CreditMemoStatusUpdateUseCase) Approve(ctx context.Context, input ApproveCreditMemoInput) (*domain.ARCreditMemo, error) {
	var memo *domain.ARCreditMemo
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		m, err := uc.billingRepo.FindARCreditMemoByRef(txCtx, input.TenantID, input.Ref)
		if err != nil {
			return err
		}
		if m.CreditMemoStatus != domain.CreditMemoStatusGenerated && m.CreditMemoStatus != domain.CreditMemoStatusDraft {
			return apperr.ErrBadRequest("only draft/generated credit memos can be approved")
		}
		now := time.Now().UTC()
		m.CreditMemoStatus = domain.CreditMemoStatusApproved
		m.ApprovedAt = &now
		m.ApprovedBy = input.ApprovedBy
		m.UpdatedAt = now
		if err := uc.billingRepo.UpdateARCreditMemo(txCtx, m); err != nil {
			return err
		}
		_ = uc.saveMemoEvent(txCtx, input.TenantID, m.ID, "ARCreditMemoApproved", input.ApprovedBy, m.CreditMemoNo)
		memo = m
		return nil
	})
	return memo, err
}

func (uc *CreditMemoStatusUpdateUseCase) Cancel(ctx context.Context, input CancelCreditMemoInput) (*domain.ARCreditMemo, error) {
	var memo *domain.ARCreditMemo
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		m, err := uc.billingRepo.FindARCreditMemoByRef(txCtx, input.TenantID, input.Ref)
		if err != nil {
			return err
		}
		if m.CreditMemoStatus == domain.CreditMemoStatusApplied || m.CreditMemoStatus == domain.CreditMemoStatusCancelled {
			return apperr.ErrBadRequest("applied or cancelled credit memos cannot be cancelled")
		}
		now := time.Now().UTC()
		m.CreditMemoStatus = domain.CreditMemoStatusCancelled
		m.CancelledAt = &now
		m.CancelReason = input.Reason
		m.UpdatedAt = now
		if err := uc.billingRepo.UpdateARCreditMemo(txCtx, m); err != nil {
			return err
		}
		_ = uc.saveMemoEvent(txCtx, input.TenantID, m.ID, "ARCreditMemoCancelled", input.CancelledBy, m.CreditMemoNo)
		memo = m
		return nil
	})
	return memo, err
}

func (uc *CreditMemoStatusUpdateUseCase) saveMemoEvent(ctx context.Context, tenantID uuid.UUID, memoID uuid.UUID, eventType string, userID *uuid.UUID, memoNo string) error {
	payload, _ := json.Marshal(map[string]any{"credit_memo_no": memoNo})
	if err := uc.billingRepo.SaveInvoiceEvent(ctx, &domain.InvoiceEvent{
		ID: uuid.New(), TenantID: tenantID, InvoiceType: "AR_CREDIT_MEMO", InvoiceID: memoID, EventType: eventType, EventPayload: payload, CreatedBy: userID,
	}); err != nil {
		return err
	}
	tx := transaction.GetTx(ctx, nil)
	if tx == nil {
		return nil
	}
	return tx.Exec(`
		INSERT INTO integration.integration_outbox
			(id, tenant_id, aggregate_type, aggregate_id, event_type, event_payload, publish_status, retry_count, created_at)
		VALUES (?, ?, ?, ?, ?, ?::jsonb, 0, 0, NOW())`,
		uuid.New(), tenantID, "ARCreditMemo", memoID, eventType, string(payload),
	).Error
}

type GetCreditMemoUseCase struct {
	billingRepo repository.BillingRepository
}

func NewGetCreditMemoUseCase(billingRepo repository.BillingRepository) *GetCreditMemoUseCase {
	return &GetCreditMemoUseCase{billingRepo: billingRepo}
}

func (uc *GetCreditMemoUseCase) Execute(ctx context.Context, tenantID uuid.UUID, ref string) (*domain.ARCreditMemo, error) {
	return uc.billingRepo.FindARCreditMemoByRef(ctx, tenantID, ref)
}

type GenerateReplacementSOInput struct {
	TenantID    uuid.UUID
	ReturnID    uuid.UUID
	WarehouseID *uuid.UUID
	CreatedBy   *uuid.UUID
}

type GenerateReplacementSOOutput struct {
	SalesOrderID uuid.UUID
	OrderNo      string
}

type GenerateReplacementSOUseCase struct {
	uow        transaction.UnitOfWork
	orderRepo  repository.OrderRepository
	lookupRepo repository.MasterLookupRepository
	log        *zap.Logger
}

func NewGenerateReplacementSOUseCase(
	uow transaction.UnitOfWork,
	orderRepo repository.OrderRepository,
	lookupRepo repository.MasterLookupRepository,
	log *zap.Logger,
) *GenerateReplacementSOUseCase {
	return &GenerateReplacementSOUseCase{uow: uow, orderRepo: orderRepo, lookupRepo: lookupRepo, log: log}
}

func (uc *GenerateReplacementSOUseCase) Execute(ctx context.Context, input GenerateReplacementSOInput) (*GenerateReplacementSOOutput, error) {
	var output *GenerateReplacementSOOutput
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		returnOrder, err := uc.orderRepo.FindReturnOrderByID(txCtx, input.TenantID, input.ReturnID)
		if err != nil {
			return err
		}

		dispositionsForReplacement := map[domain.DispositionCode]bool{
			domain.DispositionReplacement: true,
			domain.DispositionRestock:     true,
		}

		var eligibleLines []domain.ReturnOrderDetail
		for _, detail := range returnOrder.Details {
			if detail.DispositionCode != nil && dispositionsForReplacement[*detail.DispositionCode] && detail.AcceptedQty > 0 {
				eligibleLines = append(eligibleLines, detail)
			}
		}
		if len(eligibleLines) == 0 {
			return apperr.ErrBadRequest("no eligible lines with REPLACEMENT or RESTOCK disposition for replacement order")
		}

		var originalSO *domain.SalesOrder
		if returnOrder.SalesOrderID != nil {
			originalSO, err = uc.orderRepo.FindByID(txCtx, input.TenantID, *returnOrder.SalesOrderID)
			if err != nil {
				uc.log.Warn("original sales order not found for replacement SO", zap.Error(err))
				originalSO = nil
			}
		}

		var customerID uuid.UUID
		var customerCode string
		var warehouseID *uuid.UUID
		var billToID *uuid.UUID
		var billToCode, soldToCode, shipToCode string
		var soldToID, shipToID *uuid.UUID

		customerID = returnOrder.CustomerID
		if originalSO != nil {
			customerCode = originalSO.CustomerCode
			warehouseID = originalSO.WarehouseID
			billToID = originalSO.BillToID
			billToCode = originalSO.BillToCode
			soldToID = originalSO.SoldToID
			soldToCode = originalSO.SoldToCode
			shipToID = originalSO.ShipToID
			shipToCode = originalSO.ShipToCode
		}
		if input.WarehouseID != nil {
			warehouseID = input.WarehouseID
		}

		orderNo := fmt.Sprintf("RPL-%s-%06d", time.Now().UTC().Format("20060102"), time.Now().UTC().Nanosecond()/1000)
		if originalSO != nil {
			orderNo = "RPL-" + originalSO.OrderNo
		}

		order := &domain.SalesOrder{
			ID:                 uuid.New(),
			TenantID:           input.TenantID,
			WarehouseID:        warehouseID,
			OrderNo:            orderNo,
			CustomerID:         customerID,
			CustomerCode:       customerCode,
			SoldToID:           soldToID,
			SoldToCode:         soldToCode,
			ShipToID:           shipToID,
			ShipToCode:         shipToCode,
			BillToID:           billToID,
			BillToCode:         billToCode,
			OrderStatus:        domain.OrderStatusDraft,
			OrderDate:          time.Now().UTC(),
			PriorityLevel:      domain.PriorityHigh,
			SourceDocumentType: "RETURN_ORDER",
			SourceDocumentID:   &returnOrder.ID,
			SourceDocumentNo:   returnOrder.ReturnNo,
			CreatedBy:          input.CreatedBy,
		}

		for i, detail := range eligibleLines {
			var unitPrice float64
			var soDetailID *uuid.UUID
			if originalSO != nil && detail.SalesOrderDetailID != nil {
				for _, soLine := range originalSO.Details {
					if soLine.ID == *detail.SalesOrderDetailID {
						unitPrice = soLine.UnitPrice
						soDetailID = &soLine.ID
						break
					}
				}
			}
			_ = soDetailID

			var productSnapshot []byte
			if originalSO != nil {
				for _, soLine := range originalSO.Details {
					if detail.SalesOrderDetailID != nil && soLine.ID == *detail.SalesOrderDetailID {
						productSnapshot = soLine.ProductSnapshot
						break
					}
				}
			}

			order.Details = append(order.Details, domain.SalesOrderDetail{
				ID:              uuid.New(),
				SalesOrderID:    order.ID,
				TenantID:        input.TenantID,
				LineNo:          i + 1,
				ProductID:       detail.ProductID,
				OrderedQty:      detail.AcceptedQty,
				LineStatus:      domain.LineStatusOpen,
				ProductSnapshot: productSnapshot,
				UnitPrice:       unitPrice,
			})
		}

		if err := uc.orderRepo.Save(txCtx, order); err != nil {
			return err
		}

		eventPayload, _ := json.Marshal(map[string]any{
			"tenant_id":               input.TenantID,
			"replacement_order_id":    order.ID,
			"replacement_order_no":    order.OrderNo,
			"return_order_id":         returnOrder.ID,
			"return_no":               returnOrder.ReturnNo,
		})
		if err := transaction.GetTx(txCtx, nil).Exec(`
			INSERT INTO integration.integration_outbox
				(id, tenant_id, aggregate_type, aggregate_id, event_type, event_payload, publish_status, retry_count, created_at)
			VALUES (?, ?, ?, ?, ?, ?::jsonb, 0, 0, NOW())`,
			uuid.New(), input.TenantID, "SalesOrder", order.ID, "ReplacementOrderCreated", string(eventPayload),
		).Error; err != nil {
			uc.log.Error("failed to create replacement SO outbox event", zap.Error(err))
			return fmt.Errorf("failed to persist replacement SO outbox event: %w", err)
		}

		output = &GenerateReplacementSOOutput{
			SalesOrderID: order.ID,
			OrderNo:      order.OrderNo,
		}
		return nil
	})
	return output, err
}