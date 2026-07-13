// Package http contains WMS HTTP handlers and route registration.
package http

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/shared"
	task_domain "github.com/rifqyar/wms-backend/internal/task/domain"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/usecase"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/pagination"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
	"github.com/rifqyar/wms-backend/pkg/validator"
)

// Handler holds all WMS HTTP handlers.
type Handler struct {
	// Batch 1 — Inbound Foundation
	getInboundUC     *usecase.GetInboundUseCase
	getInboundByIDUC *usecase.GetInboundByIDUseCase
	createInboundUC  *usecase.CreateInboundUseCase
	updateInboundUC  *usecase.UpdateInboundUseCase
	releaseInboundUC *usecase.ReleaseInboundUseCase
	arriveInboundUC  *usecase.MarkInboundArrivedUseCase
	cancelInboundUC  *usecase.CancelInboundUseCase

	// Batch 3 — Execution
	startReceivingUC     *usecase.StartReceivingUseCase
	scanReceivingUC      *usecase.ScanReceivingUseCase
	confirmReceivingUC   *usecase.ConfirmReceivingUseCase
	listReceivingTasksUC *usecase.ListReceivingTasksUseCase
	// Batch 4 — QC
	startQCUC  *usecase.StartQCUseCase
	passQCUC   *usecase.PassQCUseCase
	failQCUC   *usecase.FailQCUseCase
	rejectQCUC *usecase.RejectQCUseCase

	generatePutawayUC  *usecase.GeneratePutawayUseCase
	startPutawayUC     *usecase.StartPutawayUseCase
	confirmPutawayUC   *usecase.ConfirmPutawayUseCase
	listPutawayTasksUC *usecase.ListPutawayTasksUseCase

	// Batch 2 — ASN & Dock Scheduling
	createASNUC     *usecase.CreateASNUseCase
	listASNUC       *usecase.ListASNUseCase
	createDockAptUC *usecase.CreateDockAppointmentUseCase
	listDockAptsUC  *usecase.ListDockAppointmentsUseCase
	listDocksUC     *usecase.ListDocksUseCase
	truckCheckinUC  *usecase.TruckCheckinUseCase
	truckArrivalUC  *usecase.TruckArrivalUseCase

	// Batch 9 — Cross-Docking
	evaluateCrossDockUC *usecase.EvaluateCrossDockUseCase
	executeCrossDockUC  *usecase.ExecuteCrossDockUseCase

	// Batch 10 — Putaway Exception Handling
	reportBinDeniedUC    *usecase.ReportBinDeniedUseCase
	recalculatePutawayUC *usecase.RecalculatePutawayUseCase
	getAlternativeBinsUC *usecase.GetAlternativeBinsUseCase

	// Batch 11 — VAS
	createVASOrderUC       *usecase.CreateVASOrderUseCase
	listVASOrdersUC        *usecase.ListVASOrdersUseCase
	startVASTaskUC         *usecase.StartVASTaskUseCase
	completeVASTaskUC      *usecase.CompleteVASTaskUseCase
	executeKittingUC       *usecase.ExecuteKittingUseCase
	getOutboundVASStatusUC *usecase.GetOutboundVASStatusUseCase
	waiveOutboundVASUC     *usecase.WaiveOutboundVASUseCase

	// Phase 12.1 — Dynamic Slotting & Congestion
	updateCongestionUC      *usecase.UpdateCongestionUseCase
	getCongestionUC         *usecase.GetCongestionUseCase
	upsertProductSlottingUC *usecase.UpsertProductSlottingUseCase

	// Phase 12.2 — Yard Management & Carrier Integration
	assignTrailerUC      *usecase.AssignTrailerUseCase
	moveTrailerToDockUC  *usecase.MoveTrailerToDockUseCase
	departTrailerUC      *usecase.DepartTrailerUseCase
	listTrailersUC       *usecase.ListTrailersUseCase
	createTransportUC    *usecase.CreateTransportUseCase
	updateTransportETAUC *usecase.UpdateTransportETAUseCase

	// Phase 12.3 — Advanced QC & Partial Pallet
	createQCRuleUC         *usecase.CreateQCRuleUseCase
	generateQCSampleUC     *usecase.GenerateQCSampleUseCase
	recordQCSampleResultUC *usecase.RecordQCSampleResultUseCase
	createHandlingUnitUC   *usecase.CreateHandlingUnitUseCase
	consolidatePalletsUC   *usecase.ConsolidatePalletsUseCase
	splitPalletUC          *usecase.SplitPalletUseCase
	lpnService             *usecase.LPNService

	// Outbound — Allocation
	evaluateAllocationUC   *usecase.EvaluateAllocationUseCase
	allocateUC             *usecase.AllocateUseCase
	releaseAllocationUC    *usecase.ReleaseAllocationUseCase
	getAllocationByOrderUC *usecase.GetAllocationByOrderUseCase
	listOutboundsUC        *usecase.ListOutboundsUseCase
	getOutboundByIDUC      *usecase.GetOutboundByIDUseCase
	upsertAllocationPrefUC *usecase.UpsertAllocationPreferenceUseCase
	listAllocationPrefsUC  *usecase.ListAllocationPreferencesUseCase

	// Outbound — Wave
	generateWaveUC *usecase.GenerateWaveUseCase
	listWavesUC    *usecase.ListWavesUseCase
	getWaveByIDUC  *usecase.GetWaveByIDUseCase
	planWaveUC     *usecase.PlanWaveUseCase
	releaseWaveUC  *usecase.ReleaseWaveUseCase
	cancelWaveUC   *usecase.CancelWaveUseCase

	// Outbound — Load Plan
	createLoadPlanUC  *usecase.CreateLoadPlanUseCase
	getLoadPlanByIDUC *usecase.GetLoadPlanByIDUseCase
	listLoadPlansUC   *usecase.ListLoadPlansUseCase

	// Outbound — Picking
	generatePickingUC                *usecase.GeneratePickingUseCase
	startPickingUC                   *usecase.StartPickingUseCase
	confirmPickLineUC                *usecase.ConfirmPickLineUseCase
	shortPickUC                      *usecase.ShortPickUseCase
	shortPickAlternativesUC          *usecase.GetShortPickAlternativesUseCase
	generateShortPickReplenishmentUC *usecase.GenerateShortPickReplenishmentUseCase
	cancelPickLineUC                 *usecase.CancelPickLineUseCase
	completePickingUC                *usecase.CompletePickingUseCase
	listPickingsUC                   *usecase.ListPickingsUseCase
	getPickingByIDUC                 *usecase.GetPickingByIDUseCase

	// Outbound — Replenishment
	generateReplenishmentUC       *usecase.GenerateReplenishmentUseCase
	evaluateReplenishmentUC       *usecase.EvaluateReplenishmentUseCase
	generateEngineReplenishmentUC *usecase.GenerateEngineReplenishmentUseCase
	startReplenishmentUC          *usecase.StartReplenishmentUseCase
	completeReplenishmentUC       *usecase.CompleteReplenishmentUseCase
	listReplenishmentsUC          *usecase.ListReplenishmentsUseCase

	// Outbound — Packing
	startPackingUC         *usecase.StartPackingUseCase
	confirmPackingDetailUC *usecase.ConfirmPackingDetailUseCase
	completePackingUC      *usecase.CompletePackingUseCase
	listPackingsUC         *usecase.ListPackingsUseCase
	getPackingByIDUC       *usecase.GetPackingByIDUseCase

	// Outbound — Shipment
	createShipmentUC        *usecase.CreateShipmentUseCase
	dispatchShipmentUC      *usecase.DispatchShipmentUseCase
	listShipmentsUC         *usecase.ListShipmentsUseCase
	getShipmentByIDUC       *usecase.GetShipmentByIDUseCase
	markShipmentInTransitUC *usecase.MarkShipmentInTransitUseCase
	confirmDeliveryUC       *usecase.ConfirmDeliveryUseCase
	failDeliveryUC          *usecase.FailDeliveryUseCase
	returnToWarehouseUC     *usecase.ReturnToWarehouseUseCase

	// Outbound — Workflow (Approvals, Exceptions, Labels)
	requestApprovalUC       *usecase.RequestApprovalUseCase
	approveOutboundUC       *usecase.ApproveOutboundUseCase
	rejectOutboundUC        *usecase.RejectOutboundUseCase
	listApprovalsUC         *usecase.ListApprovalsUseCase
	recordExceptionUC       *usecase.RecordExceptionUseCase
	resolveExceptionUC      *usecase.ResolveExceptionUseCase
	listExceptionsUC        *usecase.ListExceptionsUseCase
	generateShippingLabelUC *usecase.GenerateShippingLabelUseCase
	getShippingLabelsUC     *usecase.GetShippingLabelsUseCase
	lookupShippingLabelUC   *usecase.LookupShippingLabelUseCase
	publicPODUC             *usecase.PublicPODUseCase
}

// NewHandler creates a new WMS Handler.
func NewHandler(
	getUC *usecase.GetInboundUseCase,
	getByIDUC *usecase.GetInboundByIDUseCase,
	createUC *usecase.CreateInboundUseCase,
	updateUC *usecase.UpdateInboundUseCase,
	releaseUC *usecase.ReleaseInboundUseCase,
	arriveUC *usecase.MarkInboundArrivedUseCase,
	cancelUC *usecase.CancelInboundUseCase,
	startReceivingUC *usecase.StartReceivingUseCase,
	scanReceivingUC *usecase.ScanReceivingUseCase,
	confirmReceivingUC *usecase.ConfirmReceivingUseCase,
	listReceivingTasksUC *usecase.ListReceivingTasksUseCase,
	startQCUC *usecase.StartQCUseCase,
	passQCUC *usecase.PassQCUseCase,
	failQCUC *usecase.FailQCUseCase,
	rejectQCUC *usecase.RejectQCUseCase,
	generatePutawayUC *usecase.GeneratePutawayUseCase,
	startPutawayUC *usecase.StartPutawayUseCase,
	confirmPutawayUC *usecase.ConfirmPutawayUseCase,
	listPutawayTasksUC *usecase.ListPutawayTasksUseCase,
	createASNUC *usecase.CreateASNUseCase,
	listASNUC *usecase.ListASNUseCase,
	createDockAptUC *usecase.CreateDockAppointmentUseCase,
	listDockAptsUC *usecase.ListDockAppointmentsUseCase,
	listDocksUC *usecase.ListDocksUseCase,
	truckCheckinUC *usecase.TruckCheckinUseCase,
	truckArrivalUC *usecase.TruckArrivalUseCase,
	evaluateCrossDockUC *usecase.EvaluateCrossDockUseCase,
	executeCrossDockUC *usecase.ExecuteCrossDockUseCase,
	reportBinDeniedUC *usecase.ReportBinDeniedUseCase,
	recalculatePutawayUC *usecase.RecalculatePutawayUseCase,
	getAlternativeBinsUC *usecase.GetAlternativeBinsUseCase,
	createVASOrderUC *usecase.CreateVASOrderUseCase,
	listVASOrdersUC *usecase.ListVASOrdersUseCase,
	startVASTaskUC *usecase.StartVASTaskUseCase,
	completeVASTaskUC *usecase.CompleteVASTaskUseCase,
	executeKittingUC *usecase.ExecuteKittingUseCase,
	getOutboundVASStatusUC *usecase.GetOutboundVASStatusUseCase,
	waiveOutboundVASUC *usecase.WaiveOutboundVASUseCase,
	updateCongestionUC *usecase.UpdateCongestionUseCase,
	getCongestionUC *usecase.GetCongestionUseCase,
	upsertProductSlottingUC *usecase.UpsertProductSlottingUseCase,
	assignTrailerUC *usecase.AssignTrailerUseCase,
	moveTrailerToDockUC *usecase.MoveTrailerToDockUseCase,
	departTrailerUC *usecase.DepartTrailerUseCase,
	listTrailersUC *usecase.ListTrailersUseCase,
	createTransportUC *usecase.CreateTransportUseCase,
	updateTransportETAUC *usecase.UpdateTransportETAUseCase,
	createQCRuleUC *usecase.CreateQCRuleUseCase,
	generateQCSampleUC *usecase.GenerateQCSampleUseCase,
	recordQCSampleResultUC *usecase.RecordQCSampleResultUseCase,
	createHandlingUnitUC *usecase.CreateHandlingUnitUseCase,
	consolidatePalletsUC *usecase.ConsolidatePalletsUseCase,
	splitPalletUC *usecase.SplitPalletUseCase,
	lpnService *usecase.LPNService,
	evaluateAllocationUC *usecase.EvaluateAllocationUseCase,
	allocateUC *usecase.AllocateUseCase,
	releaseAllocationUC *usecase.ReleaseAllocationUseCase,
	getAllocationByOrderUC *usecase.GetAllocationByOrderUseCase,
	listOutboundsUC *usecase.ListOutboundsUseCase,
	getOutboundByIDUC *usecase.GetOutboundByIDUseCase,
	upsertAllocationPrefUC *usecase.UpsertAllocationPreferenceUseCase,
	listAllocationPrefsUC *usecase.ListAllocationPreferencesUseCase,
	generateWaveUC *usecase.GenerateWaveUseCase,
	listWavesUC *usecase.ListWavesUseCase,
	getWaveByIDUC *usecase.GetWaveByIDUseCase,
	planWaveUC *usecase.PlanWaveUseCase,
	releaseWaveUC *usecase.ReleaseWaveUseCase,
	cancelWaveUC *usecase.CancelWaveUseCase,
	createLoadPlanUC *usecase.CreateLoadPlanUseCase,
	getLoadPlanByIDUC *usecase.GetLoadPlanByIDUseCase,
	listLoadPlansUC *usecase.ListLoadPlansUseCase,
	generatePickingUC *usecase.GeneratePickingUseCase,
	startPickingUC *usecase.StartPickingUseCase,
	confirmPickLineUC *usecase.ConfirmPickLineUseCase,
	shortPickUC *usecase.ShortPickUseCase,
	shortPickAlternativesUC *usecase.GetShortPickAlternativesUseCase,
	generateShortPickReplenishmentUC *usecase.GenerateShortPickReplenishmentUseCase,
	cancelPickLineUC *usecase.CancelPickLineUseCase,
	completePickingUC *usecase.CompletePickingUseCase,
	listPickingsUC *usecase.ListPickingsUseCase,
	getPickingByIDUC *usecase.GetPickingByIDUseCase,
	generateReplenishmentUC *usecase.GenerateReplenishmentUseCase,
	evaluateReplenishmentUC *usecase.EvaluateReplenishmentUseCase,
	generateEngineReplenishmentUC *usecase.GenerateEngineReplenishmentUseCase,
	startReplenishmentUC *usecase.StartReplenishmentUseCase,
	completeReplenishmentUC *usecase.CompleteReplenishmentUseCase,
	listReplenishmentsUC *usecase.ListReplenishmentsUseCase,
	startPackingUC *usecase.StartPackingUseCase,
	confirmPackingDetailUC *usecase.ConfirmPackingDetailUseCase,
	completePackingUC *usecase.CompletePackingUseCase,
	listPackingsUC *usecase.ListPackingsUseCase,
	getPackingByIDUC *usecase.GetPackingByIDUseCase,
	createShipmentUC *usecase.CreateShipmentUseCase,
	dispatchShipmentUC *usecase.DispatchShipmentUseCase,
	listShipmentsUC *usecase.ListShipmentsUseCase,
	getShipmentByIDUC *usecase.GetShipmentByIDUseCase,
	markShipmentInTransitUC *usecase.MarkShipmentInTransitUseCase,
	confirmDeliveryUC *usecase.ConfirmDeliveryUseCase,
	failDeliveryUC *usecase.FailDeliveryUseCase,
	returnToWarehouseUC *usecase.ReturnToWarehouseUseCase,
	requestApprovalUC *usecase.RequestApprovalUseCase,
	approveOutboundUC *usecase.ApproveOutboundUseCase,
	rejectOutboundUC *usecase.RejectOutboundUseCase,
	listApprovalsUC *usecase.ListApprovalsUseCase,
	recordExceptionUC *usecase.RecordExceptionUseCase,
	resolveExceptionUC *usecase.ResolveExceptionUseCase,
	listExceptionsUC *usecase.ListExceptionsUseCase,
	generateShippingLabelUC *usecase.GenerateShippingLabelUseCase,
	getShippingLabelsUC *usecase.GetShippingLabelsUseCase,
	lookupShippingLabelUC *usecase.LookupShippingLabelUseCase,
	publicPODUC *usecase.PublicPODUseCase,
) *Handler {
	return &Handler{
		getInboundUC:                     getUC,
		getInboundByIDUC:                 getByIDUC,
		createInboundUC:                  createUC,
		updateInboundUC:                  updateUC,
		releaseInboundUC:                 releaseUC,
		arriveInboundUC:                  arriveUC,
		cancelInboundUC:                  cancelUC,
		startReceivingUC:                 startReceivingUC,
		scanReceivingUC:                  scanReceivingUC,
		confirmReceivingUC:               confirmReceivingUC,
		listReceivingTasksUC:             listReceivingTasksUC,
		startQCUC:                        startQCUC,
		passQCUC:                         passQCUC,
		failQCUC:                         failQCUC,
		rejectQCUC:                       rejectQCUC,
		generatePutawayUC:                generatePutawayUC,
		startPutawayUC:                   startPutawayUC,
		confirmPutawayUC:                 confirmPutawayUC,
		listPutawayTasksUC:               listPutawayTasksUC,
		createASNUC:                      createASNUC,
		listASNUC:                        listASNUC,
		createDockAptUC:                  createDockAptUC,
		listDockAptsUC:                   listDockAptsUC,
		listDocksUC:                      listDocksUC,
		truckCheckinUC:                   truckCheckinUC,
		truckArrivalUC:                   truckArrivalUC,
		evaluateCrossDockUC:              evaluateCrossDockUC,
		executeCrossDockUC:               executeCrossDockUC,
		reportBinDeniedUC:                reportBinDeniedUC,
		recalculatePutawayUC:             recalculatePutawayUC,
		getAlternativeBinsUC:             getAlternativeBinsUC,
		createVASOrderUC:                 createVASOrderUC,
		listVASOrdersUC:                  listVASOrdersUC,
		startVASTaskUC:                   startVASTaskUC,
		completeVASTaskUC:                completeVASTaskUC,
		executeKittingUC:                 executeKittingUC,
		getOutboundVASStatusUC:           getOutboundVASStatusUC,
		waiveOutboundVASUC:               waiveOutboundVASUC,
		updateCongestionUC:               updateCongestionUC,
		getCongestionUC:                  getCongestionUC,
		upsertProductSlottingUC:          upsertProductSlottingUC,
		assignTrailerUC:                  assignTrailerUC,
		moveTrailerToDockUC:              moveTrailerToDockUC,
		departTrailerUC:                  departTrailerUC,
		listTrailersUC:                   listTrailersUC,
		createTransportUC:                createTransportUC,
		updateTransportETAUC:             updateTransportETAUC,
		createQCRuleUC:                   createQCRuleUC,
		generateQCSampleUC:               generateQCSampleUC,
		recordQCSampleResultUC:           recordQCSampleResultUC,
		createHandlingUnitUC:             createHandlingUnitUC,
		consolidatePalletsUC:             consolidatePalletsUC,
		splitPalletUC:                    splitPalletUC,
		lpnService:                       lpnService,
		evaluateAllocationUC:             evaluateAllocationUC,
		allocateUC:                       allocateUC,
		releaseAllocationUC:              releaseAllocationUC,
		getAllocationByOrderUC:           getAllocationByOrderUC,
		listOutboundsUC:                  listOutboundsUC,
		getOutboundByIDUC:                getOutboundByIDUC,
		upsertAllocationPrefUC:           upsertAllocationPrefUC,
		listAllocationPrefsUC:            listAllocationPrefsUC,
		generateWaveUC:                   generateWaveUC,
		listWavesUC:                      listWavesUC,
		getWaveByIDUC:                    getWaveByIDUC,
		planWaveUC:                       planWaveUC,
		releaseWaveUC:                    releaseWaveUC,
		cancelWaveUC:                     cancelWaveUC,
		createLoadPlanUC:                 createLoadPlanUC,
		getLoadPlanByIDUC:                getLoadPlanByIDUC,
		listLoadPlansUC:                  listLoadPlansUC,
		generatePickingUC:                generatePickingUC,
		startPickingUC:                   startPickingUC,
		confirmPickLineUC:                confirmPickLineUC,
		shortPickUC:                      shortPickUC,
		shortPickAlternativesUC:          shortPickAlternativesUC,
		generateShortPickReplenishmentUC: generateShortPickReplenishmentUC,
		cancelPickLineUC:                 cancelPickLineUC,
		completePickingUC:                completePickingUC,
		listPickingsUC:                   listPickingsUC,
		getPickingByIDUC:                 getPickingByIDUC,
		generateReplenishmentUC:          generateReplenishmentUC,
		evaluateReplenishmentUC:          evaluateReplenishmentUC,
		generateEngineReplenishmentUC:    generateEngineReplenishmentUC,
		startReplenishmentUC:             startReplenishmentUC,
		completeReplenishmentUC:          completeReplenishmentUC,
		listReplenishmentsUC:             listReplenishmentsUC,
		startPackingUC:                   startPackingUC,
		confirmPackingDetailUC:           confirmPackingDetailUC,
		completePackingUC:                completePackingUC,
		listPackingsUC:                   listPackingsUC,
		getPackingByIDUC:                 getPackingByIDUC,
		createShipmentUC:                 createShipmentUC,
		dispatchShipmentUC:               dispatchShipmentUC,
		listShipmentsUC:                  listShipmentsUC,
		getShipmentByIDUC:                getShipmentByIDUC,
		markShipmentInTransitUC:          markShipmentInTransitUC,
		confirmDeliveryUC:                confirmDeliveryUC,
		failDeliveryUC:                   failDeliveryUC,
		returnToWarehouseUC:              returnToWarehouseUC,
		requestApprovalUC:                requestApprovalUC,
		approveOutboundUC:                approveOutboundUC,
		rejectOutboundUC:                 rejectOutboundUC,
		listApprovalsUC:                  listApprovalsUC,
		recordExceptionUC:                recordExceptionUC,
		resolveExceptionUC:               resolveExceptionUC,
		listExceptionsUC:                 listExceptionsUC,
		generateShippingLabelUC:          generateShippingLabelUC,
		getShippingLabelsUC:              getShippingLabelsUC,
		lookupShippingLabelUC:            lookupShippingLabelUC,
		publicPODUC:                      publicPODUC,
	}
}

// ---- Inbound Response DTO ------------------------------------------------

// InboundDetailResponse is the API response shape for an inbound detail line.
type InboundDetailResponse struct {
	ID          uuid.UUID  `json:"id"`
	LineNo      int        `json:"line_no"`
	ProductID   uuid.UUID  `json:"product_id"`
	ExpectedQty float64    `json:"expected_qty"`
	ReceivedQty float64    `json:"received_qty"`
	Variance    float64    `json:"variance"`
	BatchNo     string     `json:"batch_no,omitempty"`
	SerialNo    string     `json:"serial_no,omitempty"`
	ExpiryDate  *time.Time `json:"expiry_date,omitempty"`
}

// InboundResponse is the API response shape for an inbound header.
type InboundResponse struct {
	ID              uuid.UUID               `json:"id"`
	TenantID        uuid.UUID               `json:"tenant_id"`
	WarehouseID     uuid.UUID               `json:"warehouse_id"`
	InboundNo       string                  `json:"inbound_no"`
	InboundType     int16                   `json:"inbound_type"`
	InboundStatus   int16                   `json:"inbound_status"`
	StatusName      string                  `json:"status_name"`
	SupplierID      *uuid.UUID              `json:"supplier_id,omitempty"`
	PurchaseOrderID *uuid.UUID              `json:"purchase_order_id,omitempty"`
	ReturnOrderID   *uuid.UUID              `json:"return_order_id,omitempty"`
	ArrivalDate     *time.Time              `json:"arrival_date,omitempty"`
	CreatedBy       *uuid.UUID              `json:"created_by,omitempty"`
	CreatedAt       time.Time               `json:"created_at"`
	Details         []InboundDetailResponse `json:"details,omitempty"`
}

func toInboundResponse(h *domain.InboundHeader) InboundResponse {
	resp := InboundResponse{
		ID:              h.ID,
		TenantID:        h.TenantID,
		WarehouseID:     h.WarehouseID,
		InboundNo:       h.InboundNo,
		InboundType:     int16(h.InboundType),
		InboundStatus:   int16(h.InboundStatus),
		StatusName:      h.InboundStatus.String(),
		SupplierID:      h.SupplierID,
		PurchaseOrderID: h.PurchaseOrderID,
		ReturnOrderID:   h.ReturnOrderID,
		ArrivalDate:     h.ArrivalDate,
		CreatedBy:       h.CreatedBy,
		CreatedAt:       h.CreatedAt,
	}

	if len(h.Details) > 0 {
		resp.Details = make([]InboundDetailResponse, len(h.Details))
		for i, d := range h.Details {
			resp.Details[i] = InboundDetailResponse{
				ID:          d.ID,
				LineNo:      d.LineNo,
				ProductID:   d.ProductID,
				ExpectedQty: d.ExpectedQty,
				ReceivedQty: d.ReceivedQty,
				Variance:    d.Variance(),
				BatchNo:     d.BatchNo,
				SerialNo:    d.SerialNo,
				ExpiryDate:  d.ExpiryDate,
			}
		}
	}

	return resp
}

func toInboundListResponse(inbounds []*domain.InboundHeader) []InboundResponse {
	result := make([]InboundResponse, len(inbounds))
	for i, h := range inbounds {
		result[i] = toInboundResponse(h)
	}
	return result
}

type TaskResponse struct {
	ID                 uuid.UUID       `json:"id"`
	TenantID           uuid.UUID       `json:"tenant_id"`
	WarehouseID        uuid.UUID       `json:"warehouse_id"`
	TaskType           int16           `json:"task_type"`
	TaskStatus         int16           `json:"task_status"`
	PriorityLevel      int16           `json:"priority_level"`
	DynamicPriority    float64         `json:"dynamic_priority"`
	SourceDocumentType *int16          `json:"source_document_type,omitempty"`
	SourceDocumentID   *uuid.UUID      `json:"source_document_id,omitempty"`
	SourceBinID        *uuid.UUID      `json:"source_bin_id,omitempty"`
	TargetBinID        *uuid.UUID      `json:"target_bin_id,omitempty"`
	AssignedUserID     *uuid.UUID      `json:"assigned_user_id,omitempty"`
	StartedAt          *time.Time      `json:"started_at,omitempty"`
	CompletedAt        *time.Time      `json:"completed_at,omitempty"`
	ExtensionData      json.RawMessage `json:"extension_data,omitempty"`
	CreatedAt          time.Time       `json:"created_at"`
}

func toTaskResponse(t task_domain.Task) TaskResponse {
	return TaskResponse{
		ID:                 t.ID,
		TenantID:           t.TenantID,
		WarehouseID:        t.WarehouseID,
		TaskType:           int16(t.TaskType),
		TaskStatus:         int16(t.TaskStatus),
		PriorityLevel:      t.PriorityLevel,
		DynamicPriority:    t.DynamicPriority,
		SourceDocumentType: t.SourceDocumentType,
		SourceDocumentID:   t.SourceDocumentID,
		SourceBinID:        t.SourceBinID,
		TargetBinID:        t.TargetBinID,
		AssignedUserID:     t.AssignedUserID,
		StartedAt:          t.StartedAt,
		CompletedAt:        t.CompletedAt,
		ExtensionData:      json.RawMessage(t.ExtensionData),
		CreatedAt:          t.CreatedAt,
	}
}

func toTaskListResponse(tasks []task_domain.Task) []TaskResponse {
	result := make([]TaskResponse, len(tasks))
	for i, t := range tasks {
		result[i] = toTaskResponse(t)
	}
	return result
}

func toTaskPointerListResponse(tasks []*task_domain.Task) []TaskResponse {
	result := make([]TaskResponse, 0, len(tasks))
	for _, t := range tasks {
		if t != nil {
			result = append(result, toTaskResponse(*t))
		}
	}
	return result
}

// ---- List Inbounds (GET /api/v1/wms/inbounds) ----------------------------

// GetInbounds handles GET /api/v1/wms/inbounds
// @Summary      List Inbounds
// @Description  Get a paginated list of inbound shipments.
// @Tags         WMS-Inbound
// @Accept       json
// @Produce      json
// @Param        status  query     int  false  "Inbound Status"
// @Param        page    query     int  false  "Page"
// @Param        limit   query     int  false  "Limit"
// @Success      200     {object}  response.Envelope
// @Security     BearerAuth
// @Router       /api/v1/wms/inbounds [get]
func (h *Handler) GetInbounds(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)

	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	var statusPtr *domain.InboundStatus
	if s := c.Query("status"); s != "" {
		if parsed, err := strconv.Atoi(s); err == nil {
			status := domain.InboundStatus(parsed)
			statusPtr = &status
		}
	}

	out, err := h.getInboundUC.Execute(ctx, usecase.GetInboundInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		Limit:       page.Limit,
		Offset:      page.Offset(),
		Status:      statusPtr,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "inbound shipments retrieved", toInboundListResponse(out.Inbounds), pagination.NewMeta(page, out.Total))
}

// ---- Get Inbound By ID (GET /api/v1/wms/inbounds/:id) --------------------

// GetInboundByID handles GET /api/v1/wms/inbounds/:id
// @Summary      Get Inbound Detail
// @Description  Get a single inbound shipment with all detail lines.
// @Tags         WMS-Inbound
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Inbound ID"
// @Success      200  {object}  response.Envelope
// @Security     BearerAuth
// @Router       /api/v1/wms/inbounds/{id} [get]
func (h *Handler) GetInboundByID(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	inboundID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	out, err := h.getInboundByIDUC.Execute(ctx, usecase.GetInboundByIDInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		InboundID:   inboundID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "inbound shipment retrieved", toInboundResponse(out.Inbound))
}

// ---- Create Inbound (POST /api/v1/wms/inbounds) --------------------------

// CreateInboundLineRequest represents a single inbound line in a create request.
type CreateInboundLineRequest struct {
	ProductID   string  `json:"product_id"   validate:"required,uuid"`
	ExpectedQty float64 `json:"expected_qty" validate:"required,positive_qty"`
	BatchNo     string  `json:"batch_no"     validate:"omitempty,lot_serial"`
	SerialNo    string  `json:"serial_no"    validate:"omitempty,lot_serial"`
}

// CreateInboundRequest is the POST /wms/inbounds request body.
type CreateInboundRequest struct {
	WarehouseID     uuid.UUID                  `json:"warehouse_id"       validate:"omitempty,uuid"`
	InboundType     int                        `json:"inbound_type"       validate:"required"`
	SupplierID      *string                    `json:"supplier_id"        validate:"omitempty,uuid"`
	PurchaseOrderID *string                    `json:"purchase_order_id"  validate:"omitempty,uuid"`
	ReturnOrderID   *string                    `json:"return_order_id"    validate:"omitempty,uuid"`
	ExpectedDate    *time.Time                 `json:"expected_date"`
	DockDoorID      *string                    `json:"dock_door_id"       validate:"omitempty,uuid"`
	Lines           []CreateInboundLineRequest `json:"lines"              validate:"required,min=1,dive"`
}

// CreateInbound handles POST /api/v1/wms/inbounds
// @Summary      Create Inbound
// @Description  Creates a new inbound shipment in DRAFT status.
// @Tags         WMS-Inbound
// @Accept       json
// @Produce      json
// @Param        body  body      CreateInboundRequest  true  "Inbound creation data"
// @Success      201   {object}  response.Envelope
// @Security     BearerAuth
// @Router       /api/v1/wms/inbounds [post]
func (h *Handler) CreateInbound(c *gin.Context) {
	var req CreateInboundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(err)
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))
	if warehouseID == uuid.Nil {
		warehouseID = req.WarehouseID
	}
	if warehouseID == uuid.Nil {
		response.Error(c, apperr.ErrBadRequest("warehouse context is required"))
		return
	}

	lines := make([]usecase.CreateInboundLineInput, len(req.Lines))
	for i, l := range req.Lines {
		prodUUID, _ := uuid.Parse(l.ProductID)
		lines[i] = usecase.CreateInboundLineInput{
			ProductID:   prodUUID,
			ExpectedQty: l.ExpectedQty,
			BatchNo:     l.BatchNo,
			SerialNo:    l.SerialNo,
		}
	}

	var suppPtr, poPtr, roPtr, dockPtr *uuid.UUID
	if req.SupplierID != nil {
		if id, err := uuid.Parse(*req.SupplierID); err == nil {
			suppPtr = &id
		}
	}
	if req.PurchaseOrderID != nil {
		if id, err := uuid.Parse(*req.PurchaseOrderID); err == nil {
			poPtr = &id
		}
	}
	if req.ReturnOrderID != nil {
		if id, err := uuid.Parse(*req.ReturnOrderID); err == nil {
			roPtr = &id
		}
	}
	if req.DockDoorID != nil {
		if id, err := uuid.Parse(*req.DockDoorID); err == nil {
			dockPtr = &id
		}
	}

	out, err := h.createInboundUC.Execute(ctx, usecase.CreateInboundInput{
		TenantID:        tenantID,
		WarehouseID:     warehouseID,
		InboundType:     req.InboundType,
		SupplierID:      suppPtr,
		PurchaseOrderID: poPtr,
		ReturnOrderID:   roPtr,
		ExpectedDate:    req.ExpectedDate,
		DockDoorID:      dockPtr,
		Lines:           lines,
		CreatedBy:       &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "inbound shipment created", gin.H{
		"inbound_id": out.InboundID,
		"inbound_no": out.InboundNo,
	})
}

// ---- Update Inbound (PUT /api/v1/wms/inbounds/:id) -----------------------

// UpdateInboundLineRequest represents a line update.
type UpdateInboundLineRequest struct {
	ProductID   string  `json:"product_id"   validate:"required,uuid"`
	ExpectedQty float64 `json:"expected_qty" validate:"required,positive_qty"`
	BatchNo     string  `json:"batch_no"     validate:"omitempty,lot_serial"`
	SerialNo    string  `json:"serial_no"    validate:"omitempty,lot_serial"`
}

// UpdateInboundRequest is the PUT /wms/inbounds/:id request body.
type UpdateInboundRequest struct {
	InboundType     *int                       `json:"inbound_type"      validate:"omitempty"`
	SupplierID      *string                    `json:"supplier_id"       validate:"omitempty,uuid"`
	PurchaseOrderID *string                    `json:"purchase_order_id" validate:"omitempty,uuid"`
	ReturnOrderID   *string                    `json:"return_order_id"   validate:"omitempty,uuid"`
	Lines           []UpdateInboundLineRequest `json:"lines"             validate:"omitempty,min=1,dive"`
}

// UpdateInbound handles PUT /api/v1/wms/inbounds/:id
// @Summary      Update Inbound
// @Description  Updates an inbound shipment (only in DRAFT or OPEN status).
// @Tags         WMS-Inbound
// @Accept       json
// @Produce      json
// @Param        id    path      string               true  "Inbound ID"
// @Param        body  body      UpdateInboundRequest  true  "Inbound update data"
// @Success      200   {object}  response.Envelope
// @Security     BearerAuth
// @Router       /api/v1/wms/inbounds/{id} [put]
func (h *Handler) UpdateInbound(c *gin.Context) {
	inboundID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	var req UpdateInboundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	// Map line requests
	var lines []usecase.UpdateInboundLineInput
	for _, l := range req.Lines {
		prodUUID, _ := uuid.Parse(l.ProductID)
		lines = append(lines, usecase.UpdateInboundLineInput{
			ProductID:   prodUUID,
			ExpectedQty: l.ExpectedQty,
			BatchNo:     l.BatchNo,
			SerialNo:    l.SerialNo,
		})
	}

	out, err := h.updateInboundUC.Execute(ctx, usecase.UpdateInboundInput{
		TenantID:        tenantID,
		WarehouseID:     warehouseID,
		InboundID:       inboundID,
		InboundType:     req.InboundType,
		SupplierID:      req.SupplierID,
		PurchaseOrderID: req.PurchaseOrderID,
		ReturnOrderID:   req.ReturnOrderID,
		Lines:           lines,
		UpdatedBy:       &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "inbound shipment updated", toInboundResponse(out.Inbound))
}

// ---- Release Inbound (POST /api/v1/wms/inbounds/:id/release) -------------

// ReleaseInbound handles POST /api/v1/wms/inbounds/:id/release
// @Summary      Release Inbound
// @Description  Transitions an inbound from DRAFT to OPEN status.
// @Tags         WMS-Inbound
// @Accept       json
// @Produce      json
// @Param        id  path      string  true  "Inbound ID"
// @Success      200 {object}  response.Envelope
// @Security     BearerAuth
// @Router       /api/v1/wms/inbounds/{id}/release [post]
func (h *Handler) ReleaseInbound(c *gin.Context) {
	inboundID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	out, err := h.releaseInboundUC.Execute(ctx, usecase.ReleaseInboundInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		InboundID:   inboundID,
		ReleasedBy:  &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "inbound shipment released", gin.H{
		"inbound_id": out.InboundID,
		"status":     out.Status,
	})
}

// ---- Mark Inbound Arrived (POST /api/v1/wms/inbounds/:id/arrive) ----------

func (h *Handler) MarkInboundArrived(c *gin.Context) {
	inboundID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	if err := h.arriveInboundUC.Execute(ctx, usecase.MarkInboundArrivedInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		InboundID:   inboundID,
		ArrivedBy:   &userID,
	}); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "inbound shipment marked arrived", gin.H{
		"inbound_id": inboundID,
		"status":     domain.InboundStatusArrived.String(),
	})
}

// ---- Cancel Inbound (POST /api/v1/wms/inbounds/:id/cancel) ---------------

// CancelInboundRequest is the POST /wms/inbounds/:id/cancel request body.
type CancelInboundRequest struct {
	Reason string `json:"reason" validate:"required"`
}

// CancelInbound handles POST /api/v1/wms/inbounds/:id/cancel
// @Summary      Cancel Inbound
// @Description  Cancels an inbound shipment if no goods have been received.
// @Tags         WMS-Inbound
// @Accept       json
// @Produce      json
// @Param        id    path      string               true  "Inbound ID"
// @Param        body  body      CancelInboundRequest  true  "Cancellation data"
// @Success      200   {object}  response.Envelope
// @Security     BearerAuth
// @Router       /api/v1/wms/inbounds/{id}/cancel [post]
func (h *Handler) CancelInbound(c *gin.Context) {
	inboundID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	var req CancelInboundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	out, err := h.cancelInboundUC.Execute(ctx, usecase.CancelInboundInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		InboundID:   inboundID,
		Reason:      req.Reason,
		CancelledBy: &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "inbound shipment cancelled", gin.H{
		"inbound_id": out.InboundID,
		"status":     out.Status,
	})
}

// ---- Route Registration --------------------------------------------------

// RegisterRoutes attaches WMS routes to the router group.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtMw gin.HandlerFunc) {
	publicPOD := rg.Group("/public/pod")
	{
		publicPOD.GET("/:token", h.GetPublicPOD)
		publicPOD.POST("/:token", h.SubmitPublicPOD)
	}

	wms := rg.Group("/wms")
	wms.Use(jwtMw, middleware.TenantScope())
	{
		// ---- Inbound CRUD (new /inbounds endpoints) ----
		inbounds := wms.Group("/inbounds")
		{
			inbounds.POST("",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionCreate)),
				h.CreateInbound,
			)
			inbounds.GET("",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionRead)),
				h.GetInbounds,
			)
			inbounds.GET("/:id",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionRead)),
				h.GetInboundByID,
			)
			inbounds.PUT("/:id",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionUpdate)),
				h.UpdateInbound,
			)
			inbounds.POST("/:id/release",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.ReleaseInbound,
			)
			inbounds.POST("/:id/arrive",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.MarkInboundArrived,
			)
			inbounds.POST("/:id/cancel",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.CancelInbound,
			)
			inbounds.POST("/:id/asn",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionCreate)),
				h.CreateASN,
			)

			// Batch 3 — Scanner Execution
			inbounds.POST("/:id/receive",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.StartReceiving,
			)
			inbounds.POST("/:id/receive/scan",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.ScanReceiving,
			)
			inbounds.POST("/:id/receive/confirm",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.ConfirmReceiving,
			)
			inbounds.GET("/:id/receiving-tasks",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionRead)),
				h.ListReceivingTasks,
			)

			// ---- QC Flow ----
			inbounds.POST("/:id/qc/start",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.StartQC,
			)
			inbounds.POST("/:id/qc/pass",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.PassQC,
			)
			inbounds.POST("/:id/qc/fail",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.FailQC,
			)
			inbounds.POST("/:id/reject",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.RejectQC,
			)

			// ---- Putaway Entry ----
			inbounds.POST("/:id/putaway/generate",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.GeneratePutaway,
			)

			// ---- Cross-Dock Entry ----
			inbounds.POST("/:id/crossdock/evaluate",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.EvaluateCrossDock,
			)
		}

		// ---- Cross-Dock Execution ----
		crossdock := wms.Group("/crossdock")
		{
			crossdock.POST("/tasks/:id/execute",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.ExecuteCrossDock,
			)
		}

		// ---- Putaway Execution ----
		putaway := wms.Group("/putaway")
		{
			putaway.POST("/tasks/:id/start",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.StartPutawayTask,
			)
			putaway.POST("/tasks/:id/confirm",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.ConfirmPutawayTask,
			)
			putaway.GET("/tasks",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionRead)),
				h.ListPutawayTasks,
			)

			// ---- Putaway Exceptions ----
			putaway.POST("/tasks/:id/bin-denied",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.BinDenied,
			)
			putaway.POST("/tasks/:id/recalculate",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.RecalculatePutaway,
			)
			putaway.GET("/tasks/:id/alternatives",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionRead)),
				h.GetAlternativeBins,
			)
		}

		// ---- VAS ----
		vas := wms.Group("/vas")
		{
			vas.GET("/orders",
				middleware.RequirePermission(rbac.PermissionOutboundView),
				h.ListVASOrders,
			)
			vas.POST("/orders",
				middleware.RequirePermission(rbac.PermissionOutboundVAS),
				h.CreateVASOrder,
			)
			vas.POST("/tasks/:id/start",
				middleware.RequirePermission(rbac.PermissionOutboundVAS),
				h.StartVASTask,
			)
			vas.POST("/tasks/:id/complete",
				middleware.RequirePermission(rbac.PermissionOutboundVAS),
				h.CompleteVASTask,
			)
			vas.POST("/kitting/execute",
				middleware.RequirePermission(rbac.PermissionOutboundVAS),
				h.ExecuteKitting,
			)
		}

		// ---- Dynamic Slotting & Congestion ----
		slotting := wms.Group("/slotting")
		{
			slotting.POST("/congestion",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.UpdateCongestion,
			)
			slotting.GET("/congestion",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionRead)),
				h.GetCongestion,
			)
			slotting.POST("/product-attributes",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionCreate)),
				h.UpsertProductSlotting,
			)
		}

		// ---- Dock Appointments ----
		dock := wms.Group("/dock")
		{
			dock.GET("/docks",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionRead)),
				h.ListDocks,
			)
			dock.POST("/appointments",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionCreate)),
				h.CreateDockAppointment,
			)
			dock.GET("/appointments",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionRead)),
				h.ListDockAppointments,
			)
		}

		asn := wms.Group("/asn")
		{
			asn.GET("",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionRead)),
				h.ListASNs,
			)
		}

		// ---- Truck Operations ----
		truck := wms.Group("/truck")
		{
			truck.POST("/checkin",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionCreate)),
				h.TruckCheckin,
			)
			truck.POST("/arrival",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.TruckArrival,
			)
		}

		// ---- Yard Management ----
		yard := wms.Group("/yard")
		{
			yard.POST("/trailers/assign",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.AssignTrailer,
			)
			yard.POST("/trailers/:id/dock",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.MoveTrailerToDock,
			)
			yard.POST("/trailers/:id/depart",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.DepartTrailer,
			)
			yard.GET("/trailers",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionRead)),
				h.ListTrailers,
			)
		}

		// ---- Carrier / Transport Integration ----
		transports := wms.Group("/transports")
		{
			transports.POST("",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionCreate)),
				h.CreateTransport,
			)
			transports.POST("/eta",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.UpdateTransportETA,
			)
		}

		// ---- Advanced QC Sampling ----
		qc := wms.Group("/qc")
		{
			qc.POST("/rules",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionCreate)),
				h.CreateQCRule,
			)
			qc.POST("/samples/generate",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.GenerateQCSample,
			)
			qc.POST("/samples/:id/result",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.RecordQCSampleResult,
			)
		}

		// ---- Pallet / Handling Unit Management ----
		pallets := wms.Group("/pallets")
		{
			pallets.POST("",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionCreate)),
				h.CreateHandlingUnit,
			)
			pallets.POST("/consolidate",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.ConsolidatePallets,
			)
			pallets.POST("/:id/split",
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)),
				h.SplitPallet,
			)
		}

		// ---- Legacy inbound routes (backward compatibility) ----
		wms.GET("/inbound",
			middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionRead)),
			h.GetInbounds,
		)
		wms.POST("/inbound",
			middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionCreate)),
			h.CreateInbound,
		)

		// ---- Outbound — Allocation & Listing ----
		outbounds := wms.Group("/outbounds")
		{
			outbounds.GET("",
				middleware.RequirePermission(rbac.PermissionOutboundView),
				h.ListOutbounds,
			)
			outbounds.POST("/preferences",
				middleware.RequirePermission(rbac.PermissionOutboundAllocate),
				h.UpsertAllocationPreference,
			)
			outbounds.GET("/preferences",
				middleware.RequirePermission(rbac.PermissionOutboundAllocate),
				h.ListAllocationPreferences,
			)
			outbounds.GET("/:id",
				middleware.RequirePermission(rbac.PermissionOutboundView),
				h.GetOutboundByID,
			)
			outbounds.GET("/:id/vas/status",
				middleware.RequirePermission(rbac.PermissionOutboundView),
				h.GetOutboundVASStatus,
			)
			outbounds.POST("/:id/vas/waive",
				middleware.RequirePermission(rbac.PermissionOutboundVASWaive),
				h.WaiveOutboundVAS,
			)
		}

		// ---- Outbound — Wave Planning ----
		waves := wms.Group("/waves")
		{
			waves.POST("",
				middleware.RequirePermission(rbac.PermissionOutboundWaveOptimize),
				h.GenerateWave,
			)
			waves.GET("",
				middleware.RequirePermission(rbac.PermissionOutboundView),
				h.ListWaves,
			)
			waves.GET("/:id",
				middleware.RequirePermission(rbac.PermissionOutboundView),
				h.GetWaveByID,
			)
			waves.POST("/:id/plan",
				middleware.RequirePermission(rbac.PermissionOutboundWavePlan),
				h.PlanWave,
			)
			waves.POST("/:id/release",
				middleware.RequirePermission(rbac.PermissionOutboundWaveRelease),
				h.ReleaseWave,
			)
			waves.POST("/:id/cancel",
				middleware.RequirePermission(rbac.PermissionOutboundWaveCancel),
				h.CancelWave,
			)
			waves.POST("/:id/supervisor-cancel",
				middleware.RequirePermission(rbac.PermissionOutboundWaveSupervisorCancel),
				h.SupervisorCancelWave,
			)
		}

		// ---- Outbound — Load Plans ----
		loadPlans := wms.Group("/load-plans")
		{
			loadPlans.POST("",
				middleware.RequirePermission(rbac.PermissionOutboundDispatch),
				h.CreateLoadPlan,
			)
			loadPlans.GET("",
				middleware.RequirePermission(rbac.PermissionOutboundView),
				h.ListLoadPlans,
			)
			loadPlans.GET("/:id",
				middleware.RequirePermission(rbac.PermissionOutboundView),
				h.GetLoadPlanByID,
			)
		}

		// ---- Outbound — Picking ----
		picking := wms.Group("/picking")
		{
			picking.POST("/generate",
				middleware.RequirePermission(rbac.PermissionOutboundPick),
				h.GeneratePicking,
			)
			picking.POST("/:id/start",
				middleware.RequirePermission(rbac.PermissionOutboundPick),
				h.StartPicking,
			)
			picking.POST("/:id/complete",
				middleware.RequirePermission(rbac.PermissionOutboundPick),
				middleware.RequireIdempotencyKey(),
				h.CompletePicking,
			)
			picking.POST("/:id/details/:detailId/confirm",
				middleware.RequirePermission(rbac.PermissionOutboundPick),
				middleware.RequireIdempotencyKey(),
				h.ConfirmPickLine,
			)
			picking.POST("/:id/details/:detailId/short",
				middleware.RequirePermission(rbac.PermissionOutboundShortPick),
				middleware.RequireIdempotencyKey(),
				h.ShortPick,
			)
			picking.POST("/:id/details/:detailId/cancel",
				middleware.RequirePermission(rbac.PermissionOutboundPick),
				middleware.RequireIdempotencyKey(),
				h.CancelPickLine,
			)
			picking.GET("",
				middleware.RequirePermission(rbac.PermissionOutboundView),
				h.ListPickings,
			)
			picking.GET("/:id",
				middleware.RequirePermission(rbac.PermissionOutboundView),
				h.GetPickingByID,
			)
		}

		// ---- Outbound — Replenishment ----
		replenishment := wms.Group("/replenishment")
		{
			replenishment.POST("/evaluate",
				middleware.RequirePermission(rbac.PermissionOutboundView),
				h.EvaluateReplenishment,
			)
			replenishment.POST("/generate",
				middleware.RequirePermission(rbac.PermissionOutboundReplenishmentGenerate),
				h.GenerateEngineReplenishment,
			)
			replenishment.GET("/tasks",
				middleware.RequirePermission(rbac.PermissionOutboundView),
				h.ListReplenishments,
			)
			replenishment.POST("",
				middleware.RequirePermission(rbac.PermissionOutboundReplenishmentGenerate),
				h.GenerateReplenishment,
			)
			replenishment.POST("/:id/start",
				middleware.RequirePermission(rbac.PermissionOutboundPick),
				h.StartReplenishment,
			)
			replenishment.POST("/:id/complete",
				middleware.RequirePermission(rbac.PermissionOutboundPick),
				h.CompleteReplenishment,
			)
			replenishment.GET("",
				middleware.RequirePermission(rbac.PermissionOutboundView),
				h.ListReplenishments,
			)
		}

		// ---- Outbound — Packing ----
		outbound := wms.Group("/outbound")
		{
			allocation := outbound.Group("/allocation")
			{
				allocation.POST("/evaluate",
					middleware.RequirePermission(rbac.PermissionOutboundAllocate),
					h.EvaluateAllocation,
				)
				allocation.POST("/allocate",
					middleware.RequirePermission(rbac.PermissionOutboundAllocate),
					middleware.RequireIdempotencyKey(),
					h.AllocateOutbound,
				)
				allocation.POST("/release",
					middleware.RequirePermission(rbac.PermissionOutboundAllocate),
					middleware.RequireIdempotencyKey(),
					h.ReleaseAllocationByBody,
				)
				allocation.GET("/:salesOrderId",
					middleware.RequirePermission(rbac.PermissionOutboundView),
					h.GetAllocationByOrder,
				)
			}

			outboundWaves := outbound.Group("/waves")
			{
				outboundWaves.POST("/generate",
					middleware.RequirePermission(rbac.PermissionOutboundWaveOptimize),
					h.GenerateWave,
				)
				outboundWaves.GET("",
					middleware.RequirePermission(rbac.PermissionOutboundView),
					h.ListWaves,
				)
				outboundWaves.GET("/:id",
					middleware.RequirePermission(rbac.PermissionOutboundView),
					h.GetWaveByID,
				)
				outboundWaves.POST("/:id/plan",
					middleware.RequirePermission(rbac.PermissionOutboundWavePlan),
					h.PlanWave,
				)
				outboundWaves.POST("/:id/release",
					middleware.RequirePermission(rbac.PermissionOutboundWaveRelease),
					h.ReleaseWave,
				)
				outboundWaves.POST("/:id/cancel",
					middleware.RequirePermission(rbac.PermissionOutboundWaveCancel),
					h.CancelWave,
				)
				outboundWaves.POST("/:id/supervisor-cancel",
					middleware.RequirePermission(rbac.PermissionOutboundWaveSupervisorCancel),
					h.SupervisorCancelWave,
				)
			}

			outboundLoadPlans := outbound.Group("/load-plans")
			{
				outboundLoadPlans.POST("",
					middleware.RequirePermission(rbac.PermissionOutboundDispatch),
					h.CreateLoadPlan,
				)
				outboundLoadPlans.GET("",
					middleware.RequirePermission(rbac.PermissionOutboundView),
					h.ListLoadPlans,
				)
				outboundLoadPlans.GET("/:id",
					middleware.RequirePermission(rbac.PermissionOutboundView),
					h.GetLoadPlanByID,
				)
			}

			pickingTasks := outbound.Group("/picking/tasks")
			{
				pickingTasks.GET("",
					middleware.RequirePermission(rbac.PermissionOutboundView),
					h.ListPickings,
				)
				pickingTasks.POST("/generate",
					middleware.RequirePermission(rbac.PermissionOutboundPick),
					h.GeneratePicking,
				)
				pickingTasks.POST("/:id/start",
					middleware.RequirePermission(rbac.PermissionOutboundPick),
					h.StartPicking,
				)
				pickingTasks.POST("/:id/confirm",
					middleware.RequirePermission(rbac.PermissionOutboundPick),
					middleware.RequireIdempotencyKey(),
					h.CompletePicking,
				)
				pickingTasks.POST("/:id/details/:detailId/confirm",
					middleware.RequirePermission(rbac.PermissionOutboundPick),
					middleware.RequireIdempotencyKey(),
					h.ConfirmPickLine,
				)
				pickingTasks.POST("/:id/details/:detailId/deny",
					middleware.RequirePermission(rbac.PermissionOutboundShortPick),
					middleware.RequireIdempotencyKey(),
					h.ShortPick,
				)
				pickingTasks.POST("/:id/short-pick",
					middleware.RequirePermission(rbac.PermissionOutboundShortPick),
					middleware.RequireIdempotencyKey(),
					h.ShortPickTask,
				)
				pickingTasks.POST("/:id/replenishment/generate",
					middleware.RequirePermission(rbac.PermissionOutboundReplenishmentGenerate),
					h.GenerateShortPickReplenishment,
				)
				pickingTasks.GET("/:id/alternatives",
					middleware.RequirePermission(rbac.PermissionOutboundView),
					h.GetShortPickAlternatives,
				)
				pickingTasks.POST("/:id/details/:detailId/cancel",
					middleware.RequirePermission(rbac.PermissionOutboundPick),
					middleware.RequireIdempotencyKey(),
					h.CancelPickLine,
				)
				pickingTasks.GET("/:id",
					middleware.RequirePermission(rbac.PermissionOutboundView),
					h.GetPickingByID,
				)
			}

			replenishmentTasks := outbound.Group("/replenishment/tasks")
			{
				replenishmentTasks.GET("",
					middleware.RequirePermission(rbac.PermissionOutboundView),
					h.ListReplenishments,
				)
				replenishmentTasks.POST("",
					middleware.RequirePermission(rbac.PermissionOutboundReplenishmentGenerate),
					h.GenerateReplenishment,
				)
				replenishmentTasks.POST("/:id/start",
					middleware.RequirePermission(rbac.PermissionOutboundPick),
					h.StartReplenishment,
				)
				replenishmentTasks.POST("/:id/confirm",
					middleware.RequirePermission(rbac.PermissionOutboundPick),
					h.CompleteReplenishment,
				)
			}

			outboundPacking := outbound.Group("/packing")
			{
				outboundPacking.POST("/:id/start",
					middleware.RequirePermission(rbac.PermissionOutboundPack),
					h.StartPackingForOutbound,
				)
				outboundPacking.POST("/:id/confirm",
					middleware.RequirePermission(rbac.PermissionOutboundPack),
					middleware.RequireIdempotencyKey(),
					h.CompletePacking,
				)
				outboundPacking.POST("/:id/details/:detailId/confirm",
					middleware.RequirePermission(rbac.PermissionOutboundPack),
					middleware.RequireIdempotencyKey(),
					h.ConfirmPackingDetail,
				)
				outboundPacking.GET("",
					middleware.RequirePermission(rbac.PermissionOutboundView),
					h.ListPackings,
				)
				outboundPacking.GET("/:id",
					middleware.RequirePermission(rbac.PermissionOutboundView),
					h.GetPackingByID,
				)
			}

			outboundVAS := outbound.Group("/vas/tasks")
			{
				outboundVAS.POST("",
					middleware.RequirePermission(rbac.PermissionOutboundVAS),
					h.CreateVASOrder,
				)
				outboundVAS.POST("/:id/start",
					middleware.RequirePermission(rbac.PermissionOutboundVAS),
					h.StartVASTask,
				)
				outboundVAS.POST("/:id/complete",
					middleware.RequirePermission(rbac.PermissionOutboundVAS),
					h.CompleteVASTask,
				)
			}

			outbound.GET("/:id/vas/status",
				middleware.RequirePermission(rbac.PermissionOutboundView),
				h.GetOutboundVASStatus,
			)
			outbound.POST("/:id/vas/waive",
				middleware.RequirePermission(rbac.PermissionOutboundVASWaive),
				h.WaiveOutboundVAS,
			)

			outboundShipments := outbound.Group("/shipments")
			{
				outboundShipments.POST("",
					middleware.RequirePermission(rbac.PermissionOutboundDispatch),
					h.CreateShipment,
				)
				outboundShipments.POST("/:id/dispatch",
					middleware.RequirePermission(rbac.PermissionOutboundDispatch),
					middleware.RequireIdempotencyKey(),
					h.DispatchShipment,
				)
				outboundShipments.POST("/:id/mark-in-transit",
					middleware.RequirePermission(rbac.PermissionOutboundDispatch),
					middleware.RequireIdempotencyKey(),
					h.MarkShipmentInTransit,
				)
				outboundShipments.POST("/:id/confirm-delivery",
					middleware.RequirePermission(rbac.PermissionOutboundDispatch),
					middleware.RequireIdempotencyKey(),
					h.ConfirmShipmentDelivery,
				)
				outboundShipments.POST("/:id/fail-delivery",
					middleware.RequirePermission(rbac.PermissionOutboundDispatch),
					middleware.RequireIdempotencyKey(),
					h.FailShipmentDelivery,
				)
				outboundShipments.POST("/:id/return-to-warehouse",
					middleware.RequirePermission(rbac.PermissionOutboundDispatch),
					middleware.RequireIdempotencyKey(),
					h.ReturnShipmentToWarehouse,
				)
				outboundShipments.POST("/:id/label",
					middleware.RequirePermission(rbac.PermissionOutboundDispatch),
					h.GenerateShipmentLabel,
				)
				outboundShipments.GET("",
					middleware.RequirePermission(rbac.PermissionOutboundView),
					h.ListShipments,
				)
				outboundShipments.GET("/labels/:labelNo/lookup",
					middleware.RequirePermission(rbac.PermissionOutboundView),
					h.LookupShipmentLabel,
				)
				outboundShipments.GET("/:id",
					middleware.RequirePermission(rbac.PermissionOutboundView),
					h.GetShipmentByID,
				)
				outboundShipments.GET("/:id/label",
					middleware.RequirePermission(rbac.PermissionOutboundView),
					h.GetShipmentLabel,
				)
			}
		}

		packing := wms.Group("/packing")
		{
			packing.POST("",
				middleware.RequirePermission(rbac.PermissionOutboundPack),
				h.StartPacking,
			)
			packing.POST("/:id/details/:detailId/confirm",
				middleware.RequirePermission(rbac.PermissionOutboundPack),
				middleware.RequireIdempotencyKey(),
				h.ConfirmPackingDetail,
			)
			packing.POST("/:id/complete",
				middleware.RequirePermission(rbac.PermissionOutboundPack),
				middleware.RequireIdempotencyKey(),
				h.CompletePacking,
			)
			packing.GET("",
				middleware.RequirePermission(rbac.PermissionOutboundView),
				h.ListPackings,
			)
			packing.GET("/:id",
				middleware.RequirePermission(rbac.PermissionOutboundView),
				h.GetPackingByID,
			)
		}

		// ---- Outbound — Shipment / Dispatch ----
		shipments := wms.Group("/shipments")
		{
			shipments.POST("",
				middleware.RequirePermission(rbac.PermissionOutboundDispatch),
				h.CreateShipment,
			)
			shipments.POST("/:id/dispatch",
				middleware.RequirePermission(rbac.PermissionOutboundDispatch),
				middleware.RequireIdempotencyKey(),
				h.DispatchShipment,
			)
			shipments.POST("/:id/mark-in-transit",
				middleware.RequirePermission(rbac.PermissionOutboundDispatch),
				middleware.RequireIdempotencyKey(),
				h.MarkShipmentInTransit,
			)
			shipments.POST("/:id/confirm-delivery",
				middleware.RequirePermission(rbac.PermissionOutboundDispatch),
				middleware.RequireIdempotencyKey(),
				h.ConfirmShipmentDelivery,
			)
			shipments.POST("/:id/fail-delivery",
				middleware.RequirePermission(rbac.PermissionOutboundDispatch),
				middleware.RequireIdempotencyKey(),
				h.FailShipmentDelivery,
			)
			shipments.POST("/:id/return-to-warehouse",
				middleware.RequirePermission(rbac.PermissionOutboundDispatch),
				middleware.RequireIdempotencyKey(),
				h.ReturnShipmentToWarehouse,
			)
			shipments.GET("",
				middleware.RequirePermission(rbac.PermissionOutboundView),
				h.ListShipments,
			)
			shipments.GET("/:id",
				middleware.RequirePermission(rbac.PermissionOutboundView),
				h.GetShipmentByID,
			)
		}

		// ---- Outbound — Approvals ----
		approvals := wms.Group("/outbound-approvals")
		{
			approvals.POST("",
				middleware.RequirePermission(rbac.PermissionOutboundApprove),
				h.RequestApproval,
			)
			approvals.POST("/:id/approve",
				middleware.RequirePermission(rbac.PermissionOutboundApprove),
				h.ApproveOutbound,
			)
			approvals.POST("/:id/reject",
				middleware.RequirePermission(rbac.PermissionOutboundApprove),
				h.RejectOutbound,
			)
			approvals.GET("",
				middleware.RequirePermission(rbac.PermissionOutboundView),
				h.ListApprovals,
			)
		}

		// ---- Outbound — Exceptions ----
		exceptions := wms.Group("/outbound-exceptions")
		{
			exceptions.POST("",
				middleware.RequirePermission(rbac.PermissionOutboundCreate),
				h.RecordException,
			)
			exceptions.POST("/:id/resolve",
				middleware.RequirePermission(rbac.PermissionOutboundApprove),
				h.ResolveException,
			)
			exceptions.GET("",
				middleware.RequirePermission(rbac.PermissionOutboundView),
				h.ListExceptions,
			)
		}

		// ---- Outbound — Shipping Labels ----
		labels := wms.Group("/shipping-labels")
		{
			labels.POST("",
				middleware.RequirePermission(rbac.PermissionOutboundDispatch),
				h.GenerateShippingLabel,
			)
			labels.GET("/by-shipment/:shipmentId",
				middleware.RequirePermission(rbac.PermissionOutboundView),
				h.GetShippingLabels,
			)
			labels.GET("/:labelNo/lookup",
				middleware.RequirePermission(rbac.PermissionOutboundView),
				h.LookupShipmentLabel,
			)
		}

	}

	// Inventory-facing LPN API facade backed by the WMS handling-unit aggregate.
	lpns := rg.Group("/inventory/lpns")
	lpns.Use(jwtMw, middleware.TenantScope(), middleware.WarehouseScope(""))
	{
		lpns.GET("",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionRead)),
			h.ListLPNs,
		)
		lpns.GET("/lookup",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionRead)),
			h.LookupLPN,
		)
		lpns.POST("",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionCreate)),
			h.CreateLPN,
		)
		lpns.GET("/:id",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionRead)),
			h.GetLPN,
		)
		lpns.GET("/:id/tree",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionRead)),
			h.GetLPNTree,
		)
		lpns.POST("/:id/split",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionExecute)),
			h.SplitLPN,
		)
		lpns.POST("/:id/merge",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionExecute)),
			h.MergeLPN,
		)
		lpns.POST("/:id/relabel",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionUpdate)),
			h.RelabelLPN,
		)
		lpns.POST("/:id/reprint",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionRead)),
			h.ReprintLPN,
		)
		lpns.POST("/:id/status",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionUpdate)),
			h.TransitionLPN,
		)
		lpns.POST("/:id/add-child",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionUpdate)),
			h.AddLPNChild,
		)
		lpns.POST("/:id/remove-child",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionUpdate)),
			h.RemoveLPNChild,
		)
	}
}
