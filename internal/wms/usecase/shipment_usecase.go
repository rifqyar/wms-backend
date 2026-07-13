package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	inv_domain "github.com/rifqyar/wms-backend/internal/inventory/domain"
	inv_repo "github.com/rifqyar/wms-backend/internal/inventory/repository"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type BaseShipmentUseCase struct {
	ShipmentRepo    repository.ShipmentRepository
	OutboundRepo    repository.OutboundRepository
	LoadPlanRepo    repository.LoadPlanRepository
	VASRepo         repository.VASRepository
	StockRepo       inv_repo.StockRepository
	MovementRepo    inv_repo.MovementRepository
	ReservationRepo inv_repo.ReservationRepository
	OutboxRepo      OutboxSaver
	Uow             transaction.UnitOfWork
	DB              *gorm.DB
	Log             *zap.Logger
}

const stagingAreaBinType int16 = 3

func (uc *BaseShipmentUseCase) postGoodsIssue(ctx context.Context, shipment *domain.WmsShipment, header *domain.OutboundHeader, userID uuid.UUID) error {
	if uc.StockRepo == nil || uc.MovementRepo == nil {
		return nil
	}
	existing, err := uc.MovementRepo.FindByReference(ctx, shipment.TenantID, shipment.WarehouseID, inv_domain.ReferenceTypeOutbound, shipment.ID)
	if err != nil {
		return err
	}
	for _, movement := range existing {
		if movement.MovementType == inv_domain.MovementTypeGoodsIssue || movement.MovementType == inv_domain.MovementTypeOutbound {
			return nil
		}
	}

	detailsByID := make(map[uuid.UUID]domain.OutboundDetail, len(header.Details))
	for _, detail := range header.Details {
		detailsByID[detail.ID] = detail
	}

	now := time.Now().UTC()
	movements := make([]*inv_domain.InventoryMovement, 0, len(shipment.Details))
	shipQtyByProduct := make(map[uuid.UUID]float64, len(shipment.Details))
	for _, shipmentDetail := range shipment.Details {
		outboundDetail, ok := detailsByID[shipmentDetail.OutboundDetailID]
		if !ok {
			return apperr.ErrConflict("shipment line does not match outbound detail")
		}
		shipQtyByProduct[outboundDetail.ProductID] += shipmentDetail.ShippedQty
	}

	if uc.ReservationRepo != nil {
		reservations, err := uc.ReservationRepo.FindBySourceDocument(ctx, shipment.TenantID, shipment.WarehouseID, header.ID)
		if err != nil {
			return fmt.Errorf("load outbound reservations for goods issue: %w", err)
		}
		for _, reservation := range reservations {
			remainingQty := shipQtyByProduct[reservation.ProductID]
			if remainingQty <= 0 {
				continue
			}
			if reservation.SourceBinID == nil {
				return apperr.ErrConflict("cannot post goods issue: reservation is missing source bin")
			}
			consumeQty := reservation.QtyReserved
			if consumeQty > remainingQty {
				consumeQty = remainingQty
			}
			if consumeQty <= 0 {
				continue
			}
			balance, err := uc.StockRepo.FindForUpdate(ctx, reservation.TenantID, reservation.WarehouseID, reservation.ProductID, *reservation.SourceBinID, inv_domain.InventoryStatusAvailable, reservation.BatchNo, reservation.SerialNo)
			if err != nil {
				return fmt.Errorf("load reserved inventory for goods issue: product=%s bin=%s batch=%q serial=%q: %w",
					reservation.ProductID.String(), reservation.SourceBinID.String(), reservation.BatchNo, reservation.SerialNo, err)
			}
			if err := balance.Consume(consumeQty); err != nil {
				return fmt.Errorf("consume reserved inventory: %w", err)
			}
			if err := uc.StockRepo.UpdateBalance(ctx, balance); err != nil {
				return fmt.Errorf("update inventory balance after goods issue: %w", err)
			}
			movements = append(movements, inv_domain.NewInventoryMovement(
				shipment.TenantID,
				shipment.WarehouseID,
				reservation.ProductID,
				shipment.ID,
				fmt.Sprintf("GI-%s-%03d", now.Format("20060102150405"), len(movements)+1),
				inv_domain.MovementTypeGoodsIssue,
				inv_domain.ReferenceTypeOutbound,
				reservation.SourceBinID,
				*reservation.SourceBinID,
				inv_domain.InventoryStatusAvailable,
				reservation.BatchNo,
				reservation.SerialNo,
				consumeQty,
				"EA",
				now,
				&userID,
			))
			shipQtyByProduct[reservation.ProductID] = remainingQty - consumeQty
		}
		allCovered := true
		for _, remainingQty := range shipQtyByProduct {
			if remainingQty > 0 {
				allCovered = false
				break
			}
		}
		if allCovered {
			if err := uc.MovementRepo.AppendBatch(ctx, movements); err != nil {
				return fmt.Errorf("append goods issue movements: %w", err)
			}
			_ = uc.ReservationRepo.ReleaseBySourceDocument(ctx, shipment.TenantID, shipment.WarehouseID, header.ID)
			_ = uc.emitOutboxEvent(ctx, shipment.TenantID, shipment.ID, "Shipment", "InventoryIssued", map[string]any{
				"shipment_id":   shipment.ID.String(),
				"shipment_no":   shipment.ShipmentNo,
				"movement_type": inv_domain.MovementTypeGoodsIssue.String(),
			})
			return nil
		}
		movements = movements[:0]
	}

	for i, shipmentDetail := range shipment.Details {
		outboundDetail, ok := detailsByID[shipmentDetail.OutboundDetailID]
		if !ok {
			return apperr.ErrConflict("shipment line does not match outbound detail")
		}
		if outboundDetail.SourceBinID == nil {
			return apperr.ErrConflict("cannot post goods issue: outbound line is missing source bin")
		}
		if shipmentDetail.ShippedQty <= 0 {
			continue
		}
		balance, err := uc.StockRepo.FindForUpdate(ctx, shipment.TenantID, shipment.WarehouseID, outboundDetail.ProductID, *outboundDetail.SourceBinID, inv_domain.InventoryStatusAvailable, outboundDetail.BatchNo, outboundDetail.SerialNo)
		if err != nil {
			return fmt.Errorf("load allocated inventory for goods issue: %w", err)
		}
		if err := balance.Consume(shipmentDetail.ShippedQty); err != nil {
			return fmt.Errorf("consume allocated inventory: %w", err)
		}
		if err := uc.StockRepo.UpdateBalance(ctx, balance); err != nil {
			return fmt.Errorf("update inventory balance after goods issue: %w", err)
		}
		movements = append(movements, inv_domain.NewInventoryMovement(
			shipment.TenantID,
			shipment.WarehouseID,
			outboundDetail.ProductID,
			shipment.ID,
			fmt.Sprintf("GI-%s-%03d", now.Format("20060102150405"), i+1),
			inv_domain.MovementTypeGoodsIssue,
			inv_domain.ReferenceTypeOutbound,
			outboundDetail.SourceBinID,
			*outboundDetail.SourceBinID,
			inv_domain.InventoryStatusAvailable,
			outboundDetail.BatchNo,
			outboundDetail.SerialNo,
			shipmentDetail.ShippedQty,
			"EA",
			now,
			&userID,
		))
	}
	if err := uc.MovementRepo.AppendBatch(ctx, movements); err != nil {
		return fmt.Errorf("append goods issue movements: %w", err)
	}
	if uc.ReservationRepo != nil {
		_ = uc.ReservationRepo.ReleaseBySourceDocument(ctx, shipment.TenantID, shipment.WarehouseID, header.ID)
	}
	_ = uc.emitOutboxEvent(ctx, shipment.TenantID, shipment.ID, "Shipment", "InventoryIssued", map[string]any{
		"shipment_id":   shipment.ID.String(),
		"shipment_no":   shipment.ShipmentNo,
		"movement_type": inv_domain.MovementTypeGoodsIssue.String(),
	})
	return nil
}

func (uc *BaseShipmentUseCase) emitOutboxEvent(ctx context.Context, tenantID, aggregateID uuid.UUID, aggregateType, eventType string, payloadData map[string]any) error {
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

func (uc *BaseShipmentUseCase) validateOutboundVASReady(ctx context.Context, header *domain.OutboundHeader) error {
	vasStatus, err := evaluateVASReadiness(ctx, uc.VASRepo, header)
	if err != nil {
		return err
	}
	if vasStatus.Ready {
		return nil
	}
	_ = uc.emitOutboxEvent(ctx, header.TenantID, header.ID, "OutboundHeader", "VASShipmentBlocked", map[string]any{
		"outbound_header_id": header.ID.String(),
		"blocking_tasks":     vasStatus.BlockingTasks,
		"message":            vasStatus.Message,
	})
	return apperr.ErrConflict(vasStatus.Message)
}

func (uc *BaseShipmentUseCase) validateStagingArea(ctx context.Context, tenantID, warehouseID uuid.UUID, stagingArea *string) (*string, error) {
	if stagingArea == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*stagingArea)
	if trimmed == "" {
		return nil, nil
	}
	if uc.DB == nil {
		return &trimmed, nil
	}
	var count int64
	if err := transaction.GetTx(ctx, uc.DB).WithContext(ctx).
		Table("shared.shared_bin_locations").
		Where("tenant_id = ? AND warehouse_id = ? AND bin_code = ? AND bin_type = ? AND is_active = TRUE", tenantID, warehouseID, trimmed, stagingAreaBinType).
		Count(&count).Error; err != nil {
		return nil, fmt.Errorf("validate staging area: %w", err)
	}
	if count == 0 {
		return nil, apperr.ErrBadRequest("staging area must be an active staging bin in the selected warehouse")
	}
	return &trimmed, nil
}

// ---- Create Shipment -----------------------------------------------------

type CreateShipmentInput struct {
	TenantID         uuid.UUID
	WarehouseID      uuid.UUID
	OutboundHeaderID uuid.UUID
	LoadPlanID       *uuid.UUID `json:"load_plan_id,omitempty"`
	CarrierID        *uuid.UUID `json:"carrier_id,omitempty"`
	VehicleNo        *string    `json:"vehicle_no,omitempty"`
	DriverName       *string    `json:"driver_name,omitempty"`
	DockDoorID       *uuid.UUID `json:"dock_door_id,omitempty"`
	StagingArea      *string    `json:"staging_area,omitempty"`
	UserID           uuid.UUID
}

type CreateShipmentOutput struct {
	ShipmentID uuid.UUID `json:"shipment_id"`
	ShipmentNo string    `json:"shipment_no"`
}

type CreateShipmentUseCase struct {
	BaseShipmentUseCase
}

func NewCreateShipmentUseCase(base BaseShipmentUseCase) *CreateShipmentUseCase {
	return &CreateShipmentUseCase{BaseShipmentUseCase: base}
}

func (uc *CreateShipmentUseCase) Execute(ctx context.Context, input CreateShipmentInput) (*CreateShipmentOutput, error) {
	var output CreateShipmentOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		header, err := uc.OutboundRepo.FindHeaderByID(txCtx, input.OutboundHeaderID)
		if err != nil {
			return apperr.ErrNotFound("outbound header not found")
		}
		if header.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if header.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("warehouse mismatch")
		}
		if header.OutboundStatus != domain.OutboundStatusPacked {
			return apperr.ErrConflict("outbound must be in PACKED status to create shipment")
		}
		stagingArea, err := uc.validateStagingArea(txCtx, input.TenantID, input.WarehouseID, input.StagingArea)
		if err != nil {
			return err
		}
		if err := uc.validateOutboundVASReady(txCtx, header); err != nil {
			return err
		}
		existingShipments, err := uc.ShipmentRepo.FindByOutboundHeaderID(txCtx, input.TenantID, header.ID)
		if err != nil {
			return fmt.Errorf("find existing shipments: %w", err)
		}
		for _, existing := range existingShipments {
			if existing.ShipmentStatus != domain.WmsShipmentStatusCancelled {
				return apperr.ErrConflict("shipment already exists for this outbound")
			}
		}
		if input.LoadPlanID != nil {
			loadPlan, err := uc.LoadPlanRepo.FindByID(txCtx, *input.LoadPlanID)
			if err != nil {
				return apperr.ErrNotFound("load plan not found")
			}
			if loadPlan.TenantID != input.TenantID {
				return apperr.ErrForbidden("load plan tenant mismatch")
			}
			if loadPlan.WarehouseID != input.WarehouseID {
				return apperr.ErrForbidden("load plan warehouse mismatch")
			}
			found := false
			for _, d := range loadPlan.Details {
				if d.OutboundHeaderID == header.ID {
					found = true
					break
				}
			}
			if !found {
				return apperr.ErrConflict("outbound is not assigned to the load plan")
			}
		}

		now := time.Now().UTC()
		shipmentNo := fmt.Sprintf("SHP-%s-%d", now.Format("20060102"), now.UnixNano()%100000)

		shipment := &domain.WmsShipment{
			ID:               uuid.New(),
			TenantID:         input.TenantID,
			WarehouseID:      input.WarehouseID,
			ShipmentNo:       shipmentNo,
			OutboundHeaderID: header.ID,
			ShipmentStatus:   domain.WmsShipmentStatusPlanned,
			LoadPlanID:       input.LoadPlanID,
			CarrierID:        input.CarrierID,
			DockDoorID:       input.DockDoorID,
			StagingArea:      stagingArea,
			CreatedAt:        now,
		}
		if input.VehicleNo != nil {
			shipment.VehicleNo = *input.VehicleNo
		}
		if input.DriverName != nil {
			shipment.DriverName = *input.DriverName
		}

		details := make([]domain.WmsShipmentDetail, 0, len(header.Details))
		for _, d := range header.Details {
			if d.LineStatus == domain.OutboundLineCancelled {
				continue
			}
			if d.LineStatus != domain.OutboundLinePacked {
				return apperr.ErrConflict("all outbound lines must be packed before shipment creation")
			}
			plannedShipQty := d.PickedQty
			if plannedShipQty <= 0 {
				return apperr.ErrConflict("cannot create shipment with unpacked or unpicked lines")
			}
			details = append(details, domain.WmsShipmentDetail{
				ID:               uuid.New(),
				TenantID:         input.TenantID,
				ShipmentID:       shipment.ID,
				OutboundDetailID: d.ID,
				ShippedQty:       plannedShipQty,
			})
		}
		shipment.Details = details
		if len(shipment.Details) == 0 {
			return apperr.ErrConflict("shipment requires at least one packed outbound line")
		}

		if err := uc.ShipmentRepo.Save(txCtx, shipment); err != nil {
			return fmt.Errorf("save shipment: %w", err)
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, shipment.ID, "Shipment", "ShipmentCreated", map[string]any{
			"shipment_id":        shipment.ID.String(),
			"shipment_no":        shipmentNo,
			"outbound_header_id": header.ID.String(),
		})

		output = CreateShipmentOutput{
			ShipmentID: shipment.ID,
			ShipmentNo: shipmentNo,
		}
		return nil
	})

	return &output, err
}

// ---- Dispatch Shipment ---------------------------------------------------

type DispatchShipmentInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	ShipmentID  uuid.UUID
	UserID      uuid.UUID
}

type DispatchShipmentOutput struct {
	ShipmentID    uuid.UUID `json:"shipment_id"`
	ShipmentNo    string    `json:"shipment_no"`
	Status        string    `json:"status"`
	DepartureTime string    `json:"departure_time"`
}

type DispatchShipmentUseCase struct {
	BaseShipmentUseCase
}

func NewDispatchShipmentUseCase(base BaseShipmentUseCase) *DispatchShipmentUseCase {
	return &DispatchShipmentUseCase{BaseShipmentUseCase: base}
}

func (uc *DispatchShipmentUseCase) Execute(ctx context.Context, input DispatchShipmentInput) (*DispatchShipmentOutput, error) {
	var output DispatchShipmentOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		shipment, err := uc.ShipmentRepo.FindByID(txCtx, input.ShipmentID)
		if err != nil {
			return apperr.ErrNotFound("shipment not found")
		}
		if shipment.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if shipment.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("warehouse mismatch")
		}
		if shipment.ShipmentStatus != domain.WmsShipmentStatusPlanned && shipment.ShipmentStatus != domain.WmsShipmentStatusReadyToDispatch {
			return apperr.ErrConflict("shipment must be PLANNED or READY_TO_DISPATCH to dispatch")
		}
		header, err := uc.OutboundRepo.FindHeaderByID(txCtx, shipment.OutboundHeaderID)
		if err != nil {
			return apperr.ErrNotFound("outbound header not found")
		}
		if header.TenantID != input.TenantID {
			return apperr.ErrForbidden("outbound tenant mismatch")
		}
		if header.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("outbound warehouse mismatch")
		}
		if err := uc.validateOutboundVASReady(txCtx, header); err != nil {
			return err
		}
		if header.OutboundStatus != domain.OutboundStatusPacked {
			return apperr.ErrConflict("packing must be completed before dispatch")
		}
		if shipment.LabelGeneratedAt == nil {
			return apperr.ErrConflict("shipping label must be generated before dispatch")
		}
		if err := uc.postGoodsIssue(txCtx, shipment, header, input.UserID); err != nil {
			return err
		}

		now := time.Now().UTC()
		shippedQtyByDetailID := make(map[uuid.UUID]float64, len(shipment.Details))
		for _, detail := range shipment.Details {
			shippedQtyByDetailID[detail.OutboundDetailID] += detail.ShippedQty
		}
		for i := range header.Details {
			detail := &header.Details[i]
			if detail.LineStatus == domain.OutboundLineCancelled {
				continue
			}
			shippedQty, ok := shippedQtyByDetailID[detail.ID]
			if !ok || shippedQty <= 0 {
				return apperr.ErrConflict("shipment is missing outbound detail lines")
			}
			if shippedQty > detail.PickedQty {
				return apperr.ErrConflict("shipment quantity cannot exceed picked quantity")
			}
			detail.ShippedQty = shippedQty
			detail.LineStatus = domain.OutboundLineShipped
			if err := uc.OutboundRepo.UpdateDetail(txCtx, detail); err != nil {
				return fmt.Errorf("update outbound shipped quantities: %w", err)
			}
		}
		shipment.ShipmentStatus = domain.WmsShipmentStatusDeparted
		shipment.DispatchedBy = &input.UserID
		shipment.DepartureTime = &now

		if err := uc.ShipmentRepo.Update(txCtx, shipment); err != nil {
			return fmt.Errorf("update shipment: %w", err)
		}

		header.OutboundStatus = domain.OutboundStatusShipped
		if err := uc.OutboundRepo.UpdateHeader(txCtx, header); err != nil {
			uc.Log.Warn("failed to update outbound status on dispatch", zap.Error(err))
		}
		if header.SalesOrderID != nil {
			if err := uc.OutboundRepo.MarkSalesOrderShippedInvoicePending(txCtx, input.TenantID, *header.SalesOrderID); err != nil {
				return fmt.Errorf("mark sales order shipped and invoice pending: %w", err)
			}
		}

		if shipment.LoadPlanID != nil {
			loadPlan, err := uc.LoadPlanRepo.FindByID(txCtx, *shipment.LoadPlanID)
			if err == nil && loadPlan.TenantID == input.TenantID && loadPlan.WarehouseID == input.WarehouseID {
				loadPlan.LoadStatus = domain.LoadPlanStatusDeparted
				nowCopy := now
				loadPlan.ActualDeparture = &nowCopy
				if err := uc.LoadPlanRepo.Update(txCtx, loadPlan); err != nil {
					uc.Log.Warn("failed to update load plan on dispatch", zap.Error(err))
				}
			}
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, shipment.ID, "Shipment", "ShipmentDispatched", map[string]any{
			"shipment_id":    shipment.ID.String(),
			"shipment_no":    shipment.ShipmentNo,
			"dispatched_by":  input.UserID.String(),
			"departure_time": now.Format(time.RFC3339),
		})
		_ = uc.emitOutboxEvent(txCtx, input.TenantID, shipment.ID, "Shipment", "ShipmentDeparted", map[string]any{
			"shipment_id":    shipment.ID.String(),
			"shipment_no":    shipment.ShipmentNo,
			"departure_time": now.Format(time.RFC3339),
		})

		output = DispatchShipmentOutput{
			ShipmentID:    shipment.ID,
			ShipmentNo:    shipment.ShipmentNo,
			Status:        domain.WmsShipmentStatusDeparted.String(),
			DepartureTime: now.Format(time.RFC3339),
		}
		return nil
	})

	return &output, err
}

// ---- List Shipments -------------------------------------------------------

type ListShipmentsInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	Limit       int
	Offset      int
	Status      *domain.WmsShipmentStatus
}

type ListShipmentsOutput struct {
	Shipments []*domain.WmsShipment `json:"shipments"`
	Total     int64                 `json:"total"`
}

type ListShipmentsUseCase struct {
	BaseShipmentUseCase
}

func NewListShipmentsUseCase(base BaseShipmentUseCase) *ListShipmentsUseCase {
	return &ListShipmentsUseCase{BaseShipmentUseCase: base}
}

func (uc *ListShipmentsUseCase) Execute(ctx context.Context, input ListShipmentsInput) (*ListShipmentsOutput, error) {
	rows, total, err := uc.ShipmentRepo.List(ctx, input.TenantID, input.WarehouseID, input.Limit, input.Offset, input.Status)
	if err != nil {
		return nil, err
	}
	return &ListShipmentsOutput{Shipments: rows, Total: total}, nil
}

// ---- Get Shipment By ID ---------------------------------------------------

type GetShipmentByIDInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	ID          uuid.UUID
}

type GetShipmentByIDOutput struct {
	Shipment *domain.WmsShipment `json:"shipment"`
}

type GetShipmentByIDUseCase struct {
	BaseShipmentUseCase
}

func NewGetShipmentByIDUseCase(base BaseShipmentUseCase) *GetShipmentByIDUseCase {
	return &GetShipmentByIDUseCase{BaseShipmentUseCase: base}
}

func (uc *GetShipmentByIDUseCase) Execute(ctx context.Context, input GetShipmentByIDInput) (*GetShipmentByIDOutput, error) {
	shipment, err := uc.ShipmentRepo.FindByID(ctx, input.ID)
	if err != nil {
		return nil, apperr.ErrNotFound("shipment not found")
	}
	if shipment.TenantID != input.TenantID {
		return nil, apperr.ErrForbidden("tenant mismatch")
	}
	if shipment.WarehouseID != input.WarehouseID {
		return nil, apperr.ErrForbidden("warehouse mismatch")
	}
	return &GetShipmentByIDOutput{Shipment: shipment}, nil
}

type MarkShipmentInTransitInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	ShipmentID  uuid.UUID
	UserID      uuid.UUID
}

type ConfirmDeliveryInput struct {
	TenantID      uuid.UUID
	WarehouseID   uuid.UUID
	ShipmentID    uuid.UUID
	ReceiverName  string
	ReceivedAt    *time.Time
	DeliveryNotes string
	PODReference  string
	UserID        uuid.UUID
}

type FailDeliveryInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	ShipmentID  uuid.UUID
	Reason      string
	UserID      uuid.UUID
}

type ReturnToWarehouseInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	ShipmentID  uuid.UUID
	Reason      string
	UserID      uuid.UUID
}

type ShipmentTransitionOutput struct {
	ShipmentID uuid.UUID `json:"shipment_id"`
	ShipmentNo string    `json:"shipment_no"`
	Status     string    `json:"status"`
}

type MarkShipmentInTransitUseCase struct{ BaseShipmentUseCase }
type ConfirmDeliveryUseCase struct{ BaseShipmentUseCase }
type FailDeliveryUseCase struct{ BaseShipmentUseCase }
type ReturnToWarehouseUseCase struct{ BaseShipmentUseCase }

func NewMarkShipmentInTransitUseCase(base BaseShipmentUseCase) *MarkShipmentInTransitUseCase {
	return &MarkShipmentInTransitUseCase{BaseShipmentUseCase: base}
}
func NewConfirmDeliveryUseCase(base BaseShipmentUseCase) *ConfirmDeliveryUseCase {
	return &ConfirmDeliveryUseCase{BaseShipmentUseCase: base}
}
func NewFailDeliveryUseCase(base BaseShipmentUseCase) *FailDeliveryUseCase {
	return &FailDeliveryUseCase{BaseShipmentUseCase: base}
}
func NewReturnToWarehouseUseCase(base BaseShipmentUseCase) *ReturnToWarehouseUseCase {
	return &ReturnToWarehouseUseCase{BaseShipmentUseCase: base}
}

func (uc *MarkShipmentInTransitUseCase) Execute(ctx context.Context, input MarkShipmentInTransitInput) (*ShipmentTransitionOutput, error) {
	var output ShipmentTransitionOutput
	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		shipment, err := uc.ShipmentRepo.FindByID(txCtx, input.ShipmentID)
		if err != nil {
			return apperr.ErrNotFound("shipment not found")
		}
		if shipment.TenantID != input.TenantID || shipment.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("shipment outside current scope")
		}
		if shipment.ShipmentStatus != domain.WmsShipmentStatusDeparted && shipment.ShipmentStatus != domain.WmsShipmentStatusDispatched {
			return apperr.ErrConflict("shipment must be DEPARTED before it can move in transit")
		}
		now := time.Now().UTC()
		shipment.ShipmentStatus = domain.WmsShipmentStatusInTransit
		shipment.InTransitAt = &now
		if err := uc.ShipmentRepo.Update(txCtx, shipment); err != nil {
			return err
		}
		_ = uc.emitOutboxEvent(txCtx, input.TenantID, shipment.ID, "Shipment", "ShipmentInTransit", map[string]any{"shipment_id": shipment.ID.String(), "shipment_no": shipment.ShipmentNo})
		output = ShipmentTransitionOutput{ShipmentID: shipment.ID, ShipmentNo: shipment.ShipmentNo, Status: shipment.ShipmentStatus.String()}
		return nil
	})
	return &output, err
}

func (uc *ConfirmDeliveryUseCase) Execute(ctx context.Context, input ConfirmDeliveryInput) (*ShipmentTransitionOutput, error) {
	var output ShipmentTransitionOutput
	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		shipment, err := uc.ShipmentRepo.FindByID(txCtx, input.ShipmentID)
		if err != nil {
			return apperr.ErrNotFound("shipment not found")
		}
		if shipment.TenantID != input.TenantID || shipment.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("shipment outside current scope")
		}
		if shipment.ShipmentStatus != domain.WmsShipmentStatusDeparted && shipment.ShipmentStatus != domain.WmsShipmentStatusInTransit {
			return apperr.ErrConflict("shipment must be DEPARTED or IN_TRANSIT before delivery confirmation")
		}
		if strings.TrimSpace(input.PODReference) == "" || strings.TrimSpace(input.DeliveryNotes) == "" {
			return apperr.ErrBadRequest("manual POD confirmation requires a POD reference and delivery notes")
		}
		now := time.Now().UTC()
		receivedAt := now
		if input.ReceivedAt != nil {
			receivedAt = input.ReceivedAt.UTC()
		}
		shipment.ShipmentStatus = domain.WmsShipmentStatusDelivered
		shipment.DeliveredAt = &receivedAt
		shipment.ReceiverName = strings.TrimSpace(input.ReceiverName)
		shipment.DeliveryNotes = strings.TrimSpace(input.DeliveryNotes)
		shipment.PODReference = strings.TrimSpace(input.PODReference)
		shipment.PODConfirmedVia = "MANUAL_OVERRIDE"
		if err := uc.ShipmentRepo.Update(txCtx, shipment); err != nil {
			return err
		}
		header, err := uc.OutboundRepo.FindHeaderByID(txCtx, shipment.OutboundHeaderID)
		if err == nil && header.TenantID == input.TenantID && header.WarehouseID == input.WarehouseID {
			if header.SalesOrderID != nil {
				if err := uc.OutboundRepo.MarkSalesOrderDelivered(txCtx, input.TenantID, *header.SalesOrderID); err != nil {
					return fmt.Errorf("refresh sales order delivery fulfillment: %w", err)
				}
				_ = uc.emitOutboxEvent(txCtx, input.TenantID, *header.SalesOrderID, "SalesOrder", "SalesOrderDeliveryUpdated", map[string]any{"sales_order_id": header.SalesOrderID.String(), "shipment_id": shipment.ID.String()})
			}
		}
		_ = uc.emitOutboxEvent(txCtx, input.TenantID, shipment.ID, "Shipment", "ShipmentDelivered", map[string]any{
			"shipment_id": shipment.ID.String(), "shipment_no": shipment.ShipmentNo, "receiver_name": input.ReceiverName, "pod_reference": input.PODReference,
		})
		_ = uc.emitOutboxEvent(txCtx, input.TenantID, shipment.ID, "Shipment", "AvolexPODConfirmed", map[string]any{
			"shipment_id": shipment.ID.String(), "shipment_no": shipment.ShipmentNo, "receiver_name": input.ReceiverName, "pod_reference": input.PODReference, "delivered_at": receivedAt.Format(time.RFC3339),
		})
		output = ShipmentTransitionOutput{ShipmentID: shipment.ID, ShipmentNo: shipment.ShipmentNo, Status: shipment.ShipmentStatus.String()}
		return nil
	})
	return &output, err
}

func (uc *FailDeliveryUseCase) Execute(ctx context.Context, input FailDeliveryInput) (*ShipmentTransitionOutput, error) {
	var output ShipmentTransitionOutput
	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		shipment, err := uc.ShipmentRepo.FindByID(txCtx, input.ShipmentID)
		if err != nil {
			return apperr.ErrNotFound("shipment not found")
		}
		if shipment.TenantID != input.TenantID || shipment.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("shipment outside current scope")
		}
		if shipment.ShipmentStatus != domain.WmsShipmentStatusDeparted && shipment.ShipmentStatus != domain.WmsShipmentStatusInTransit {
			return apperr.ErrConflict("only departed or in-transit shipments can be marked delivery failed")
		}
		if input.Reason == "" {
			return apperr.ErrBadRequest("delivery failure reason is required")
		}
		now := time.Now().UTC()
		shipment.DeliveryFailedAt = &now
		shipment.DeliveryFailureReason = input.Reason
		if err := uc.ShipmentRepo.Update(txCtx, shipment); err != nil {
			return err
		}
		_ = uc.emitOutboxEvent(txCtx, input.TenantID, shipment.ID, "Shipment", "ShipmentDeliveryFailed", map[string]any{"shipment_id": shipment.ID.String(), "reason": input.Reason})
		output = ShipmentTransitionOutput{ShipmentID: shipment.ID, ShipmentNo: shipment.ShipmentNo, Status: shipment.ShipmentStatus.String()}
		return nil
	})
	return &output, err
}

func (uc *ReturnToWarehouseUseCase) Execute(ctx context.Context, input ReturnToWarehouseInput) (*ShipmentTransitionOutput, error) {
	var output ShipmentTransitionOutput
	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		shipment, err := uc.ShipmentRepo.FindByID(txCtx, input.ShipmentID)
		if err != nil {
			return apperr.ErrNotFound("shipment not found")
		}
		if shipment.TenantID != input.TenantID || shipment.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("shipment outside current scope")
		}
		if shipment.DeliveryFailedAt == nil && shipment.ShipmentStatus != domain.WmsShipmentStatusDeparted && shipment.ShipmentStatus != domain.WmsShipmentStatusInTransit {
			return apperr.ErrConflict("only failed, departed, or in-transit shipments can return to warehouse")
		}
		now := time.Now().UTC()
		shipment.ReturnedAt = &now
		shipment.ShipmentStatus = domain.WmsShipmentStatusClosed
		if err := uc.ShipmentRepo.Update(txCtx, shipment); err != nil {
			return err
		}
		_ = uc.emitOutboxEvent(txCtx, input.TenantID, shipment.ID, "Shipment", "ShipmentReturnedToWarehouse", map[string]any{"shipment_id": shipment.ID.String(), "reason": input.Reason})
		output = ShipmentTransitionOutput{ShipmentID: shipment.ID, ShipmentNo: shipment.ShipmentNo, Status: shipment.ShipmentStatus.String()}
		return nil
	})
	return &output, err
}
