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
	InboundStatusScheduled InboundStatus = 1
	InboundStatusArrived   InboundStatus = 2
	InboundStatusReceiving InboundStatus = 3
	InboundStatusCompleted InboundStatus = 4
	InboundStatusCancelled InboundStatus = 5
)

// ---- Outbound Status ---------------------------------------------------

type OutboundStatus int16

const (
	OutboundStatusDraft     OutboundStatus = 0
	OutboundStatusConfirmed OutboundStatus = 1
	OutboundStatusPicking   OutboundStatus = 2
	OutboundStatusPacked    OutboundStatus = 3
	OutboundStatusShipped   OutboundStatus = 4
	OutboundStatusCancelled OutboundStatus = 5
)

// ---- Receiving Status --------------------------------------------------

type ReceivingStatus int16

const (
	ReceivingStatusPending   ReceivingStatus = 0
	ReceivingStatusPartial   ReceivingStatus = 1
	ReceivingStatusCompleted ReceivingStatus = 2
)

// ---- Putaway Status ----------------------------------------------------

type PutawayStatus int16

const (
	PutawayStatusPending    PutawayStatus = 0
	PutawayStatusInProgress PutawayStatus = 1
	PutawayStatusCompleted  PutawayStatus = 2
)

// ---- Picking Status ----------------------------------------------------

type PickingStatus int16

const (
	PickingStatusPending    PickingStatus = 0
	PickingStatusInProgress PickingStatus = 1
	PickingStatusCompleted  PickingStatus = 2
)

// ---- Packing Status ----------------------------------------------------

type PackingStatus int16

const (
	PackingStatusPending    PackingStatus = 0
	PackingStatusInProgress PackingStatus = 1
	PackingStatusCompleted  PackingStatus = 2
)

// ---- WMS Shipment Status -----------------------------------------------

type WmsShipmentStatus int16

const (
	WmsShipmentStatusPending   WmsShipmentStatus = 0
	WmsShipmentStatusLoading   WmsShipmentStatus = 1
	WmsShipmentStatusDeparted  WmsShipmentStatus = 2
	WmsShipmentStatusDelivered WmsShipmentStatus = 3
)

// ---- Wave Status -------------------------------------------------------

type WaveStatus int16

const (
	WaveStatusDraft    WaveStatus = 0
	WaveStatusReleased WaveStatus = 1
	WaveStatusPicking  WaveStatus = 2
	WaveStatusComplete WaveStatus = 3
)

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
)

// ---- Picking Line Status -----------------------------------------------

type PickingLineStatus int16

const (
	PickingLinePending   PickingLineStatus = 0
	PickingLinePicked    PickingLineStatus = 1
	PickingLineShortPick PickingLineStatus = 2
)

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
	HUTypePallet HUType = 1
	HUTypeCarton HUType = 2
	HUTypeTote   HUType = 3
)

// ---- Hold Status -------------------------------------------------------

type HoldStatus int16

const (
	HoldStatusActive   HoldStatus = 1
	HoldStatusReleased HoldStatus = 2
)
