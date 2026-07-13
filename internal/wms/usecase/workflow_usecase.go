package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// ---- Base Outbound Enterprise Use Case -------------------------------------

type BaseOutboundEnterpriseUseCase struct {
	ApprovalRepo  repository.OutboundApprovalRepository
	ExceptionRepo repository.OutboundExceptionRepository
	LabelRepo     repository.ShippingLabelRepository
	OutboundRepo  repository.OutboundRepository
	ShipmentRepo  repository.ShipmentRepository
	OutboxRepo    OutboxSaver
	Uow           transaction.UnitOfWork
	Log           *zap.Logger
}

func (uc *BaseOutboundEnterpriseUseCase) emitOutboxEvent(ctx context.Context, tenantID, aggregateID uuid.UUID, aggregateType, eventType string, payloadData map[string]any) error {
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

// ---- Request Approval -----------------------------------------------------

type RequestApprovalInput struct {
	TenantID         uuid.UUID
	WarehouseID      uuid.UUID
	OutboundHeaderID uuid.UUID
	ApprovalType     int16   `json:"approval_type"`
	Remarks          *string `json:"remarks,omitempty"`
	UserID           uuid.UUID
}

type RequestApprovalOutput struct {
	ApprovalID       uuid.UUID `json:"approval_id"`
	OutboundHeaderID uuid.UUID `json:"outbound_header_id"`
	ApprovalType     int16     `json:"approval_type"`
	ApprovalStatus   int16     `json:"approval_status"`
}

type RequestApprovalUseCase struct {
	BaseOutboundEnterpriseUseCase
}

func NewRequestApprovalUseCase(base BaseOutboundEnterpriseUseCase) *RequestApprovalUseCase {
	return &RequestApprovalUseCase{BaseOutboundEnterpriseUseCase: base}
}

func (uc *RequestApprovalUseCase) Execute(ctx context.Context, input RequestApprovalInput) (*RequestApprovalOutput, error) {
	var output RequestApprovalOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		header, err := uc.OutboundRepo.FindHeaderByID(txCtx, input.OutboundHeaderID)
		if err != nil {
			return apperr.ErrNotFound("outbound header not found")
		}
		if header.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if header.OutboundStatus == domain.OutboundStatusCancelled {
			return apperr.ErrConflict("cannot request approval for cancelled outbound order")
		}
		if header.OutboundStatus == domain.OutboundStatusShipped {
			return apperr.ErrConflict("cannot request approval for shipped outbound order")
		}
		if header.ApprovalStatus == domain.OutboundApprovalNotRequired {
			return apperr.ErrConflict("approval is not required for this outbound order")
		}
		if header.ApprovalStatus == domain.OutboundApprovalPending {
			return apperr.ErrConflict("approval has already been requested")
		}

		now := time.Now().UTC()
		approval := &domain.OutboundApproval{
			ID:               uuid.New(),
			TenantID:         input.TenantID,
			OutboundHeaderID: header.ID,
			ApprovalType:     domain.OutboundApprovalType(input.ApprovalType),
			ApprovalStatus:   domain.OutboundApprovalPending,
			RequestedBy:      &input.UserID,
			RequestedAt:      now,
			Remarks:          input.Remarks,
			CreatedAt:        now,
		}

		if err := uc.ApprovalRepo.Save(txCtx, approval); err != nil {
			return fmt.Errorf("save approval: %w", err)
		}

		header.ApprovalStatus = domain.OutboundApprovalPending
		if err := uc.OutboundRepo.UpdateHeader(txCtx, header); err != nil {
			return fmt.Errorf("update outbound approval status: %w", err)
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, approval.ID, "OutboundApproval", "ApprovalRequested", map[string]any{
			"approval_id":        approval.ID.String(),
			"outbound_header_id": header.ID.String(),
			"approval_type":      input.ApprovalType,
			"requested_by":       input.UserID.String(),
		})

		output = RequestApprovalOutput{
			ApprovalID:       approval.ID,
			OutboundHeaderID: header.ID,
			ApprovalType:     input.ApprovalType,
			ApprovalStatus:   int16(domain.OutboundApprovalPending),
		}
		return nil
	})

	return &output, err
}

// ---- Approve Outbound -----------------------------------------------------

type ApproveOutboundInput struct {
	TenantID   uuid.UUID
	ApprovalID uuid.UUID
	Remarks    *string `json:"remarks,omitempty"`
	UserID     uuid.UUID
}

type ApproveOutboundOutput struct {
	ApprovalID       uuid.UUID `json:"approval_id"`
	ApprovalStatus   int16     `json:"approval_status"`
	OutboundHeaderID uuid.UUID `json:"outbound_header_id"`
}

type ApproveOutboundUseCase struct {
	BaseOutboundEnterpriseUseCase
}

func NewApproveOutboundUseCase(base BaseOutboundEnterpriseUseCase) *ApproveOutboundUseCase {
	return &ApproveOutboundUseCase{BaseOutboundEnterpriseUseCase: base}
}

func (uc *ApproveOutboundUseCase) Execute(ctx context.Context, input ApproveOutboundInput) (*ApproveOutboundOutput, error) {
	var output ApproveOutboundOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		approval, err := uc.ApprovalRepo.FindByID(txCtx, input.ApprovalID)
		if err != nil {
			return apperr.ErrNotFound("approval not found")
		}
		if approval.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if approval.ApprovalStatus != domain.OutboundApprovalPending {
			return apperr.ErrConflict("approval is not in PENDING status")
		}

		now := time.Now().UTC()
		approval.ApprovalStatus = domain.OutboundApprovalApproved
		approval.ApprovedBy = &input.UserID
		approval.ApprovedAt = &now
		if input.Remarks != nil {
			approval.Remarks = input.Remarks
		}

		if err := uc.ApprovalRepo.Update(txCtx, approval); err != nil {
			return fmt.Errorf("update approval: %w", err)
		}

		header, err := uc.OutboundRepo.FindHeaderByID(txCtx, approval.OutboundHeaderID)
		if err != nil {
			return apperr.ErrNotFound("outbound header not found")
		}

		header.ApprovalStatus = domain.OutboundApprovalApproved
		header.ApprovedBy = &input.UserID
		header.ApprovedAt = &now
		if err := uc.OutboundRepo.UpdateHeader(txCtx, header); err != nil {
			return fmt.Errorf("update outbound header: %w", err)
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, approval.ID, "OutboundApproval", "ApprovalApproved", map[string]any{
			"approval_id":        approval.ID.String(),
			"outbound_header_id": header.ID.String(),
			"approved_by":        input.UserID.String(),
		})

		output = ApproveOutboundOutput{
			ApprovalID:       approval.ID,
			ApprovalStatus:   int16(domain.OutboundApprovalApproved),
			OutboundHeaderID: header.ID,
		}
		return nil
	})

	return &output, err
}

// ---- Reject Outbound ------------------------------------------------------

type RejectOutboundInput struct {
	TenantID   uuid.UUID
	ApprovalID uuid.UUID
	Reason     string `json:"reason"`
	UserID     uuid.UUID
}

type RejectOutboundOutput struct {
	ApprovalID       uuid.UUID `json:"approval_id"`
	ApprovalStatus   int16     `json:"approval_status"`
	OutboundHeaderID uuid.UUID `json:"outbound_header_id"`
}

type RejectOutboundUseCase struct {
	BaseOutboundEnterpriseUseCase
}

func NewRejectOutboundUseCase(base BaseOutboundEnterpriseUseCase) *RejectOutboundUseCase {
	return &RejectOutboundUseCase{BaseOutboundEnterpriseUseCase: base}
}

func (uc *RejectOutboundUseCase) Execute(ctx context.Context, input RejectOutboundInput) (*RejectOutboundOutput, error) {
	var output RejectOutboundOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		approval, err := uc.ApprovalRepo.FindByID(txCtx, input.ApprovalID)
		if err != nil {
			return apperr.ErrNotFound("approval not found")
		}
		if approval.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if approval.ApprovalStatus != domain.OutboundApprovalPending {
			return apperr.ErrConflict("approval is not in PENDING status")
		}

		now := time.Now().UTC()
		approval.ApprovalStatus = domain.OutboundApprovalRejected
		approval.RejectedBy = &input.UserID
		approval.RejectedAt = &now
		reason := input.Reason
		approval.Remarks = &reason

		if err := uc.ApprovalRepo.Update(txCtx, approval); err != nil {
			return fmt.Errorf("update approval: %w", err)
		}

		header, err := uc.OutboundRepo.FindHeaderByID(txCtx, approval.OutboundHeaderID)
		if err != nil {
			return apperr.ErrNotFound("outbound header not found")
		}

		header.ApprovalStatus = domain.OutboundApprovalRejected
		if err := uc.OutboundRepo.UpdateHeader(txCtx, header); err != nil {
			return fmt.Errorf("update outbound header: %w", err)
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, approval.ID, "OutboundApproval", "ApprovalRejected", map[string]any{
			"approval_id":        approval.ID.String(),
			"outbound_header_id": header.ID.String(),
			"rejected_by":        input.UserID.String(),
			"reason":             input.Reason,
		})

		output = RejectOutboundOutput{
			ApprovalID:       approval.ID,
			ApprovalStatus:   int16(domain.OutboundApprovalRejected),
			OutboundHeaderID: header.ID,
		}
		return nil
	})

	return &output, err
}

// ---- List Approvals -------------------------------------------------------

type ListApprovalsInput struct {
	TenantID         uuid.UUID
	WarehouseID      uuid.UUID
	OutboundHeaderID *uuid.UUID
	Status           *domain.OutboundApprovalStatus
	Limit            int
	Offset           int
}

type ListApprovalsOutput struct {
	Approvals []*domain.OutboundApproval `json:"approvals"`
	Total     int64                      `json:"total"`
}

type ListApprovalsUseCase struct {
	BaseOutboundEnterpriseUseCase
}

func NewListApprovalsUseCase(base BaseOutboundEnterpriseUseCase) *ListApprovalsUseCase {
	return &ListApprovalsUseCase{BaseOutboundEnterpriseUseCase: base}
}

func (uc *ListApprovalsUseCase) Execute(ctx context.Context, input ListApprovalsInput) (*ListApprovalsOutput, error) {
	var approvals []*domain.OutboundApproval
	var err error

	if input.OutboundHeaderID != nil {
		approvals, err = uc.ApprovalRepo.FindByOutboundHeaderID(ctx, input.TenantID, *input.OutboundHeaderID)
		if err != nil {
			return nil, err
		}
		return &ListApprovalsOutput{Approvals: approvals, Total: int64(len(approvals))}, nil
	}

	approvals, total, err := uc.ApprovalRepo.List(ctx, input.TenantID, input.WarehouseID, input.Limit, input.Offset, input.Status)
	if err != nil {
		return nil, err
	}
	return &ListApprovalsOutput{Approvals: approvals, Total: total}, nil
}

// ---- Record Exception -----------------------------------------------------

type RecordExceptionInput struct {
	TenantID         uuid.UUID
	WarehouseID      uuid.UUID
	ExceptionType    int16
	SourceType       int16
	SourceID         uuid.UUID
	OutboundHeaderID *uuid.UUID `json:"outbound_header_id,omitempty"`
	ProductID        *uuid.UUID `json:"product_id,omitempty"`
	ProductCode      *string    `json:"product_code,omitempty"`
	BinID            *uuid.UUID `json:"bin_id,omitempty"`
	ExpectedQty      *float64   `json:"expected_qty,omitempty"`
	ActualQty        float64    `json:"actual_qty"`
	Remarks          *string    `json:"remarks,omitempty"`
	UserID           uuid.UUID
}

type RecordExceptionOutput struct {
	ExceptionID uuid.UUID `json:"exception_id"`
	ExceptionNo string    `json:"exception_no"`
}

type RecordExceptionUseCase struct {
	BaseOutboundEnterpriseUseCase
}

func NewRecordExceptionUseCase(base BaseOutboundEnterpriseUseCase) *RecordExceptionUseCase {
	return &RecordExceptionUseCase{BaseOutboundEnterpriseUseCase: base}
}

func (uc *RecordExceptionUseCase) Execute(ctx context.Context, input RecordExceptionInput) (*RecordExceptionOutput, error) {
	var output RecordExceptionOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		now := time.Now().UTC()
		exceptionNo := fmt.Sprintf("EX-%s-%d", now.Format("20060102"), now.UnixNano()%100000)

		exception := &domain.OutboundException{
			ID:               uuid.New(),
			TenantID:         input.TenantID,
			WarehouseID:      input.WarehouseID,
			ExceptionNo:      exceptionNo,
			ExceptionType:    domain.OutboundExceptionType(input.ExceptionType),
			SourceType:       domain.OutboundExceptionSourceType(input.SourceType),
			SourceID:         input.SourceID,
			OutboundHeaderID: input.OutboundHeaderID,
			ProductID:        input.ProductID,
			ProductCode:      input.ProductCode,
			BinID:            input.BinID,
			ExpectedQty:      input.ExpectedQty,
			ActualQty:        input.ActualQty,
			ExceptionStatus:  domain.OutboundExceptionOpen,
			CreatedBy:        &input.UserID,
			CreatedAt:        now,
		}
		if input.Remarks != nil {
			exception.Remarks = input.Remarks
		}

		if err := uc.ExceptionRepo.Save(txCtx, exception); err != nil {
			return fmt.Errorf("save exception: %w", err)
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, exception.ID, "OutboundException", "ExceptionRecorded", map[string]any{
			"exception_id":   exception.ID.String(),
			"exception_no":   exceptionNo,
			"exception_type": input.ExceptionType,
			"source_id":      input.SourceID.String(),
		})

		output = RecordExceptionOutput{
			ExceptionID: exception.ID,
			ExceptionNo: exceptionNo,
		}
		return nil
	})

	return &output, err
}

// ---- Resolve Exception ----------------------------------------------------

type ResolveExceptionInput struct {
	TenantID    uuid.UUID
	ExceptionID uuid.UUID
	Resolution  string `json:"resolution"`
	UserID      uuid.UUID
}

type ResolveExceptionOutput struct {
	ExceptionID     uuid.UUID `json:"exception_id"`
	ExceptionStatus int16     `json:"exception_status"`
}

type ResolveExceptionUseCase struct {
	BaseOutboundEnterpriseUseCase
}

func NewResolveExceptionUseCase(base BaseOutboundEnterpriseUseCase) *ResolveExceptionUseCase {
	return &ResolveExceptionUseCase{BaseOutboundEnterpriseUseCase: base}
}

func (uc *ResolveExceptionUseCase) Execute(ctx context.Context, input ResolveExceptionInput) (*ResolveExceptionOutput, error) {
	var output ResolveExceptionOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		exception, err := uc.ExceptionRepo.FindByID(txCtx, input.ExceptionID)
		if err != nil {
			return apperr.ErrNotFound("exception not found")
		}
		if exception.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if exception.ExceptionStatus != domain.OutboundExceptionOpen {
			return apperr.ErrConflict("exception must be in OPEN status to resolve")
		}

		now := time.Now().UTC()
		exception.ExceptionStatus = domain.OutboundExceptionResolved
		exception.Resolution = &input.Resolution
		exception.ResolvedBy = &input.UserID
		exception.ResolvedAt = &now

		if err := uc.ExceptionRepo.Update(txCtx, exception); err != nil {
			return fmt.Errorf("update exception: %w", err)
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, exception.ID, "OutboundException", "ExceptionResolved", map[string]any{
			"exception_id": exception.ID.String(),
			"resolution":   input.Resolution,
			"resolved_by":  input.UserID.String(),
		})

		output = ResolveExceptionOutput{
			ExceptionID:     exception.ID,
			ExceptionStatus: int16(domain.OutboundExceptionResolved),
		}
		return nil
	})

	return &output, err
}

// ---- List Exceptions -------------------------------------------------------

type ListExceptionsInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	Limit       int
	Offset      int
	Status      *domain.OutboundExceptionStatus
}

type ListExceptionsOutput struct {
	Exceptions []*domain.OutboundException `json:"exceptions"`
	Total      int64                       `json:"total"`
}

type ListExceptionsUseCase struct {
	BaseOutboundEnterpriseUseCase
}

func NewListExceptionsUseCase(base BaseOutboundEnterpriseUseCase) *ListExceptionsUseCase {
	return &ListExceptionsUseCase{BaseOutboundEnterpriseUseCase: base}
}

func (uc *ListExceptionsUseCase) Execute(ctx context.Context, input ListExceptionsInput) (*ListExceptionsOutput, error) {
	rows, total, err := uc.ExceptionRepo.List(ctx, input.TenantID, input.WarehouseID, input.Limit, input.Offset, input.Status)
	if err != nil {
		return nil, err
	}
	return &ListExceptionsOutput{Exceptions: rows, Total: total}, nil
}

// ---- Generate Shipping Label -----------------------------------------------

type GenerateShippingLabelInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	ShipmentID  uuid.UUID
	LabelType   int16   `json:"label_type"`
	CarrierCode *string `json:"carrier_code,omitempty"`
	TrackingNo  *string `json:"tracking_no,omitempty"`
	LabelFormat string  `json:"label_format,omitempty"`
	UserID      uuid.UUID
}

type GenerateShippingLabelOutput struct {
	LabelID     uuid.UUID       `json:"label_id"`
	LabelNo     string          `json:"label_no"`
	ShipmentID  uuid.UUID       `json:"shipment_id"`
	LabelType   int16           `json:"label_type"`
	CarrierCode *string         `json:"carrier_code,omitempty"`
	TrackingNo  *string         `json:"tracking_no,omitempty"`
	LabelFormat string          `json:"label_format"`
	LabelData   json.RawMessage `json:"label_data"`
	GeneratedAt time.Time       `json:"generated_at"`
}

type GenerateShippingLabelUseCase struct {
	BaseOutboundEnterpriseUseCase
}

func NewGenerateShippingLabelUseCase(base BaseOutboundEnterpriseUseCase) *GenerateShippingLabelUseCase {
	return &GenerateShippingLabelUseCase{BaseOutboundEnterpriseUseCase: base}
}

func (uc *GenerateShippingLabelUseCase) Execute(ctx context.Context, input GenerateShippingLabelInput) (*GenerateShippingLabelOutput, error) {
	var output GenerateShippingLabelOutput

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

		now := time.Now().UTC()
		labelNo := fmt.Sprintf("LBL-%s-%d", now.Format("20060102"), now.UnixNano()%100000)
		podToken := uuid.NewString()
		podURL := fmt.Sprintf("/pod/%s", podToken)

		labelFormat := input.LabelFormat
		if labelFormat == "" {
			labelFormat = "PDF"
		}

		labelData, _ := json.Marshal(map[string]any{
			"shipment_id":  shipment.ID.String(),
			"shipment_no":  shipment.ShipmentNo,
			"carrier_code": input.CarrierCode,
			"tracking_no":  input.TrackingNo,
			"pod_token":    podToken,
			"pod_url":      podURL,
			"generated_at": now.Format(time.RFC3339),
			"format":       labelFormat,
		})

		label := &domain.ShippingLabel{
			ID:          uuid.New(),
			TenantID:    input.TenantID,
			WarehouseID: input.WarehouseID,
			ShipmentID:  shipment.ID,
			LabelNo:     labelNo,
			LabelType:   domain.LabelType(input.LabelType),
			CarrierCode: input.CarrierCode,
			TrackingNo:  input.TrackingNo,
			LabelFormat: labelFormat,
			LabelData:   labelData,
			GeneratedBy: &input.UserID,
			GeneratedAt: now,
		}

		if err := uc.LabelRepo.Save(txCtx, label); err != nil {
			return fmt.Errorf("save shipping label: %w", err)
		}
		shipment.LabelData = labelData
		shipment.LabelGeneratedAt = &now
		if input.TrackingNo != nil && *input.TrackingNo != "" {
			trackingURL := fmt.Sprintf("tracking:%s", *input.TrackingNo)
			shipment.TrackingURL = &trackingURL
		}
		if shipment.ShipmentStatus == domain.WmsShipmentStatusPlanned || shipment.ShipmentStatus == domain.WmsShipmentStatusDraft {
			shipment.ShipmentStatus = domain.WmsShipmentStatusReadyToDispatch
		}
		if err := uc.ShipmentRepo.Update(txCtx, shipment); err != nil {
			return fmt.Errorf("update shipment label metadata: %w", err)
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, label.ID, "ShippingLabel", "ShippingLabelGenerated", map[string]any{
			"label_id":    label.ID.String(),
			"label_no":    labelNo,
			"shipment_id": shipment.ID.String(),
			"label_type":  input.LabelType,
		})

		output = GenerateShippingLabelOutput{
			LabelID:     label.ID,
			LabelNo:     labelNo,
			ShipmentID:  shipment.ID,
			LabelType:   input.LabelType,
			CarrierCode: input.CarrierCode,
			TrackingNo:  input.TrackingNo,
			LabelFormat: labelFormat,
			LabelData:   json.RawMessage(labelData),
			GeneratedAt: now,
		}
		return nil
	})

	return &output, err
}

// ---- Get Shipping Labels by Shipment ---------------------------------------

type GetShippingLabelsInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	ShipmentID  uuid.UUID
}

type GetShippingLabelsOutput struct {
	Labels []*domain.ShippingLabel `json:"labels"`
}

type GetShippingLabelsUseCase struct {
	BaseOutboundEnterpriseUseCase
}

func NewGetShippingLabelsUseCase(base BaseOutboundEnterpriseUseCase) *GetShippingLabelsUseCase {
	return &GetShippingLabelsUseCase{BaseOutboundEnterpriseUseCase: base}
}

func (uc *GetShippingLabelsUseCase) Execute(ctx context.Context, input GetShippingLabelsInput) (*GetShippingLabelsOutput, error) {
	labels, err := uc.LabelRepo.FindByShipmentID(ctx, input.TenantID, input.ShipmentID)
	if err != nil {
		return nil, err
	}
	return &GetShippingLabelsOutput{Labels: labels}, nil
}

// ---- Lookup Shipping Label for Scan/POD ------------------------------------

type LookupShippingLabelInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	LabelNo     string `json:"label_no"`
}

type LookupShippingLabelOutput struct {
	Label    *domain.ShippingLabel `json:"label"`
	Shipment *domain.WmsShipment   `json:"shipment"`
}

type LookupShippingLabelUseCase struct {
	BaseOutboundEnterpriseUseCase
}

func NewLookupShippingLabelUseCase(base BaseOutboundEnterpriseUseCase) *LookupShippingLabelUseCase {
	return &LookupShippingLabelUseCase{BaseOutboundEnterpriseUseCase: base}
}

func (uc *LookupShippingLabelUseCase) Execute(ctx context.Context, input LookupShippingLabelInput) (*LookupShippingLabelOutput, error) {
	labelNo := strings.TrimSpace(input.LabelNo)
	if labelNo == "" {
		return nil, apperr.ErrBadRequest("label number is required")
	}
	label, err := uc.LabelRepo.FindByLabelNo(ctx, input.TenantID, labelNo)
	if err != nil {
		return nil, apperr.ErrNotFound("shipping label not found")
	}
	if label.WarehouseID != input.WarehouseID {
		return nil, apperr.ErrForbidden("warehouse mismatch")
	}
	shipment, err := uc.ShipmentRepo.FindByID(ctx, label.ShipmentID)
	if err != nil {
		return nil, apperr.ErrNotFound("shipment not found")
	}
	if shipment.TenantID != input.TenantID {
		return nil, apperr.ErrForbidden("tenant mismatch")
	}
	if shipment.WarehouseID != input.WarehouseID {
		return nil, apperr.ErrForbidden("warehouse mismatch")
	}
	return &LookupShippingLabelOutput{Label: label, Shipment: shipment}, nil
}
