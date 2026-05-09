package domain

import (
	"time"

	"github.com/google/uuid"
)

// ReturnOrder represents a customer return.
// Table: oms.oms_return_orders
type ReturnOrder struct {
	ID           uuid.UUID    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID     uuid.UUID    `gorm:"type:uuid;not null"`
	ReturnNo     string       `gorm:"type:varchar(50);not null"`
	SalesOrderID *uuid.UUID   `gorm:"type:uuid"`
	CustomerID   uuid.UUID    `gorm:"type:uuid;not null"`
	ReturnStatus ReturnStatus `gorm:"type:smallint;default:0"`
	ReturnReason string       `gorm:"type:text"`
	CreatedBy    *uuid.UUID   `gorm:"type:uuid"`
	CreatedAt    time.Time    `gorm:"type:timestamptz;default:now()"`

	Details []ReturnOrderDetail `gorm:"foreignKey:ReturnOrderID"`
}

func (ReturnOrder) TableName() string { return "oms.oms_return_orders" }

// ReturnOrderDetail represents a line in a return order.
// Table: oms.oms_return_order_details
type ReturnOrderDetail struct {
	ID                  uuid.UUID        `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID            uuid.UUID        `gorm:"type:uuid;not null"`
	ReturnOrderID       uuid.UUID        `gorm:"type:uuid;not null"`
	SalesOrderDetailID  *uuid.UUID       `gorm:"type:uuid"`
	ProductID           uuid.UUID        `gorm:"type:uuid;not null"`
	ReturnQty           float64          `gorm:"type:numeric(18,4);not null"`
	ReceivedQty         float64          `gorm:"type:numeric(18,4);default:0"`
	ReturnCondition     *ReturnCondition `gorm:"type:smallint"`
	LineStatus          LineStatus       `gorm:"type:smallint;default:0"`
}

func (ReturnOrderDetail) TableName() string { return "oms.oms_return_order_details" }
