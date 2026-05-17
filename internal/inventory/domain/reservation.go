package domain

import (
	"time"

	"github.com/google/uuid"
)

// InventoryReservation represents a hold on stock for a specific document.
// Reservations are created BEFORE physical allocation to guarantee stock
// availability and prevent overselling (reservation-first strategy).
//
// Table: inventory.inv_inventory_reservations
type InventoryReservation struct {
	ID                 uuid.UUID          `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID           uuid.UUID          `gorm:"type:uuid;not null"`
	WarehouseID        uuid.UUID          `gorm:"type:uuid;not null"`
	ProductID          uuid.UUID          `gorm:"type:uuid;not null"`
	SourceDocumentType SourceDocumentType `gorm:"type:smallint;not null"`
	SourceDocumentID   uuid.UUID          `gorm:"type:uuid;not null"`
	SourceBinID        *uuid.UUID         `gorm:"type:uuid"`
	QtyReserved        float64            `gorm:"type:numeric(18,4);not null"`
	BatchNo            string             `gorm:"type:varchar(50);not null;default:''"`
	SerialNo           string             `gorm:"type:varchar(100);not null;default:''"`
	ExpiryDate         *time.Time         `gorm:"type:date"`
	CreatedBy          *uuid.UUID         `gorm:"type:uuid"`
	CreatedAt          time.Time          `gorm:"type:timestamptz;default:now()"`
}

// TableName sets the schema-qualified GORM table name.
func (InventoryReservation) TableName() string { return "inventory.inv_inventory_reservations" }

// NewReservation creates a new inventory reservation.
func NewReservation(
	tenantID, warehouseID, productID, sourceDocID uuid.UUID,
	docType SourceDocumentType,
	qty float64,
	batchNo, serialNo string,
	expiryDate *time.Time,
	createdBy *uuid.UUID,
) *InventoryReservation {
	return &InventoryReservation{
		ID:                 uuid.New(),
		TenantID:           tenantID,
		WarehouseID:        warehouseID,
		ProductID:          productID,
		SourceDocumentType: docType,
		SourceDocumentID:   sourceDocID,
		QtyReserved:        qty,
		BatchNo:            batchNo,
		SerialNo:           serialNo,
		ExpiryDate:         expiryDate,
		CreatedBy:          createdBy,
		CreatedAt:          time.Now().UTC(),
	}
}
