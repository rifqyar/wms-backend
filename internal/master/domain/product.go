package domain

import (
	"time"

	"github.com/google/uuid"
)

// ProductCategory is a hierarchical product classification.
// Table: master.ms_product_categories
type ProductCategory struct {
	ID                 uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID           uuid.UUID `gorm:"type:uuid;not null"`
	CategoryCode       string    `gorm:"type:varchar(50);not null"`
	CategoryName       string    `gorm:"type:varchar(100);not null"`
	IndustryModuleCode string    `gorm:"type:varchar(50)"`
	CreatedAt          time.Time `gorm:"type:timestamptz;default:now()"`

	Attributes []CategoryAttribute `gorm:"foreignKey:CategoryID"`
}

func (ProductCategory) TableName() string { return "master.ms_product_categories" }

// CategoryAttribute defines a dynamic attribute for a product category.
// Table: master.ms_category_attributes
type CategoryAttribute struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID        uuid.UUID `gorm:"type:uuid;not null"`
	CategoryID      uuid.UUID `gorm:"type:uuid;not null"`
	AttributeName   string    `gorm:"type:varchar(100);not null"`
	FieldType       FieldType `gorm:"type:smallint;not null"`
	IsRequired      bool      `gorm:"default:false"`
	ValidationRules []byte    `gorm:"type:jsonb"`
	SortOrder       int       `gorm:"default:0"`
}

func (CategoryAttribute) TableName() string { return "master.ms_category_attributes" }

// Product represents a master SKU definition.
// Table: master.ms_products
type Product struct {
	ID                uuid.UUID         `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID          uuid.UUID         `gorm:"type:uuid;not null"`
	CategoryID        uuid.UUID         `gorm:"type:uuid;not null"`
	SKUCode           string            `gorm:"type:varchar(50);not null"`
	SKUName           string            `gorm:"type:varchar(200);not null"`
	UOM               string            `gorm:"type:varchar(20);not null"`
	TrackingType      TrackingType      `gorm:"type:smallint;not null;default:0"`
	InventoryStrategy InventoryStrategy `gorm:"type:smallint;not null;default:1"`
	ProductAttributes []byte            `gorm:"type:jsonb"`
	SearchableData    string            `gorm:"type:tsvector"`
	IsActive          bool              `gorm:"default:true"`
	CreatedAt         time.Time         `gorm:"type:timestamptz;default:now()"`
}

func (Product) TableName() string { return "master.ms_products" }

// Customer represents a customer master record.
// Table: master.ms_customers
type Customer struct {
	ID               uuid.UUID    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID    `gorm:"type:uuid;not null"`
	CustomerCode     string       `gorm:"type:varchar(50);not null"`
	CustomerName     string       `gorm:"type:varchar(100);not null"`
	Address          string       `gorm:"type:text"`
	Phone            string       `gorm:"type:varchar(30)"`
	Email            string       `gorm:"type:varchar(100)"`
	CustomerType     CustomerType `gorm:"type:smallint;default:1"`
	InternalTenantID *uuid.UUID   `gorm:"type:uuid"`
	ExtensionData    []byte       `gorm:"type:jsonb"`
	IsActive         bool         `gorm:"default:true"`
	CreatedAt        time.Time    `gorm:"type:timestamptz;default:now()"`
}

func (Customer) TableName() string { return "master.ms_customers" }

// Supplier represents a supplier/vendor master record.
// Table: master.ms_suppliers
type Supplier struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID  `gorm:"type:uuid;not null"`
	SupplierCode     string     `gorm:"type:varchar(50);not null"`
	SupplierName     string     `gorm:"type:varchar(100);not null"`
	Address          string     `gorm:"type:text"`
	Phone            string     `gorm:"type:varchar(30)"`
	Email            string     `gorm:"type:varchar(100)"`
	InternalTenantID *uuid.UUID `gorm:"type:uuid"`
	ExtensionData    []byte     `gorm:"type:jsonb"`
	IsActive         bool       `gorm:"default:true"`
	CreatedAt        time.Time  `gorm:"type:timestamptz;default:now()"`
}

func (Supplier) TableName() string { return "master.ms_suppliers" }

// Carrier represents a logistics carrier master record.
// Table: master.ms_carriers
type Carrier struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID      uuid.UUID `gorm:"type:uuid;not null"`
	CarrierCode   string    `gorm:"type:varchar(50);not null"`
	CarrierName   string    `gorm:"type:varchar(100);not null"`
	VehicleType   string    `gorm:"type:varchar(50)"`
	ExtensionData []byte    `gorm:"type:jsonb"`
	IsActive      bool      `gorm:"default:true"`
	CreatedAt     time.Time `gorm:"type:timestamptz;default:now()"`
}

func (Carrier) TableName() string { return "master.ms_carriers" }
