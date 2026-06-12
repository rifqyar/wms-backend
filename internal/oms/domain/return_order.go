package domain

import (
	"time"

	"github.com/google/uuid"
)

// ReturnOrder represents an enterprise RMA (Return Merchandise Authorization).
// Table: oms.oms_return_orders
type ReturnOrder struct {
	ID             uuid.UUID    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID       uuid.UUID    `gorm:"type:uuid;not null"`
	ReturnNo       string       `gorm:"type:varchar(50);not null"`
	ReturnType     ReturnType   `gorm:"type:smallint;default:1"`
	CustomerID     uuid.UUID    `gorm:"type:uuid;not null"`
	SalesOrderID   *uuid.UUID   `gorm:"type:uuid"`
	ShipmentID     *uuid.UUID   `gorm:"type:uuid"`
	ReasonCode     ReasonCode   `gorm:"type:smallint;default:0"`
	ReturnStatus   RMALifecycle `gorm:"type:smallint;default:0"`
	TrackingNumber string       `gorm:"type:varchar(100)"`
	Carrier        string       `gorm:"type:varchar(100)"`
	RequestedAt    *time.Time   `gorm:"type:timestamptz"`
	ApprovedAt     *time.Time   `gorm:"type:timestamptz"`
	ShippedAt      *time.Time   `gorm:"type:timestamptz"`
	ReceivedAt     *time.Time   `gorm:"type:timestamptz"`
	CompletedAt    *time.Time   `gorm:"type:timestamptz"`
	ReturnReason   string       `gorm:"type:text"`
	CreatedBy      *uuid.UUID   `gorm:"type:uuid"`
	CreatedAt      time.Time    `gorm:"type:timestamptz;default:now()"`

	Details []ReturnOrderDetail `gorm:"foreignKey:ReturnOrderID"`
}

// CanApprove returns true if the RMA is in a state that allows approval.
func (r *ReturnOrder) CanApprove() bool {
	return r.ReturnStatus == RMARequested || r.ReturnStatus == RMAPendingApproval
}

// CanReject returns true if the RMA is in a state that allows rejection.
func (r *ReturnOrder) CanReject() bool {
	return r.ReturnStatus == RMARequested || r.ReturnStatus == RMAPendingApproval
}

// CanSubmitForApproval returns true if the RMA can be submitted for approval.
func (r *ReturnOrder) CanSubmitForApproval() bool {
	return r.ReturnStatus == RMARequested
}

// CanShip returns true if the RMA can be marked as shipped (in transit).
func (r *ReturnOrder) CanShip() bool {
	return r.ReturnStatus == RMAApproved
}

func (ReturnOrder) TableName() string { return "oms.oms_return_orders" }

// ReturnOrderDetail represents a line item in an RMA.
// Table: oms.oms_return_order_details
type ReturnOrderDetail struct {
	ID                uuid.UUID        `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID          uuid.UUID        `gorm:"type:uuid;not null"`
	ReturnOrderID     uuid.UUID        `gorm:"type:uuid;not null"`
	SalesOrderDetailID *uuid.UUID      `gorm:"type:uuid;column:sales_order_detail_id"`
	ProductID         uuid.UUID        `gorm:"type:uuid;not null"`
	OrderedQty        float64          `gorm:"type:numeric(18,4);default:0"`
	ShippedQty        float64          `gorm:"type:numeric(18,4);default:0"`
	ReturnedQty       float64          `gorm:"type:numeric(18,4);not null;column:return_qty"`
	ReceivedQty        float64          `gorm:"type:numeric(18,4);default:0"`
	AcceptedQty       float64          `gorm:"type:numeric(18,4);default:0"`
	RejectedQty       float64          `gorm:"type:numeric(18,4);default:0"`
	DispositionCode   *DispositionCode `gorm:"type:smallint"`
	ReasonCode        *ReasonCode      `gorm:"type:smallint"`
	ReturnCondition   *ReturnCondition `gorm:"type:smallint"`
	LineStatus        LineStatus       `gorm:"type:smallint;default:0"`
}

func (ReturnOrderDetail) TableName() string { return "oms.oms_return_order_details" }

// ---- ReturnOrderNote ---------------------------------------------------

type ReturnOrderNote struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID      uuid.UUID  `gorm:"type:uuid;not null"`
	ReturnOrderID uuid.UUID  `gorm:"type:uuid;not null"`
	NoteType      string     `gorm:"type:varchar(30);not null;default:'GENERAL'"`
	Content       string     `gorm:"type:text;not null"`
	CreatedBy     *uuid.UUID `gorm:"type:uuid"`
	CreatedAt     time.Time  `gorm:"type:timestamptz;default:now()"`
}

func (ReturnOrderNote) TableName() string { return "oms.oms_return_order_notes" }

// ---- ReturnStatusHistory -----------------------------------------------

type ReturnStatusHistory struct {
	ID            uuid.UUID    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID      uuid.UUID    `gorm:"type:uuid;not null"`
	ReturnOrderID uuid.UUID    `gorm:"type:uuid;not null"`
	OldStatus     *RMALifecycle `gorm:"type:smallint"`
	NewStatus     RMALifecycle   `gorm:"type:smallint;not null"`
	Remarks       string       `gorm:"type:text"`
	ChangedBy     *uuid.UUID   `gorm:"type:uuid"`
	ChangedAt     time.Time    `gorm:"type:timestamptz;default:now()"`
}

func (ReturnStatusHistory) TableName() string { return "oms.oms_return_status_history" }
