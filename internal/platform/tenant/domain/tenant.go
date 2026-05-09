package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Tenant merepresentasikan perusahaan/klien di dalam sistem SaaS.
// Mapping ke tabel: shared_tenants (di wms_core)
type Tenant struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantCode string    `gorm:"column:tenant_code;type:varchar(30);not null;uniqueIndex"`
	TenantName string    `gorm:"column:tenant_name;type:varchar(100);not null"`
	TenantType int16     `gorm:"column:tenant_type;type:smallint;not null;default:1"`
	IsActive   bool      `gorm:"column:is_active;type:boolean;not null;default:true"`
	CreatedAt  time.Time `gorm:"column:created_at;type:timestamptz;not null;default:now()"`
}

// TableName overrides the table name used by GORM.
func (Tenant) TableName() string {
	return "shared_tenants"
}

// Repository mendefinisikan kontrak untuk operasi data Tenant.
type Repository interface {
	FindByID(ctx context.Context, id uuid.UUID) (*Tenant, error)
	FindByCode(ctx context.Context, code string) (*Tenant, error)
}
