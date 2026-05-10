package usecase

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type BaseYardUseCase struct {
	YardRepo   repository.YardRepository
	OutboxRepo OutboxSaver
	Uow        transaction.UnitOfWork
	Log        *zap.Logger
}

func (uc *BaseYardUseCase) emitOutboxEvent(ctx context.Context, tenantID, aggregateID uuid.UUID, aggregateType, eventType string, payloadData map[string]any) error {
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

// ==============================================================================
// Assign Trailer to Yard (POST /api/v1/wms/yard/trailers/assign)
// ==============================================================================

type AssignTrailerInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	TrailerNo   string     `json:"trailer_no"`
	CarrierName string     `json:"carrier_name"`
	CheckinID   *uuid.UUID `json:"checkin_id"`
}

type AssignTrailerOutput struct {
	TrailerID  uuid.UUID `json:"trailer_id"`
	YardSlotID uuid.UUID `json:"yard_slot_id"`
	SlotCode   string    `json:"slot_code"`
}

type AssignTrailerUseCase struct {
	BaseYardUseCase
}

func NewAssignTrailerUseCase(base BaseYardUseCase) *AssignTrailerUseCase {
	return &AssignTrailerUseCase{base}
}

func (uc *AssignTrailerUseCase) Execute(ctx context.Context, input AssignTrailerInput) (*AssignTrailerOutput, error) {
	var output AssignTrailerOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		// Find available yard slot
		slot, err := uc.YardRepo.FindAvailableYardSlot(txCtx, input.TenantID, input.WarehouseID, domain.YardSlotTypeInbound)
		if err != nil {
			return apperr.ErrConflict("No available yard slots")
		}

		// Mark slot as occupied
		slot.IsOccupied = true
		if err := uc.YardRepo.UpdateYardSlot(txCtx, slot); err != nil {
			return err
		}

		now := time.Now().UTC()
		trailer := &domain.TrailerTracking{
			ID:          uuid.New(),
			TenantID:    input.TenantID,
			WarehouseID: input.WarehouseID,
			TrailerNo:   input.TrailerNo,
			CarrierName: input.CarrierName,
			YardSlotID:  &slot.ID,
			CheckinID:   input.CheckinID,
			Status:      domain.TrailerStatusInYard,
			ArrivedAt:   now,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		if err := uc.YardRepo.SaveTrailer(txCtx, trailer); err != nil {
			return err
		}

		output.TrailerID = trailer.ID
		output.YardSlotID = slot.ID
		output.SlotCode = slot.SlotCode

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, trailer.ID, "TrailerTracking", "TrailerAssignedToYard", map[string]any{
			"trailer_id": trailer.ID, "yard_slot": slot.SlotCode, "trailer_no": input.TrailerNo,
		})

		return nil
	})

	return &output, err
}

// ==============================================================================
// Move Trailer to Dock (POST /api/v1/wms/yard/trailers/:id/dock)
// ==============================================================================

type MoveTrailerToDockInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	TrailerID   uuid.UUID
	DockID      uuid.UUID `json:"dock_id"`
}

type MoveTrailerToDockUseCase struct {
	BaseYardUseCase
}

func NewMoveTrailerToDockUseCase(base BaseYardUseCase) *MoveTrailerToDockUseCase {
	return &MoveTrailerToDockUseCase{base}
}

func (uc *MoveTrailerToDockUseCase) Execute(ctx context.Context, input MoveTrailerToDockInput) error {
	return uc.Uow.Do(ctx, func(txCtx context.Context) error {
		trailer, err := uc.YardRepo.FindTrailer(txCtx, input.TrailerID)
		if err != nil {
			return err
		}

		if trailer.Status != domain.TrailerStatusInYard {
			return apperr.ErrConflict("Trailer is not in yard")
		}

		// Free up the yard slot
		if trailer.YardSlotID != nil {
			slot, err := uc.YardRepo.FindAvailableYardSlot(txCtx, input.TenantID, input.WarehouseID, domain.YardSlotTypeInbound)
			// If we can't find the slot, that's OK - we'll just proceed
			if err == nil && slot != nil {
				// The slot is already not occupied since FindAvailable returns unoccupied ones
				// We need to find the OCCUPIED one by ID instead
			}
			// Release the yard slot by updating directly
			releaseSlot := &domain.YardSlot{ID: *trailer.YardSlotID}
			releaseSlot.IsOccupied = false
			if updateErr := uc.YardRepo.UpdateYardSlot(txCtx, releaseSlot); updateErr != nil {
				uc.Log.Warn("Failed to release yard slot", zap.Error(updateErr))
			}
		}

		now := time.Now().UTC()
		trailer.DockID = &input.DockID
		trailer.Status = domain.TrailerStatusAtDock
		trailer.DockedAt = &now
		trailer.UpdatedAt = now

		if err := uc.YardRepo.UpdateTrailer(txCtx, trailer); err != nil {
			return err
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, trailer.ID, "TrailerTracking", "TrailerDockedAtDoor", map[string]any{
			"trailer_id": trailer.ID, "dock_id": input.DockID,
		})

		return nil
	})
}

// ==============================================================================
// Depart Trailer (POST /api/v1/wms/yard/trailers/:id/depart)
// ==============================================================================

type DepartTrailerInput struct {
	TenantID  uuid.UUID
	TrailerID uuid.UUID
}

type DepartTrailerUseCase struct {
	BaseYardUseCase
}

func NewDepartTrailerUseCase(base BaseYardUseCase) *DepartTrailerUseCase {
	return &DepartTrailerUseCase{base}
}

func (uc *DepartTrailerUseCase) Execute(ctx context.Context, input DepartTrailerInput) error {
	return uc.Uow.Do(ctx, func(txCtx context.Context) error {
		trailer, err := uc.YardRepo.FindTrailer(txCtx, input.TrailerID)
		if err != nil {
			return err
		}

		now := time.Now().UTC()
		trailer.Status = domain.TrailerStatusDeparted
		trailer.DepartedAt = &now
		trailer.UpdatedAt = now

		if err := uc.YardRepo.UpdateTrailer(txCtx, trailer); err != nil {
			return err
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, trailer.ID, "TrailerTracking", "TrailerDeparted", map[string]any{
			"trailer_id": trailer.ID, "trailer_no": trailer.TrailerNo,
		})

		return nil
	})
}

// ==============================================================================
// List Active Trailers (GET /api/v1/wms/yard/trailers)
// ==============================================================================

type ListTrailersInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
}

type ListTrailersOutput struct {
	Trailers []*domain.TrailerTracking `json:"trailers"`
}

type ListTrailersUseCase struct {
	BaseYardUseCase
}

func NewListTrailersUseCase(base BaseYardUseCase) *ListTrailersUseCase {
	return &ListTrailersUseCase{base}
}

func (uc *ListTrailersUseCase) Execute(ctx context.Context, input ListTrailersInput) (*ListTrailersOutput, error) {
	trailers, err := uc.YardRepo.ListActiveTrailers(ctx, input.TenantID, input.WarehouseID)
	if err != nil {
		return nil, err
	}
	return &ListTrailersOutput{Trailers: trailers}, nil
}

// ==============================================================================
// Update Transport ETA (POST /api/v1/wms/transports/eta)
// ==============================================================================

type UpdateTransportETAInput struct {
	TenantID    uuid.UUID
	TransportID uuid.UUID  `json:"transport_id"`
	ETA         *time.Time `json:"eta"`
	Lat         *float64   `json:"lat"`
	Lon         *float64   `json:"lon"`
}

type UpdateTransportETAUseCase struct {
	BaseYardUseCase
}

func NewUpdateTransportETAUseCase(base BaseYardUseCase) *UpdateTransportETAUseCase {
	return &UpdateTransportETAUseCase{base}
}

func (uc *UpdateTransportETAUseCase) Execute(ctx context.Context, input UpdateTransportETAInput) error {
	transport, err := uc.YardRepo.FindTransport(ctx, input.TransportID)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	if input.ETA != nil {
		transport.ETA = input.ETA
	}
	if input.Lat != nil {
		transport.LastLocationLat = input.Lat
	}
	if input.Lon != nil {
		transport.LastLocationLon = input.Lon
	}
	transport.UpdatedAt = now

	return uc.YardRepo.UpdateTransport(ctx, transport)
}

// ==============================================================================
// Create Inbound Transport (POST /api/v1/wms/transports)
// ==============================================================================

type CreateTransportInput struct {
	TenantID      uuid.UUID
	WarehouseID   uuid.UUID
	AppointmentID *uuid.UUID `json:"appointment_id"`
	CarrierCode   string     `json:"carrier_code"`
	CarrierName   string     `json:"carrier_name"`
	TrackingNo    string     `json:"tracking_no"`
	VehicleNo     string     `json:"vehicle_no"`
	ETA           *time.Time `json:"eta"`
}

type CreateTransportOutput struct {
	TransportID uuid.UUID `json:"transport_id"`
}

type CreateTransportUseCase struct {
	BaseYardUseCase
}

func NewCreateTransportUseCase(base BaseYardUseCase) *CreateTransportUseCase {
	return &CreateTransportUseCase{base}
}

func (uc *CreateTransportUseCase) Execute(ctx context.Context, input CreateTransportInput) (*CreateTransportOutput, error) {
	now := time.Now().UTC()
	transport := &domain.InboundTransport{
		ID:            uuid.New(),
		TenantID:      input.TenantID,
		WarehouseID:   input.WarehouseID,
		AppointmentID: input.AppointmentID,
		CarrierCode:   input.CarrierCode,
		CarrierName:   input.CarrierName,
		TrackingNo:    input.TrackingNo,
		VehicleNo:     input.VehicleNo,
		ETA:           input.ETA,
		Status:        domain.TransportStatusInTransit,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := uc.YardRepo.SaveTransport(ctx, transport); err != nil {
		return nil, err
	}

	return &CreateTransportOutput{TransportID: transport.ID}, nil
}
