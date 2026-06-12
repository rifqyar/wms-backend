package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	PortalTypeCustomer = "CUSTOMER"
	PortalTypeSupplier = "SUPPLIER"
)

// PortalAccountBinding links an IAM user to the only external party account
// they may access through self-service portal APIs.
type PortalAccountBinding struct {
	UserID     uuid.UUID  `gorm:"type:uuid;primaryKey"`
	TenantID   uuid.UUID  `gorm:"type:uuid;not null;index"`
	PortalType string     `gorm:"type:varchar(20);not null;index"`
	CustomerID *uuid.UUID `gorm:"type:uuid"`
	SupplierID *uuid.UUID `gorm:"type:uuid"`
	CreatedAt  time.Time  `gorm:"type:timestamptz;default:now()"`
	UpdatedAt  time.Time  `gorm:"type:timestamptz;default:now()"`
}

func (PortalAccountBinding) TableName() string { return "identity.portal_account_bindings" }

func (b *PortalAccountBinding) IsCustomerPortal() bool {
	return b != nil && b.PortalType == PortalTypeCustomer && b.CustomerID != nil
}

func (b *PortalAccountBinding) IsSupplierPortal() bool {
	return b != nil && b.PortalType == PortalTypeSupplier && b.SupplierID != nil
}
