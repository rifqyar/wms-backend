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
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type BaseShipmentUseCase struct {
	ShipmentRepo repository.ShipmentRepository
	OutboundRepo repository.OutboundRepository
	LoadPlanRepo repository.LoadPlanRepository
	VASRepo      repository.VASRepository
	OutboxRepo   OutboxSaver
	Uow          transaction.UnitOfWork
	Log          *zap.Logger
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
		if err := uc.validateOutboundVASReady(txCtx, header); err != nil {
			return err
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
			ShipmentStatus:   domain.WmsShipmentStatusPending,
			LoadPlanID:       input.LoadPlanID,
			CarrierID:        input.CarrierID,
			DockDoorID:       input.DockDoorID,
			StagingArea:      input.StagingArea,
			CreatedAt:        now,
		}
		if input.VehicleNo != nil {
			shipment.VehicleNo = *input.VehicleNo
		}
		if input.DriverName != nil {
			shipment.DriverName = *input.DriverName
		}

		details := make([]domain.WmsShipmentDetail, 0, len(header.Details))
		for i, d := range header.Details {
			if d.LineStatus == domain.OutboundLineCancelled {
				continue
			}
			shippedQty := d.PickedQty
			if shippedQty <= 0 {
				return apperr.ErrConflict("cannot create shipment with unpacked or unpicked lines")
			}
			details = append(details, domain.WmsShipmentDetail{
				ID:               uuid.New(),
				TenantID:         input.TenantID,
				ShipmentID:       shipment.ID,
				OutboundDetailID: d.ID,
				ShippedQty:       shippedQty,
			})
			header.Details[i].ShippedQty = shippedQty
			header.Details[i].LineStatus = domain.OutboundLineShipped
		}
		shipment.Details = details

		if err := uc.ShipmentRepo.Save(txCtx, shipment); err != nil {
			return fmt.Errorf("save shipment: %w", err)
		}

		for i := range header.Details {
			if err := uc.OutboundRepo.UpdateDetail(txCtx, &header.Details[i]); err != nil {
				return fmt.Errorf("update outbound shipped quantities: %w", err)
			}
		}
		if err := uc.OutboundRepo.UpdateHeader(txCtx, header); err != nil {
			uc.Log.Warn("failed to update outbound header after shipment creation", zap.Error(err))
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
		if shipment.ShipmentStatus != domain.WmsShipmentStatusPending && shipment.ShipmentStatus != domain.WmsShipmentStatusLoading {
			return apperr.ErrConflict("shipment must be in PENDING or LOADING status to dispatch")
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

		now := time.Now().UTC()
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
