// Package domain contains the Inventory module enum constants.
// All status fields in the new schema use SMALLINT — mapped to int16 in Go.
package domain

// ---- Inventory Status (inv_inventory_statuses.id) ----------------------

type InventoryStatus int16

const (
	InventoryStatusAvailable   InventoryStatus = 1
	InventoryStatusReserved    InventoryStatus = 2
	InventoryStatusAllocated   InventoryStatus = 3
	InventoryStatusOnHold      InventoryStatus = 4
	InventoryStatusDamaged     InventoryStatus = 5
	InventoryStatusExpired     InventoryStatus = 6
	InventoryStatusInTransit   InventoryStatus = 7
	InventoryStatusQCPending   InventoryStatus = 8
	InventoryStatusBlocked     InventoryStatus = 9
)

func (s InventoryStatus) String() string {
	switch s {
	case InventoryStatusAvailable:
		return "available"
	case InventoryStatusReserved:
		return "reserved"
	case InventoryStatusAllocated:
		return "allocated"
	case InventoryStatusOnHold:
		return "on_hold"
	case InventoryStatusDamaged:
		return "damaged"
	case InventoryStatusExpired:
		return "expired"
	case InventoryStatusInTransit:
		return "in_transit"
	case InventoryStatusQCPending:
		return "qc_pending"
	case InventoryStatusBlocked:
		return "blocked"
	default:
		return "unknown"
	}
}

func (s InventoryStatus) IsAvailable() bool {
	return s == InventoryStatusAvailable
}

// ---- Movement Type (inv_inventory_movements.movement_type) -------------

type MovementType int16

const (
	MovementTypeInbound      MovementType = 1
	MovementTypeOutbound     MovementType = 2
	MovementTypeTransfer     MovementType = 3
	MovementTypeAdjustment   MovementType = 4
	MovementTypeReservation  MovementType = 5
	MovementTypeRelease      MovementType = 6
	MovementTypeCycleCount   MovementType = 7
	MovementTypeReplenish    MovementType = 8
)

func (m MovementType) String() string {
	switch m {
	case MovementTypeInbound:
		return "inbound"
	case MovementTypeOutbound:
		return "outbound"
	case MovementTypeTransfer:
		return "transfer"
	case MovementTypeAdjustment:
		return "adjustment"
	case MovementTypeReservation:
		return "reservation"
	case MovementTypeRelease:
		return "release"
	case MovementTypeCycleCount:
		return "cycle_count"
	case MovementTypeReplenish:
		return "replenish"
	default:
		return "unknown"
	}
}

// ---- Reference Type (inv_inventory_movements.reference_type) -----------

type ReferenceType int16

const (
	ReferenceTypeSalesOrder    ReferenceType = 1
	ReferenceTypePurchaseOrder ReferenceType = 2
	ReferenceTypeTransferOrder ReferenceType = 3
	ReferenceTypeAdjustment    ReferenceType = 4
	ReferenceTypeCycleCount    ReferenceType = 5
	ReferenceTypeReplenishment ReferenceType = 6
	ReferenceTypeReturnOrder   ReferenceType = 7
)

// ---- Adjustment Type ---------------------------------------------------

type AdjustmentType int16

const (
	AdjustmentTypeIncrease AdjustmentType = 1
	AdjustmentTypeDecrease AdjustmentType = 2
	AdjustmentTypeWriteOff AdjustmentType = 3
)

// ---- Adjustment Status -------------------------------------------------

type AdjustmentStatus int16

const (
	AdjustmentStatusPending  AdjustmentStatus = 0
	AdjustmentStatusApproved AdjustmentStatus = 1
	AdjustmentStatusRejected AdjustmentStatus = 2
	AdjustmentStatusApplied  AdjustmentStatus = 3
)

// ---- Cycle Count Status ------------------------------------------------

type CycleCountStatus int16

const (
	CycleCountStatusPending   CycleCountStatus = 0
	CycleCountStatusCounting  CycleCountStatus = 1
	CycleCountStatusCompleted CycleCountStatus = 2
	CycleCountStatusApproved  CycleCountStatus = 3
	CycleCountStatusRejected  CycleCountStatus = 4
)

// ---- Source Document Type (reservations) --------------------------------

type SourceDocumentType int16

const (
	SourceDocSalesOrder    SourceDocumentType = 1
	SourceDocPurchaseOrder SourceDocumentType = 2
	SourceDocTransfer      SourceDocumentType = 3
	SourceDocReplenishment SourceDocumentType = 4
)

// ---- Tracking Type (ms_products.tracking_type) -------------------------

type TrackingType int16

const (
	TrackingTypeNone   TrackingType = 0
	TrackingTypeBatch  TrackingType = 1
	TrackingTypeSerial TrackingType = 2
	TrackingTypeLot    TrackingType = 3
)

// ---- Inventory Strategy (ms_products.inventory_strategy) ---------------

type InventoryStrategy int16

const (
	StrategyFEFO InventoryStrategy = 1 // First Expired First Out
	StrategyFIFO InventoryStrategy = 2 // First In First Out
	StrategyLIFO InventoryStrategy = 3 // Last In First Out
)
