package domain

import (
	"time"

	"github.com/google/uuid"
)

// OrderStatusHistory records order state transitions for auditing.
// Table: oms.oms_order_status_histories
type OrderStatusHistory struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID     uuid.UUID  `gorm:"type:uuid;not null"`
	SalesOrderID uuid.UUID  `gorm:"type:uuid;not null"`
	OldStatus    *int16     `gorm:"type:smallint"`
	NewStatus    int16      `gorm:"type:smallint;not null"`
	Remarks      string     `gorm:"type:text"`
	ChangedBy    *uuid.UUID `gorm:"type:uuid"`
	ChangedAt    time.Time  `gorm:"type:timestamptz;default:now()"`
}

func (OrderStatusHistory) TableName() string { return "oms.oms_order_status_histories" }

// OrderHold represents a hold placed on an order preventing fulfillment.
// Table: oms.oms_order_holds
type OrderHold struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID       uuid.UUID  `gorm:"type:uuid;not null"`
	SalesOrderID   uuid.UUID  `gorm:"type:uuid;not null"`
	HoldType       HoldType   `gorm:"type:smallint;not null"`
	HoldReason     string     `gorm:"type:text"`
	PreviousStatus *int16     `gorm:"type:smallint"`
	ReleasedBy     *uuid.UUID `gorm:"type:uuid"`
	ReleasedAt     *time.Time `gorm:"type:timestamptz"`
	ReleaseReason  string     `gorm:"type:text"`
	CreatedAt      time.Time  `gorm:"type:timestamptz;default:now()"`
}

func (OrderHold) TableName() string { return "oms.oms_order_holds" }

// IsActive returns true if the hold has not been released.
func (h *OrderHold) IsActive() bool {
	return h.ReleasedAt == nil
}

// OrderEvent records domain events for an order (event sourcing support).
// Table: oms.oms_order_events
type OrderEvent struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID     uuid.UUID `gorm:"type:uuid;not null"`
	SalesOrderID uuid.UUID `gorm:"type:uuid;not null"`
	EventType    string    `gorm:"type:varchar(100)"`
	EventPayload []byte    `gorm:"type:jsonb"`
	CreatedAt    time.Time `gorm:"type:timestamptz;default:now()"`
}

func (OrderEvent) TableName() string { return "oms.oms_order_events" }
