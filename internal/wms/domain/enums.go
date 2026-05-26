// Package domain contains the WMS (Warehouse Management System) domain enums.
package domain

// ---- Inbound Type ------------------------------------------------------

type InboundType int16

const (
	InboundTypePurchaseOrder InboundType = 1
	InboundTypeReturn        InboundType = 2
	InboundTypeTransfer      InboundType = 3
)

// ---- Inbound Status ----------------------------------------------------

type InboundStatus int16

const (
	InboundStatusDraft     InboundStatus = 0
	InboundStatusOpen      InboundStatus = 1
	InboundStatusScheduled InboundStatus = 2
	InboundStatusArrived   InboundStatus = 3
	InboundStatusReceiving InboundStatus = 4
	InboundStatusQC        InboundStatus = 5
	InboundStatusPutaway   InboundStatus = 6
	InboundStatusCompleted InboundStatus = 7
	InboundStatusCancelled InboundStatus = 9
)

// ValidInboundTransitions defines the allowed state machine transitions
// for an inbound shipment.
var ValidInboundTransitions = map[InboundStatus][]InboundStatus{
	InboundStatusDraft:     {InboundStatusOpen, InboundStatusCancelled},
	InboundStatusOpen:      {InboundStatusScheduled, InboundStatusArrived, InboundStatusCancelled},
	InboundStatusScheduled: {InboundStatusArrived, InboundStatusCancelled},
	InboundStatusArrived:   {InboundStatusReceiving, InboundStatusCancelled},
	InboundStatusReceiving: {InboundStatusQC, InboundStatusPutaway, InboundStatusCompleted},
	InboundStatusQC:        {InboundStatusPutaway, InboundStatusCancelled},
	InboundStatusPutaway:   {InboundStatusCompleted},
	InboundStatusCompleted: {},
	InboundStatusCancelled: {},
}

// CanTransitionTo checks whether the current status can transition to the target.
func (s InboundStatus) CanTransitionTo(target InboundStatus) bool {
	for _, allowed := range ValidInboundTransitions[s] {
		if allowed == target {
			return true
		}
	}
	return false
}

// String returns a human-readable name for the inbound status.
func (s InboundStatus) String() string {
	switch s {
	case InboundStatusDraft:
		return "DRAFT"
	case InboundStatusOpen:
		return "OPEN"
	case InboundStatusScheduled:
		return "SCHEDULED"
	case InboundStatusArrived:
		return "ARRIVED"
	case InboundStatusReceiving:
		return "RECEIVING"
	case InboundStatusQC:
		return "QC"
	case InboundStatusPutaway:
		return "PUTAWAY"
	case InboundStatusCompleted:
		return "COMPLETED"
	case InboundStatusCancelled:
		return "CANCELLED"
	default:
		return "UNKNOWN"
	}
}

// IsTerminal returns true if the status is a terminal state (no further transitions).
func (s InboundStatus) IsTerminal() bool {
	return s == InboundStatusCompleted || s == InboundStatusCancelled
}

// ---- Outbound Status ---------------------------------------------------

type OutboundStatus int16

const (
	OutboundStatusDraft           OutboundStatus = 0
	OutboundStatusConfirmed       OutboundStatus = 1
	OutboundStatusPicking         OutboundStatus = 2
	OutboundStatusPacked          OutboundStatus = 3
	OutboundStatusShipped         OutboundStatus = 4
	OutboundStatusCancelled       OutboundStatus = 5
	OutboundStatusPicked          OutboundStatus = 6
	OutboundStatusPartiallyPicked OutboundStatus = 7
)

var ValidOutboundTransitions = map[OutboundStatus][]OutboundStatus{
	OutboundStatusDraft:           {OutboundStatusConfirmed, OutboundStatusCancelled},
	OutboundStatusConfirmed:       {OutboundStatusPicking, OutboundStatusCancelled},
	OutboundStatusPicking:         {OutboundStatusPicked, OutboundStatusPartiallyPicked, OutboundStatusCancelled},
	OutboundStatusPicked:          {OutboundStatusPacked, OutboundStatusShipped, OutboundStatusCancelled},
	OutboundStatusPartiallyPicked: {OutboundStatusPicking, OutboundStatusPacked, OutboundStatusCancelled},
	OutboundStatusPacked:          {OutboundStatusShipped, OutboundStatusCancelled},
	OutboundStatusShipped:         {},
	OutboundStatusCancelled:       {},
}

func (s OutboundStatus) CanTransitionTo(target OutboundStatus) bool {
	for _, allowed := range ValidOutboundTransitions[s] {
		if allowed == target {
			return true
		}
	}
	return false
}

// ---- Receiving Status --------------------------------------------------

type ReceivingStatus int16

const (
	ReceivingStatusPending   ReceivingStatus = 0
	ReceivingStatusPartial   ReceivingStatus = 1
	ReceivingStatusCompleted ReceivingStatus = 2
)

func (s ReceivingStatus) String() string {
	switch s {
	case ReceivingStatusPending:
		return "PENDING"
	case ReceivingStatusPartial:
		return "PARTIAL"
	case ReceivingStatusCompleted:
		return "COMPLETED"
	default:
		return "UNKNOWN"
	}
}

// ---- Putaway Status ----------------------------------------------------

type PutawayStatus int16

const (
	PutawayStatusPending    PutawayStatus = 0
	PutawayStatusInProgress PutawayStatus = 1
	PutawayStatusCompleted  PutawayStatus = 2
)

func (s PutawayStatus) String() string {
	switch s {
	case PutawayStatusPending:
		return "PENDING"
	case PutawayStatusInProgress:
		return "IN_PROGRESS"
	case PutawayStatusCompleted:
		return "COMPLETED"
	default:
		return "UNKNOWN"
	}
}

// ---- Picking Status ----------------------------------------------------

type PickingStatus int16

const (
	PickingStatusPending         PickingStatus = 0
	PickingStatusInProgress      PickingStatus = 1
	PickingStatusCompleted       PickingStatus = 2
	PickingStatusPartiallyPicked PickingStatus = 3
	PickingStatusFailed          PickingStatus = 4
)

func (s PickingStatus) String() string {
	switch s {
	case PickingStatusPending:
		return "PENDING"
	case PickingStatusInProgress:
		return "IN_PROGRESS"
	case PickingStatusCompleted:
		return "COMPLETED"
	case PickingStatusPartiallyPicked:
		return "PARTIALLY_PICKED"
	case PickingStatusFailed:
		return "FAILED"
	default:
		return "UNKNOWN"
	}
}

// ---- Packing Status ----------------------------------------------------

type PackingStatus int16

const (
	PackingStatusPending    PackingStatus = 0
	PackingStatusInProgress PackingStatus = 1
	PackingStatusCompleted  PackingStatus = 2
)

func (s PackingStatus) String() string {
	switch s {
	case PackingStatusPending:
		return "PENDING"
	case PackingStatusInProgress:
		return "IN_PROGRESS"
	case PackingStatusCompleted:
		return "COMPLETED"
	default:
		return "UNKNOWN"
	}
}

// ---- WMS Shipment Status -----------------------------------------------

type WmsShipmentStatus int16

const (
	WmsShipmentStatusDraft           WmsShipmentStatus = 0
	WmsShipmentStatusPlanned         WmsShipmentStatus = 1
	WmsShipmentStatusReadyToDispatch WmsShipmentStatus = 2
	WmsShipmentStatusDispatched      WmsShipmentStatus = 3
	WmsShipmentStatusDeparted        WmsShipmentStatus = 4
	WmsShipmentStatusInTransit       WmsShipmentStatus = 5
	WmsShipmentStatusDelivered       WmsShipmentStatus = 6
	WmsShipmentStatusClosed          WmsShipmentStatus = 7
	WmsShipmentStatusCancelled       WmsShipmentStatus = 9

	// Backward-compatible aliases for older handlers/UI.
	WmsShipmentStatusPending = WmsShipmentStatusDraft
	WmsShipmentStatusLoading = WmsShipmentStatusReadyToDispatch
)

func (s WmsShipmentStatus) String() string {
	switch s {
	case WmsShipmentStatusDraft:
		return "DRAFT"
	case WmsShipmentStatusPlanned:
		return "PLANNED"
	case WmsShipmentStatusReadyToDispatch:
		return "READY_TO_DISPATCH"
	case WmsShipmentStatusDispatched:
		return "DISPATCHED"
	case WmsShipmentStatusDeparted:
		return "DEPARTED"
	case WmsShipmentStatusInTransit:
		return "IN_TRANSIT"
	case WmsShipmentStatusDelivered:
		return "DELIVERED"
	case WmsShipmentStatusClosed:
		return "CLOSED"
	case WmsShipmentStatusCancelled:
		return "CANCELLED"
	default:
		return "UNKNOWN"
	}
}

// ---- Wave Status -------------------------------------------------------

type WaveStatus int16

const (
	WaveStatusDraft     WaveStatus = 0
	WaveStatusPlanned   WaveStatus = 1
	WaveStatusReleased  WaveStatus = 2
	WaveStatusPicking   WaveStatus = 3
	WaveStatusCompleted WaveStatus = 4
	WaveStatusCancelled WaveStatus = 9
)

func (s WaveStatus) String() string {
	switch s {
	case WaveStatusDraft:
		return "DRAFT"
	case WaveStatusPlanned:
		return "PLANNED"
	case WaveStatusReleased:
		return "RELEASED"
	case WaveStatusPicking:
		return "PICKING"
	case WaveStatusCompleted:
		return "COMPLETED"
	case WaveStatusCancelled:
		return "CANCELLED"
	default:
		return "UNKNOWN"
	}
}

// ---- Wave Type ---------------------------------------------------------

type WaveType int16

const (
	WaveTypeManual    WaveType = 1
	WaveTypeAutomatic WaveType = 2
)

// ---- Replenishment Status ----------------------------------------------

type ReplenishmentStatus int16

const (
	ReplenishmentStatusPending    ReplenishmentStatus = 0
	ReplenishmentStatusInProgress ReplenishmentStatus = 1
	ReplenishmentStatusCompleted  ReplenishmentStatus = 2
	ReplenishmentStatusException  ReplenishmentStatus = 3
	ReplenishmentStatusCancelled  ReplenishmentStatus = 9
)

// ---- Picking Line Status -----------------------------------------------

type PickingLineStatus int16

const (
	PickingLinePending   PickingLineStatus = 0
	PickingLinePicked    PickingLineStatus = 1
	PickingLineShortPick PickingLineStatus = 2
	PickingLineFailed    PickingLineStatus = 3
	PickingLineSkipped   PickingLineStatus = 4
	PickingLineCancelled PickingLineStatus = 8
)

func (s PickingLineStatus) String() string {
	switch s {
	case PickingLinePending:
		return "PENDING"
	case PickingLinePicked:
		return "PICKED"
	case PickingLineShortPick:
		return "SHORT_PICKED"
	case PickingLineFailed:
		return "FAILED"
	case PickingLineSkipped:
		return "SKIPPED"
	case PickingLineCancelled:
		return "CANCELLED"
	default:
		return "UNKNOWN"
	}
}

// ---- Dock Type ---------------------------------------------------------

type DockType int16

const (
	DockTypeInbound  DockType = 1
	DockTypeOutbound DockType = 2
	DockTypeDual     DockType = 3
)

// ---- ASN Status --------------------------------------------------------

type ASNStatus int16

const (
	ASNStatusDraft     ASNStatus = 0
	ASNStatusConfirmed ASNStatus = 1
	ASNStatusArrived   ASNStatus = 2
	ASNStatusCancelled ASNStatus = 3
)

// ---- HU Type -----------------------------------------------------------

type HUType int16

const (
	HUTypePallet    HUType = 1
	HUTypeCarton    HUType = 2
	HUTypeTote      HUType = 3
	HUTypeInnerPack HUType = 4
)

func (t HUType) String() string {
	switch t {
	case HUTypePallet:
		return "PALLET"
	case HUTypeCarton:
		return "CARTON"
	case HUTypeTote:
		return "TOTE"
	case HUTypeInnerPack:
		return "INNER_PACK"
	default:
		return "UNKNOWN"
	}
}

// ---- HU Status ---------------------------------------------------------

type HUStatus int16

const (
	HUStatusCreated   HUStatus = 0
	HUStatusReceived  HUStatus = 1
	HUStatusQCHold    HUStatus = 2
	HUStatusPutaway   HUStatus = 3
	HUStatusAvailable HUStatus = 4
	HUStatusAllocated HUStatus = 5
	HUStatusPicked    HUStatus = 6
	HUStatusPacked    HUStatus = 7
	HUStatusShipped   HUStatus = 8
	HUStatusClosed    HUStatus = 9

	// Backward-compatible names used by legacy pallet routes.
	HUStatusActive       = HUStatusCreated
	HUStatusConsolidated = HUStatusClosed
	HUStatusSplit        = HUStatusClosed
	HUStatusArchived     = HUStatusClosed
)

func (s HUStatus) String() string {
	switch s {
	case HUStatusCreated:
		return "CREATED"
	case HUStatusReceived:
		return "RECEIVED"
	case HUStatusQCHold:
		return "QC_HOLD"
	case HUStatusPutaway:
		return "PUTAWAY"
	case HUStatusAvailable:
		return "AVAILABLE"
	case HUStatusAllocated:
		return "ALLOCATED"
	case HUStatusPicked:
		return "PICKED"
	case HUStatusPacked:
		return "PACKED"
	case HUStatusShipped:
		return "SHIPPED"
	case HUStatusClosed:
		return "CLOSED"
	default:
		return "UNKNOWN"
	}
}

func (s HUStatus) CanTransitionTo(target HUStatus) bool {
	if s == target {
		return true
	}
	allowed := map[HUStatus][]HUStatus{
		HUStatusCreated:   {HUStatusReceived, HUStatusQCHold, HUStatusClosed},
		HUStatusReceived:  {HUStatusQCHold, HUStatusPutaway, HUStatusAvailable, HUStatusClosed},
		HUStatusQCHold:    {HUStatusPutaway, HUStatusAvailable, HUStatusClosed},
		HUStatusPutaway:   {HUStatusAvailable, HUStatusClosed},
		HUStatusAvailable: {HUStatusQCHold, HUStatusAllocated, HUStatusClosed},
		HUStatusAllocated: {HUStatusPicked, HUStatusAvailable, HUStatusClosed},
		HUStatusPicked:    {HUStatusPacked, HUStatusClosed},
		HUStatusPacked:    {HUStatusShipped, HUStatusClosed},
		HUStatusShipped:   {HUStatusClosed},
	}
	for _, next := range allowed[s] {
		if next == target {
			return true
		}
	}
	return false
}

// ---- Hold Status -------------------------------------------------------

type HoldStatus int16

const (
	HoldStatusActive   HoldStatus = 1
	HoldStatusReleased HoldStatus = 2
)

// ---- Appointment Status ------------------------------------------------

type AppointmentStatus int16

const (
	AppointmentStatusScheduled AppointmentStatus = 0
	AppointmentStatusConfirmed AppointmentStatus = 1
	AppointmentStatusArrived   AppointmentStatus = 2
	AppointmentStatusCompleted AppointmentStatus = 3
	AppointmentStatusCancelled AppointmentStatus = 4
	AppointmentStatusNoShow    AppointmentStatus = 5
)

// String returns a human-readable name for the appointment status.
func (s AppointmentStatus) String() string {
	switch s {
	case AppointmentStatusScheduled:
		return "SCHEDULED"
	case AppointmentStatusConfirmed:
		return "CONFIRMED"
	case AppointmentStatusArrived:
		return "ARRIVED"
	case AppointmentStatusCompleted:
		return "COMPLETED"
	case AppointmentStatusCancelled:
		return "CANCELLED"
	case AppointmentStatusNoShow:
		return "NO_SHOW"
	default:
		return "UNKNOWN"
	}
}

// ---- Appointment Type --------------------------------------------------

type AppointmentType int16

const (
	AppointmentTypeInbound  AppointmentType = 1
	AppointmentTypeOutbound AppointmentType = 2
)

// ---- Checkin Status ----------------------------------------------------

type CheckinStatus int16

const (
	CheckinStatusPending    CheckinStatus = 0
	CheckinStatusCheckedIn  CheckinStatus = 1
	CheckinStatusAtDock     CheckinStatus = 2
	CheckinStatusCheckedOut CheckinStatus = 3
)

// String returns a human-readable name for the checkin status.
func (s CheckinStatus) String() string {
	switch s {
	case CheckinStatusPending:
		return "PENDING"
	case CheckinStatusCheckedIn:
		return "CHECKED_IN"
	case CheckinStatusAtDock:
		return "AT_DOCK"
	case CheckinStatusCheckedOut:
		return "CHECKED_OUT"
	default:
		return "UNKNOWN"
	}
}

// ---- Outbound Type -----------------------------------------------------

type OutboundType int16

const (
	OutboundTypeSalesOrder OutboundType = 1
	OutboundTypeTransfer   OutboundType = 2
	OutboundTypeManual     OutboundType = 3
)

// ---- Outbound Approval Status ------------------------------------------

type OutboundApprovalStatus int16

const (
	OutboundApprovalNotRequired OutboundApprovalStatus = 0
	OutboundApprovalPending     OutboundApprovalStatus = 1
	OutboundApprovalApproved    OutboundApprovalStatus = 2
	OutboundApprovalRejected    OutboundApprovalStatus = 3
)

// ---- Allocation Preference Scope ----------------------------------------

type AllocationPreferenceScope int16

const (
	AllocPrefScopeTenant   AllocationPreferenceScope = 0
	AllocPrefScopeCategory AllocationPreferenceScope = 1
	AllocPrefScopeProduct  AllocationPreferenceScope = 2
)

// ---- Allocation Shortage Behavior ---------------------------------------

type AllocationShortageBehavior int16

const (
	AllocShortagePartialAllocation AllocationShortageBehavior = 1
	AllocShortageBackorder         AllocationShortageBehavior = 2
	AllocShortageSplitLine         AllocationShortageBehavior = 3
	AllocShortageBlock             AllocationShortageBehavior = 4
)

// ---- Load Plan Status ---------------------------------------------------

type LoadPlanStatus int16

const (
	LoadPlanStatusPlanned  LoadPlanStatus = 0
	LoadPlanStatusLoading  LoadPlanStatus = 1
	LoadPlanStatusLoaded   LoadPlanStatus = 2
	LoadPlanStatusDeparted LoadPlanStatus = 3
)

// ---- Outbound Exception Type --------------------------------------------

type OutboundExceptionType int16

const (
	OutboundExceptionShortage    OutboundExceptionType = 1
	OutboundExceptionPickDenial  OutboundExceptionType = 2
	OutboundExceptionQualityHold OutboundExceptionType = 3
	OutboundExceptionDamaged     OutboundExceptionType = 4
	OutboundExceptionOther       OutboundExceptionType = 5
)

// ---- Outbound Exception Status ------------------------------------------

type OutboundExceptionStatus int16

const (
	OutboundExceptionOpen      OutboundExceptionStatus = 0
	OutboundExceptionResolved  OutboundExceptionStatus = 1
	OutboundExceptionCancelled OutboundExceptionStatus = 2
)

// ---- Outbound Exception Source Type -------------------------------------

type OutboundExceptionSourceType int16

const (
	OutboundExceptionSourcePicking  OutboundExceptionSourceType = 1
	OutboundExceptionSourcePacking  OutboundExceptionSourceType = 2
	OutboundExceptionSourceVAS      OutboundExceptionSourceType = 3
	OutboundExceptionSourceDispatch OutboundExceptionSourceType = 4
)

// ---- Outbound Line Status -----------------------------------------------

type OutboundLineStatus int16

const (
	OutboundLineOpen      OutboundLineStatus = 0
	OutboundLineAllocated OutboundLineStatus = 1
	OutboundLinePartial   OutboundLineStatus = 2
	OutboundLinePicked    OutboundLineStatus = 3
	OutboundLinePacked    OutboundLineStatus = 4
	OutboundLineShipped   OutboundLineStatus = 5
	OutboundLineCancelled OutboundLineStatus = 8
	OutboundLineOnHold    OutboundLineStatus = 9
)

// ---- Outbound Approval Type ---------------------------------------------

type OutboundApprovalType int16

const (
	OutboundApprovalRelease      OutboundApprovalType = 1
	OutboundApprovalDispatch     OutboundApprovalType = 2
	OutboundApprovalCancellation OutboundApprovalType = 3
)

// ---- Label Type ---------------------------------------------------------

type LabelType int16

const (
	LabelTypeShipping LabelType = 1
	LabelTypePackage  LabelType = 2
	LabelTypePallet   LabelType = 3
)

func (s OutboundApprovalStatus) String() string {
	switch s {
	case OutboundApprovalNotRequired:
		return "NOT_REQUIRED"
	case OutboundApprovalPending:
		return "PENDING"
	case OutboundApprovalApproved:
		return "APPROVED"
	case OutboundApprovalRejected:
		return "REJECTED"
	default:
		return "UNKNOWN"
	}
}

func (s OutboundApprovalType) String() string {
	switch s {
	case OutboundApprovalRelease:
		return "RELEASE"
	case OutboundApprovalDispatch:
		return "DISPATCH"
	case OutboundApprovalCancellation:
		return "CANCELLATION"
	default:
		return "UNKNOWN"
	}
}

func (s OutboundExceptionType) String() string {
	switch s {
	case OutboundExceptionShortage:
		return "SHORTAGE"
	case OutboundExceptionPickDenial:
		return "PICK_DENIAL"
	case OutboundExceptionQualityHold:
		return "QUALITY_HOLD"
	case OutboundExceptionDamaged:
		return "DAMAGED"
	case OutboundExceptionOther:
		return "OTHER"
	default:
		return "UNKNOWN"
	}
}

func (s OutboundExceptionStatus) String() string {
	switch s {
	case OutboundExceptionOpen:
		return "OPEN"
	case OutboundExceptionResolved:
		return "RESOLVED"
	case OutboundExceptionCancelled:
		return "CANCELLED"
	default:
		return "UNKNOWN"
	}
}

func (s OutboundExceptionSourceType) String() string {
	switch s {
	case OutboundExceptionSourcePicking:
		return "PICKING"
	case OutboundExceptionSourcePacking:
		return "PACKING"
	case OutboundExceptionSourceVAS:
		return "VAS"
	case OutboundExceptionSourceDispatch:
		return "DISPATCH"
	default:
		return "UNKNOWN"
	}
}

func (s LoadPlanStatus) String() string {
	switch s {
	case LoadPlanStatusPlanned:
		return "PLANNED"
	case LoadPlanStatusLoading:
		return "LOADING"
	case LoadPlanStatusLoaded:
		return "LOADED"
	case LoadPlanStatusDeparted:
		return "DEPARTED"
	default:
		return "UNKNOWN"
	}
}

func (s OutboundLineStatus) String() string {
	switch s {
	case OutboundLineOpen:
		return "OPEN"
	case OutboundLineAllocated:
		return "ALLOCATED"
	case OutboundLinePartial:
		return "PARTIAL"
	case OutboundLinePicked:
		return "PICKED"
	case OutboundLinePacked:
		return "PACKED"
	case OutboundLineShipped:
		return "SHIPPED"
	case OutboundLineCancelled:
		return "CANCELLED"
	case OutboundLineOnHold:
		return "ON_HOLD"
	default:
		return "UNKNOWN"
	}
}

func (s LabelType) String() string {
	switch s {
	case LabelTypeShipping:
		return "SHIPPING"
	case LabelTypePackage:
		return "PACKAGE"
	case LabelTypePallet:
		return "PALLET"
	default:
		return "UNKNOWN"
	}
}
