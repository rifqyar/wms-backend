// Package domain contains the Inventory module enum constants.
// All status fields in the new schema use SMALLINT — mapped to int16 in Go.
package domain

import "sort"

// ---- Inventory Status (inv_inventory_statuses.id) ----------------------

type InventoryStatus int16

const (
	InventoryStatusAvailable  InventoryStatus = 1
	InventoryStatusReserved   InventoryStatus = 2
	InventoryStatusAllocated  InventoryStatus = 3
	InventoryStatusOnHold     InventoryStatus = 4
	InventoryStatusDamaged    InventoryStatus = 5
	InventoryStatusExpired    InventoryStatus = 6
	InventoryStatusInTransit  InventoryStatus = 7
	InventoryStatusQCPending  InventoryStatus = 8
	InventoryStatusBlocked    InventoryStatus = 9
	InventoryStatusQCHold     InventoryStatus = 10
	InventoryStatusQuarantine InventoryStatus = 11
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
	case InventoryStatusQCHold:
		return "qc_hold"
	case InventoryStatusQuarantine:
		return "quarantine"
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
	MovementTypeInbound     MovementType = 1
	MovementTypeOutbound    MovementType = 2
	MovementTypeTransfer    MovementType = 3
	MovementTypeAdjustment  MovementType = 4
	MovementTypeReservation MovementType = 5
	MovementTypeRelease     MovementType = 6
	MovementTypeCycleCount  MovementType = 7
	MovementTypeReplenish   MovementType = 8
	MovementTypeGoodsIssue  MovementType = 9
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
	case MovementTypeGoodsIssue:
		return "GOODS_ISSUE"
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
	ReferenceTypeInbound       ReferenceType = 8
	ReferenceTypeOutbound      ReferenceType = 9
	ReferenceTypePutaway       ReferenceType = 10
	ReferenceTypeQC            ReferenceType = 11
	ReferenceTypeCrossDock     ReferenceType = 12
	ReferenceTypeInventoryHold ReferenceType = 13
)

func (m ReferenceType) String() string {
	switch m {
	case ReferenceTypeSalesOrder:
		return "Sales Order"
	case ReferenceTypePurchaseOrder:
		return "Purchase Order"
	case ReferenceTypeTransferOrder:
		return "Transfer Order"
	case ReferenceTypeAdjustment:
		return "Adjustment"
	case ReferenceTypeCycleCount:
		return "Cycle Count"
	case ReferenceTypeReplenishment:
		return "Replenishment"
	case ReferenceTypeReturnOrder:
		return "Return Order"
	case ReferenceTypeInbound:
		return "Inbound"
	case ReferenceTypeOutbound:
		return "Outbound"
	case ReferenceTypePutaway:
		return "Putaway"
	case ReferenceTypeQC:
		return "QC"
	case ReferenceTypeCrossDock:
		return "Cross Dock"
	case ReferenceTypeInventoryHold:
		return "Inventory Hold"
	default:
		return "unknown"
	}
}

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
	AdjustmentStatusDraft     AdjustmentStatus = 0
	AdjustmentStatusSubmitted AdjustmentStatus = 1
	AdjustmentStatusApproved  AdjustmentStatus = 2
	AdjustmentStatusPosted    AdjustmentStatus = 3
	AdjustmentStatusRejected  AdjustmentStatus = 9
)

// ---- Cycle Count Status ------------------------------------------------

type CycleCountStatus int16

const (
	CycleCountStatusPlanned   CycleCountStatus = 0
	CycleCountStatusReleased  CycleCountStatus = 1
	CycleCountStatusCounting  CycleCountStatus = 2
	CycleCountStatusRecount   CycleCountStatus = 3
	CycleCountStatusApproved  CycleCountStatus = 4
	CycleCountStatusPosted    CycleCountStatus = 5
	CycleCountStatusCancelled CycleCountStatus = 9
)

// ---- Source Document Type (reservations) --------------------------------

type SourceDocumentType int16

const (
	SourceDocSalesOrder    SourceDocumentType = 1
	SourceDocPurchaseOrder SourceDocumentType = 2
	SourceDocTransfer      SourceDocumentType = 3
	SourceDocReplenishment SourceDocumentType = 4
	SourceDocOutbound      SourceDocumentType = 9
)

// ---- Tracking Type (ms_products.tracking_type) -------------------------

type TrackingType int16

const (
	TrackingTypeNone   TrackingType = 0
	TrackingTypeBatch  TrackingType = 1
	TrackingTypeSerial TrackingType = 2
	TrackingTypeLot    TrackingType = 3
)

func (s TrackingType) String() string {
	switch s {
	case TrackingTypeNone:
		return "NONE"
	case TrackingTypeBatch:
		return "BATCH"
	case TrackingTypeSerial:
		return "SERIAL"
	case TrackingTypeLot:
		return "LOT"
	default:
		return "UNKNOWN"
	}
}

// ---- Inventory Strategy (ms_products.inventory_strategy) ---------------

type InventoryStrategy int16

const (
	StrategyFEFO InventoryStrategy = 1 // First Expired First Out
	StrategyFIFO InventoryStrategy = 2 // First In First Out
	StrategyLIFO InventoryStrategy = 3 // Last In First Out
)

func (s InventoryStrategy) String() string {
	switch s {
	case StrategyFEFO:
		return "FEFO"
	case StrategyFIFO:
		return "FIFO"
	case StrategyLIFO:
		return "LIFO"
	default:
		return "UNKNOWN"
	}
}

// SortByStrategy sorts inventory balances according to the given allocation strategy.
func SortByStrategy(balances []*InventoryBalance, strategy InventoryStrategy) {
	sort.Slice(balances, func(i, j int) bool {
		switch strategy {
		case StrategyFEFO:
			if balances[i].ExpiryDate == nil && balances[j].ExpiryDate != nil {
				return false
			}
			if balances[i].ExpiryDate != nil && balances[j].ExpiryDate == nil {
				return true
			}
			if balances[i].ExpiryDate != nil && balances[j].ExpiryDate != nil {
				return balances[i].ExpiryDate.Before(*balances[j].ExpiryDate)
			}
			return balances[i].UpdatedAt.Before(balances[j].UpdatedAt)
		case StrategyLIFO:
			return balances[i].UpdatedAt.After(balances[j].UpdatedAt)
		default: // FIFO
			return balances[i].UpdatedAt.Before(balances[j].UpdatedAt)
		}
	})
}
