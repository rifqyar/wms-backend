package usecase

import (
	"context"
	"strings"
	"time"

	"github.com/rifqyar/wms-backend/internal/wms/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type PublicPODLookupOutput struct {
	Label    *domain.ShippingLabel `json:"label"`
	Shipment *domain.WmsShipment   `json:"shipment"`
}

type PublicPODSubmitInput struct {
	Token         string
	ReceiverName  string
	DriverName    string
	DeliveryNotes string
	ProofURL      string
	ClientIP      string
	ReceivedAt    *time.Time
}

type PublicPODUseCase struct {
	BaseOutboundEnterpriseUseCase
}

func NewPublicPODUseCase(base BaseOutboundEnterpriseUseCase) *PublicPODUseCase {
	return &PublicPODUseCase{BaseOutboundEnterpriseUseCase: base}
}

func (uc *PublicPODUseCase) Lookup(ctx context.Context, token string) (*PublicPODLookupOutput, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, apperr.ErrBadRequest("POD token is required")
	}
	label, err := uc.LabelRepo.FindByPODToken(ctx, token)
	if err != nil {
		return nil, apperr.ErrNotFound("POD link")
	}
	shipment, err := uc.ShipmentRepo.FindByID(ctx, label.ShipmentID)
	if err != nil {
		return nil, apperr.ErrNotFound("shipment")
	}
	if shipment.TenantID != label.TenantID || shipment.WarehouseID != label.WarehouseID {
		return nil, apperr.ErrConflict("POD label does not match shipment scope")
	}
	return &PublicPODLookupOutput{Label: label, Shipment: shipment}, nil
}

func (uc *PublicPODUseCase) Submit(ctx context.Context, input PublicPODSubmitInput) (*ShipmentTransitionOutput, error) {
	if strings.TrimSpace(input.ReceiverName) == "" {
		return nil, apperr.ErrBadRequest("receiver name is required")
	}
	if strings.TrimSpace(input.DriverName) == "" {
		return nil, apperr.ErrBadRequest("driver name is required")
	}
	if strings.TrimSpace(input.ProofURL) == "" {
		return nil, apperr.ErrBadRequest("delivery proof is required")
	}

	var output ShipmentTransitionOutput
	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		lookup, err := uc.Lookup(txCtx, input.Token)
		if err != nil {
			return err
		}
		shipment := lookup.Shipment
		if shipment.ShipmentStatus == domain.WmsShipmentStatusDelivered {
			return apperr.ErrConflict("POD already confirmed for this shipment")
		}
		if shipment.ShipmentStatus != domain.WmsShipmentStatusDeparted && shipment.ShipmentStatus != domain.WmsShipmentStatusInTransit {
			return apperr.ErrConflict("shipment must be DEPARTED or IN_TRANSIT before POD confirmation")
		}

		now := time.Now().UTC()
		receivedAt := now
		if input.ReceivedAt != nil {
			receivedAt = input.ReceivedAt.UTC()
		}

		shipment.ShipmentStatus = domain.WmsShipmentStatusDelivered
		shipment.DeliveredAt = &receivedAt
		shipment.ReceiverName = strings.TrimSpace(input.ReceiverName)
		shipment.PODDriverName = strings.TrimSpace(input.DriverName)
		shipment.DeliveryNotes = strings.TrimSpace(input.DeliveryNotes)
		shipment.PODReference = lookup.Label.LabelNo
		shipment.PODProofURL = strings.TrimSpace(input.ProofURL)
		shipment.PODConfirmedVia = "PUBLIC_LINK"
		shipment.PODConfirmedIP = strings.TrimSpace(input.ClientIP)
		if err := uc.ShipmentRepo.Update(txCtx, shipment); err != nil {
			return err
		}

		header, err := uc.OutboundRepo.FindHeaderByID(txCtx, shipment.OutboundHeaderID)
		if err == nil && header.TenantID == shipment.TenantID && header.WarehouseID == shipment.WarehouseID && header.SalesOrderID != nil {
			if err := uc.OutboundRepo.MarkSalesOrderDelivered(txCtx, shipment.TenantID, *header.SalesOrderID); err != nil {
				return err
			}
			_ = uc.emitOutboxEvent(txCtx, shipment.TenantID, *header.SalesOrderID, "SalesOrder", "SalesOrderDeliveryUpdated", map[string]any{
				"sales_order_id": header.SalesOrderID.String(),
				"shipment_id":    shipment.ID.String(),
			})
		}

		payload := map[string]any{
			"shipment_id":   shipment.ID.String(),
			"shipment_no":   shipment.ShipmentNo,
			"label_no":      lookup.Label.LabelNo,
			"receiver_name": shipment.ReceiverName,
			"driver_name":   shipment.PODDriverName,
			"pod_reference": shipment.PODReference,
			"proof_url":     shipment.PODProofURL,
			"delivered_at":  receivedAt.Format(time.RFC3339),
			"confirmed_via": shipment.PODConfirmedVia,
		}
		_ = uc.emitOutboxEvent(txCtx, shipment.TenantID, shipment.ID, "Shipment", "ShipmentDelivered", payload)
		_ = uc.emitOutboxEvent(txCtx, shipment.TenantID, shipment.ID, "Shipment", "AvolexPODConfirmed", payload)
		output = ShipmentTransitionOutput{ShipmentID: shipment.ID, ShipmentNo: shipment.ShipmentNo, Status: shipment.ShipmentStatus.String()}
		return nil
	})
	return &output, err
}
