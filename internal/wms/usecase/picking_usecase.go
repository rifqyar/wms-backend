package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	inv_repo "github.com/rifqyar/wms-backend/internal/inventory/repository"
	task_domain "github.com/rifqyar/wms-backend/internal/task/domain"
	task_repo "github.com/rifqyar/wms-backend/internal/task/repository"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type BasePickingUseCase struct {
	OutboundRepo    repository.OutboundRepository
	PickingRepo     repository.PickingRepository
	WaveRepo        repository.WaveRepository
	TaskRepo        task_repo.TaskRepository
	StockRepo       inv_repo.StockRepository
	ReservationRepo inv_repo.ReservationRepository
	MovementRepo    inv_repo.MovementRepository
	OutboxRepo      OutboxSaver
	Uow             transaction.UnitOfWork
	Log             *zap.Logger
}

func (uc *BasePickingUseCase) emitOutboxEvent(ctx context.Context, tenantID, aggregateID uuid.UUID, aggregateType, eventType string, payloadData map[string]any) error {
	payload, _ := json.Marshal(payloadData)
	outbox := &int_domain.IntegrationOutbox{
		ID:            uuid.New(),
		TenantID:      tenantID,
		AggregateType: aggregateType,
		AggregateID:   aggregateID,
		EventType:     eventType,
		EventPayload:  payload,
		PublishStatus: int_domain.PublishStatusPending,
	}
	return uc.OutboxRepo.Save(ctx, outbox)
}

// ---- Generate Picking ----------------------------------------------------

type GeneratePickingInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	WaveID      uuid.UUID
	UserID      uuid.UUID
}

type GeneratePickingOutput struct {
	PickingTasks []PickingTaskSummary `json:"picking_tasks"`
}

type PickingTaskSummary struct {
	PickingID        uuid.UUID `json:"picking_id"`
	PickingNo        string    `json:"picking_no"`
	OutboundHeaderID uuid.UUID `json:"outbound_header_id"`
	TotalLines       int       `json:"total_lines"`
	TotalQty         float64   `json:"total_qty"`
}

type GeneratePickingUseCase struct {
	BasePickingUseCase
}

func NewGeneratePickingUseCase(base BasePickingUseCase) *GeneratePickingUseCase {
	return &GeneratePickingUseCase{BasePickingUseCase: base}
}

func (uc *GeneratePickingUseCase) Execute(ctx context.Context, input GeneratePickingInput) (*GeneratePickingOutput, error) {
	output := &GeneratePickingOutput{}

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		wave, err := uc.WaveRepo.FindByID(txCtx, input.WaveID)
		if err != nil {
			return apperr.ErrNotFound("wave not found")
		}
		if wave.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if wave.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("warehouse mismatch")
		}
		if wave.WaveStatus != domain.WaveStatusReleased {
			return apperr.ErrConflict("wave must be in RELEASED status to generate picking tasks")
		}

		now := time.Now().UTC()
		docType := int16(9) // SourceDocOutbound

		for _, wo := range wave.Orders {
			header, err := uc.OutboundRepo.FindHeaderByID(txCtx, wo.OutboundHeaderID)
			if err != nil {
				uc.Log.Warn("outbound header not found for wave order", zap.Error(err))
				continue
			}
			if header.TenantID != input.TenantID || header.WarehouseID != input.WarehouseID {
				return apperr.ErrForbidden("outbound is outside current warehouse scope")
			}

			existingPickings, _ := uc.PickingRepo.FindByOutboundHeaderID(txCtx, input.TenantID, header.ID)
			if len(existingPickings) > 0 {
				uc.Log.Info("picking already exists for outbound", zap.String("outbound_id", header.ID.String()))
				continue
			}

			pickingNo := fmt.Sprintf("PK-%s-%d", now.Format("20060102"), now.UnixNano()%100000)
			var totalLines int
			var totalQty float64

			picking := &domain.Picking{
				ID:               uuid.New(),
				TenantID:         input.TenantID,
				WarehouseID:      input.WarehouseID,
				PickingNo:        pickingNo,
				OutboundHeaderID: header.ID,
				WaveID:           &input.WaveID,
				PickingStatus:    domain.PickingStatusPending,
				CreatedAt:        now,
			}

			details := make([]domain.PickingDetail, 0, len(header.Details))
			for _, d := range header.Details {
				if d.LineStatus == domain.OutboundLineCancelled {
					continue
				}

				var sourceBinID uuid.UUID
				if d.SourceBinID != nil {
					sourceBinID = *d.SourceBinID
				} else {
					balances, err := uc.StockRepo.FindAvailableByProductAndWarehouse(txCtx, input.TenantID, input.WarehouseID, d.ProductID)
					if err != nil || len(balances) == 0 {
						uc.Log.Warn("no available stock for picking", zap.String("product_id", d.ProductID.String()))
						continue
					}
					sourceBinID = balances[0].BinLocationID
				}

				pd := domain.PickingDetail{
					ID:               uuid.New(),
					TenantID:         input.TenantID,
					PickingID:        picking.ID,
					OutboundDetailID: d.ID,
					ProductID:        d.ProductID,
					SourceBinID:      sourceBinID,
					PickedQty:        d.OrderedQty,
					ConfirmedQty:     0,
					ShortQty:         0,
					BatchNo:          d.BatchNo,
					SerialNo:         d.SerialNo,
					LineStatus:       domain.PickingLinePending,
				}
				details = append(details, pd)
				totalLines++
				totalQty += d.OrderedQty

				task := &task_domain.Task{
					ID:                 uuid.New(),
					TenantID:           input.TenantID,
					WarehouseID:        input.WarehouseID,
					TaskType:           task_domain.TaskTypePicking,
					TaskStatus:         task_domain.TaskStatusPending,
					PriorityLevel:      header.Priority,
					SourceDocumentType: &docType,
					SourceDocumentID:   &header.ID,
					SourceBinID:        &sourceBinID,
					ExtensionData:      []byte(fmt.Sprintf(`{"picking_id":"%s","picking_detail_id":"%s","product_id":"%s","ordered_qty":%f}`, picking.ID, pd.ID, d.ProductID, d.OrderedQty)),
				}
				if err := uc.TaskRepo.Save(txCtx, task); err != nil {
					return fmt.Errorf("save picking task: %w", err)
				}
			}

			if len(details) == 0 {
				continue
			}

			picking.Details = details
			picking.TotalLines = totalLines
			picking.TotalQty = totalQty

			if err := uc.PickingRepo.Save(txCtx, picking); err != nil {
				return fmt.Errorf("save picking: %w", err)
			}

			header.OutboundStatus = domain.OutboundStatusPicking
			if err := uc.OutboundRepo.UpdateHeader(txCtx, header); err != nil {
				return fmt.Errorf("update outbound status to picking: %w", err)
			}

			output.PickingTasks = append(output.PickingTasks, PickingTaskSummary{
				PickingID:        picking.ID,
				PickingNo:        pickingNo,
				OutboundHeaderID: header.ID,
				TotalLines:       totalLines,
				TotalQty:         totalQty,
			})

			_ = uc.emitOutboxEvent(txCtx, input.TenantID, picking.ID, "Picking", "PickingTaskCreated", map[string]any{
				"picking_id":         picking.ID.String(),
				"picking_no":         pickingNo,
				"outbound_header_id": header.ID.String(),
				"wave_id":            input.WaveID.String(),
			})
		}

		return nil
	})

	return output, err
}

// ---- Start Picking ------------------------------------------------------

type StartPickingInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	PickingID   uuid.UUID
	UserID      uuid.UUID
}

type StartPickingOutput struct {
	PickingID  uuid.UUID `json:"picking_id"`
	PickingNo  string    `json:"picking_no"`
	Status     string    `json:"status"`
	AssignedTo uuid.UUID `json:"assigned_to"`
}

type StartPickingUseCase struct {
	BasePickingUseCase
}

func NewStartPickingUseCase(base BasePickingUseCase) *StartPickingUseCase {
	return &StartPickingUseCase{BasePickingUseCase: base}
}

func (uc *StartPickingUseCase) Execute(ctx context.Context, input StartPickingInput) (*StartPickingOutput, error) {
	var output StartPickingOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		picking, err := uc.PickingRepo.FindByID(txCtx, input.PickingID)
		if err != nil {
			return apperr.ErrNotFound("picking not found")
		}
		if picking.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if picking.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("warehouse mismatch")
		}
		if picking.PickingStatus != domain.PickingStatusPending {
			return apperr.ErrConflict("picking must be in PENDING status to start")
		}

		now := time.Now().UTC()
		picking.PickingStatus = domain.PickingStatusInProgress
		picking.AssignedTo = &input.UserID
		picking.StartedAt = &now

		if err := uc.PickingRepo.Update(txCtx, picking); err != nil {
			return fmt.Errorf("update picking: %w", err)
		}

		output = StartPickingOutput{
			PickingID:  picking.ID,
			PickingNo:  picking.PickingNo,
			Status:     domain.PickingStatusInProgress.String(),
			AssignedTo: input.UserID,
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, picking.ID, "Picking", "PickingStarted", map[string]any{
			"picking_id":  picking.ID.String(),
			"picking_no":  picking.PickingNo,
			"assigned_to": input.UserID.String(),
		})

		return nil
	})

	return &output, err
}

// ---- Confirm Pick Line ---------------------------------------------------

type ConfirmPickLineInput struct {
	TenantID     uuid.UUID
	WarehouseID  uuid.UUID
	PickingID    uuid.UUID
	DetailID     uuid.UUID
	ConfirmedQty float64
	BatchNo      string
	SerialNo     string
	UserID       uuid.UUID
}

type ConfirmPickLineOutput struct {
	PickingID    uuid.UUID `json:"picking_id"`
	DetailID     uuid.UUID `json:"detail_id"`
	ConfirmedQty float64   `json:"confirmed_qty"`
	LineStatus   string    `json:"line_status"`
}

type ConfirmPickLineUseCase struct {
	BasePickingUseCase
}

func NewConfirmPickLineUseCase(base BasePickingUseCase) *ConfirmPickLineUseCase {
	return &ConfirmPickLineUseCase{BasePickingUseCase: base}
}

func (uc *ConfirmPickLineUseCase) Execute(ctx context.Context, input ConfirmPickLineInput) (*ConfirmPickLineOutput, error) {
	var output ConfirmPickLineOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		picking, err := uc.PickingRepo.FindByID(txCtx, input.PickingID)
		if err != nil {
			return apperr.ErrNotFound("picking not found")
		}
		if picking.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if picking.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("warehouse mismatch")
		}
		if picking.PickingStatus != domain.PickingStatusInProgress {
			return apperr.ErrConflict("picking must be IN_PROGRESS before line confirmation")
		}

		var detail *domain.PickingDetail
		for i := range picking.Details {
			if picking.Details[i].ID == input.DetailID {
				detail = &picking.Details[i]
				break
			}
		}
		if detail == nil {
			return apperr.ErrNotFound("picking detail not found")
		}

		if detail.LineStatus == domain.PickingLinePicked {
			return apperr.ErrConflict("pick line already confirmed")
		}
		if input.ConfirmedQty < 0 {
			return apperr.ErrBadRequest("confirmed quantity cannot be negative")
		}
		if input.ConfirmedQty > detail.PickedQty {
			return apperr.ErrConflict("confirmed quantity cannot exceed planned pick quantity")
		}

		now := time.Now().UTC()
		detail.ConfirmedQty = input.ConfirmedQty
		detail.PickedBy = &input.UserID
		detail.PickedAt = &now
		detail.ConfirmedAt = &now

		shortQty := detail.PickedQty - input.ConfirmedQty
		if shortQty < 0 {
			shortQty = 0
		}
		detail.ShortQty = shortQty

		if shortQty > 0 {
			detail.LineStatus = domain.PickingLineShortPick
		} else {
			detail.LineStatus = domain.PickingLinePicked
		}

		if input.BatchNo != "" {
			detail.BatchNo = input.BatchNo
		}
		if input.SerialNo != "" {
			detail.SerialNo = input.SerialNo
		}

		if err := uc.PickingRepo.Update(txCtx, picking); err != nil {
			return fmt.Errorf("update picking detail: %w", err)
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, detail.ID, "PickingDetail", "PickLineConfirmed", map[string]any{
			"picking_id":    picking.ID.String(),
			"detail_id":     detail.ID.String(),
			"confirmed_qty": input.ConfirmedQty,
			"short_qty":     shortQty,
		})

		output = ConfirmPickLineOutput{
			PickingID:    picking.ID,
			DetailID:     detail.ID,
			ConfirmedQty: input.ConfirmedQty,
			LineStatus:   detail.LineStatus.String(),
		}

		return nil
	})

	return &output, err
}

// ---- Short Pick (record shortage on a line) -------------------------------

type ShortPickInput struct {
	TenantID     uuid.UUID
	WarehouseID  uuid.UUID
	PickingID    uuid.UUID
	DetailID     uuid.UUID
	ShortQty     float64
	DenialReason string
	UserID       uuid.UUID
}

type ShortPickOutput struct {
	PickingID uuid.UUID `json:"picking_id"`
	DetailID  uuid.UUID `json:"detail_id"`
	ShortQty  float64   `json:"short_qty"`
	Status    string    `json:"status"`
}

type ShortPickUseCase struct {
	BasePickingUseCase
}

func NewShortPickUseCase(base BasePickingUseCase) *ShortPickUseCase {
	return &ShortPickUseCase{BasePickingUseCase: base}
}

func (uc *ShortPickUseCase) Execute(ctx context.Context, input ShortPickInput) (*ShortPickOutput, error) {
	var output ShortPickOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		picking, err := uc.PickingRepo.FindByID(txCtx, input.PickingID)
		if err != nil {
			return apperr.ErrNotFound("picking not found")
		}
		if picking.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if picking.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("warehouse mismatch")
		}
		if picking.PickingStatus != domain.PickingStatusInProgress {
			return apperr.ErrConflict("picking must be IN_PROGRESS before denial")
		}

		var detail *domain.PickingDetail
		for i := range picking.Details {
			if picking.Details[i].ID == input.DetailID {
				detail = &picking.Details[i]
				break
			}
		}
		if detail == nil {
			return apperr.ErrNotFound("picking detail not found")
		}
		if input.ShortQty <= 0 {
			return apperr.ErrBadRequest("short quantity must be greater than zero")
		}
		if input.ShortQty > detail.PickedQty {
			return apperr.ErrConflict("short quantity cannot exceed planned pick quantity")
		}

		detail.ShortQty = input.ShortQty
		detail.ConfirmedQty = detail.PickedQty - input.ShortQty
		detail.LineStatus = domain.PickingLineShortPick
		detail.DenialReason = &input.DenialReason

		picking.ShortQty += input.ShortQty
		if err := uc.PickingRepo.Update(txCtx, picking); err != nil {
			return fmt.Errorf("update picking: %w", err)
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, detail.ID, "PickingDetail", "PickDenied", map[string]any{
			"picking_id":    picking.ID.String(),
			"detail_id":     detail.ID.String(),
			"product_id":    detail.ProductID.String(),
			"short_qty":     input.ShortQty,
			"denial_reason": input.DenialReason,
		})

		output = ShortPickOutput{
			PickingID: picking.ID,
			DetailID:  detail.ID,
			ShortQty:  input.ShortQty,
			Status:    "short_pick",
		}

		return nil
	})

	return &output, err
}

// ---- Complete Picking ----------------------------------------------------

type CompletePickingInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	PickingID   uuid.UUID
	UserID      uuid.UUID
}

type CompletePickingOutput struct {
	PickingID   uuid.UUID `json:"picking_id"`
	PickingNo   string    `json:"picking_no"`
	Status      string    `json:"status"`
	TotalPicked float64   `json:"total_picked"`
	TotalShort  float64   `json:"total_short"`
}

type CompletePickingUseCase struct {
	BasePickingUseCase
}

func NewCompletePickingUseCase(base BasePickingUseCase) *CompletePickingUseCase {
	return &CompletePickingUseCase{BasePickingUseCase: base}
}

func (uc *CompletePickingUseCase) Execute(ctx context.Context, input CompletePickingInput) (*CompletePickingOutput, error) {
	var output CompletePickingOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		picking, err := uc.PickingRepo.FindByID(txCtx, input.PickingID)
		if err != nil {
			return apperr.ErrNotFound("picking not found")
		}
		if picking.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if picking.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("warehouse mismatch")
		}
		if picking.PickingStatus != domain.PickingStatusInProgress {
			return apperr.ErrConflict("picking must be in IN_PROGRESS status to complete")
		}

		now := time.Now().UTC()
		var totalPicked float64
		var totalShort float64
		allDone := true

		for i := range picking.Details {
			d := &picking.Details[i]
			if d.LineStatus == domain.PickingLinePending {
				allDone = false
				continue
			}
			totalPicked += d.ConfirmedQty
			totalShort += d.ShortQty
		}

		if !allDone {
			return apperr.ErrConflict("not all pick lines have been confirmed or short-picked")
		}

		picking.PickingStatus = domain.PickingStatusCompleted
		picking.PickedBy = &input.UserID
		picking.PickedAt = &now
		picking.CompletedAt = &now
		picking.PickedQty = totalPicked
		picking.ShortQty = totalShort

		if err := uc.PickingRepo.Update(txCtx, picking); err != nil {
			return fmt.Errorf("update picking: %w", err)
		}

		header, err := uc.OutboundRepo.FindHeaderByID(txCtx, picking.OutboundHeaderID)
		if err != nil {
			uc.Log.Warn("outbound header not found on picking completion", zap.Error(err))
		} else {
			if header.TenantID != input.TenantID || header.WarehouseID != input.WarehouseID {
				return apperr.ErrForbidden("outbound is outside current warehouse scope")
			}
			confirmedByOutboundDetail := make(map[uuid.UUID]float64, len(picking.Details))
			shortByOutboundDetail := make(map[uuid.UUID]float64, len(picking.Details))
			for _, d := range picking.Details {
				confirmedByOutboundDetail[d.OutboundDetailID] = d.ConfirmedQty
				shortByOutboundDetail[d.OutboundDetailID] = d.ShortQty
			}
			for _, d := range header.Details {
				confirmedQty, ok := confirmedByOutboundDetail[d.ID]
				if !ok {
					continue
				}
				shortQty := shortByOutboundDetail[d.ID]
				d.PickedQty = confirmedQty
				if shortQty > 0 {
					d.LineStatus = domain.OutboundLinePartial
				} else {
					d.LineStatus = domain.OutboundLinePicked
				}
				if err := uc.OutboundRepo.UpdateDetail(txCtx, &d); err != nil {
					return fmt.Errorf("update outbound detail picked qty: %w", err)
				}
			}
			header.OutboundStatus = domain.OutboundStatusPicking
			if err := uc.OutboundRepo.UpdateHeader(txCtx, header); err != nil {
				uc.Log.Warn("failed to update outbound header on picking complete", zap.Error(err))
			}
		}

		output = CompletePickingOutput{
			PickingID:   picking.ID,
			PickingNo:   picking.PickingNo,
			Status:      "completed",
			TotalPicked: totalPicked,
			TotalShort:  totalShort,
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, picking.ID, "Picking", "PickingCompleted", map[string]any{
			"picking_id":   picking.ID.String(),
			"picking_no":   picking.PickingNo,
			"total_picked": totalPicked,
			"total_short":  totalShort,
			"completed_by": input.UserID.String(),
		})

		return nil
	})

	return &output, err
}

// ---- List Pickings -------------------------------------------------------

type ListPickingsInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	Limit       int
	Offset      int
	Status      *domain.PickingStatus
}

type ListPickingsOutput struct {
	Pickings []*domain.Picking `json:"pickings"`
	Total    int64             `json:"total"`
}

type ListPickingsUseCase struct {
	BasePickingUseCase
}

func NewListPickingsUseCase(base BasePickingUseCase) *ListPickingsUseCase {
	return &ListPickingsUseCase{BasePickingUseCase: base}
}

func (uc *ListPickingsUseCase) Execute(ctx context.Context, input ListPickingsInput) (*ListPickingsOutput, error) {
	rows, total, err := uc.PickingRepo.List(ctx, input.TenantID, input.WarehouseID, input.Limit, input.Offset, input.Status)
	if err != nil {
		return nil, err
	}
	return &ListPickingsOutput{Pickings: rows, Total: total}, nil
}

// ---- Get Picking By ID ---------------------------------------------------

type GetPickingByIDInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	ID          uuid.UUID
}

type GetPickingByIDOutput struct {
	Picking *domain.Picking `json:"picking"`
}

type GetPickingByIDUseCase struct {
	BasePickingUseCase
}

func NewGetPickingByIDUseCase(base BasePickingUseCase) *GetPickingByIDUseCase {
	return &GetPickingByIDUseCase{BasePickingUseCase: base}
}

func (uc *GetPickingByIDUseCase) Execute(ctx context.Context, input GetPickingByIDInput) (*GetPickingByIDOutput, error) {
	picking, err := uc.PickingRepo.FindByID(ctx, input.ID)
	if err != nil {
		return nil, apperr.ErrNotFound("picking not found")
	}
	if picking.TenantID != input.TenantID {
		return nil, apperr.ErrForbidden("tenant mismatch")
	}
	if picking.WarehouseID != input.WarehouseID {
		return nil, apperr.ErrForbidden("warehouse mismatch")
	}
	return &GetPickingByIDOutput{Picking: picking}, nil
}
