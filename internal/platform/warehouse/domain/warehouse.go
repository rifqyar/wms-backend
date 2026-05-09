package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Warehouse merepresentasikan gudang fisik atau logis milik sebuah Tenant.
// Mapping ke tabel: shared_warehouses (di wms_core)
type Warehouse struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID      uuid.UUID `gorm:"column:tenant_id;type:uuid;not null;uniqueIndex:idx_tenant_whcode"`
	WarehouseCode string    `gorm:"column:warehouse_code;type:varchar(30);not null;uniqueIndex:idx_tenant_whcode"`
	WarehouseName string    `gorm:"column:warehouse_name;type:varchar(100);not null"`
	Timezone      string    `gorm:"column:timezone;type:varchar(50);not null;default:'UTC'"`
	WarehouseType int16     `gorm:"column:warehouse_type;type:smallint;not null;default:1"`
	IsActive      bool      `gorm:"column:is_active;type:boolean;not null;default:true"`
	CreatedAt     time.Time `gorm:"column:created_at;type:timestamptz;not null;default:now()"`
}

// TableName overrides the table name used by GORM.
func (Warehouse) TableName() string {
	return "shared_warehouses"
}

// Repository mendefinisikan kontrak untuk operasi data Warehouse.
type Repository interface {
	FindByID(ctx context.Context, tenantID, id uuid.UUID) (*Warehouse, error)
	FindByTenant(ctx context.Context, tenantID uuid.UUID) ([]Warehouse, error)
}
