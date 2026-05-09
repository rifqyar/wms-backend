// Package shared provides the base repository with tenant-scoped query building.
package shared

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
)

// BaseRepository provides tenant-scoped query helpers for all GORM repositories.
// Every query automatically filters by tenant_id to enforce data isolation.
type BaseRepository struct {
	db *gorm.DB
}

// NewBaseRepository creates a BaseRepository with the given *gorm.DB.
func NewBaseRepository(db *gorm.DB) BaseRepository {
	return BaseRepository{db: db}
}

// DB returns a tenant-scoped *gorm.DB query builder.
// It automatically applies the tenant_id filter and respects active transactions.
func (r *BaseRepository) DB(ctx context.Context) *gorm.DB {
	tenantID := TenantIDFrom(ctx)
	if tenantID.IsZero() {
		// In worker contexts, tenant filtering is not applied globally.
		return transaction.GetTxOrDB(ctx, r.db)
	}
	return transaction.GetTxOrDB(ctx, r.db).Where("tenant_id = ?", tenantID.String())
}

// DBWithWarehouse returns a GORM query scoped to both tenant_id and warehouse_id.
func (r *BaseRepository) DBWithWarehouse(ctx context.Context) *gorm.DB {
	q := r.DB(ctx)
	if wid := WarehouseIDFrom(ctx); !wid.IsZero() {
		q = q.Where("warehouse_id = ?", wid.String())
	}
	return q
}

// DBRaw returns a bare context-aware *gorm.DB without tenant scoping.
// Use only for platform-level queries that span tenants (superadmin only).
func (r *BaseRepository) DBRaw(ctx context.Context) *gorm.DB {
	return transaction.GetTxOrDB(ctx, r.db)
}

// CheckTenantOwnership verifies that a record belongs to the expected tenant.
// Returns an error if there is a mismatch to prevent cross-tenant data access.
func CheckTenantOwnership(recordTenantID, claimedTenantID TenantID) error {
	if recordTenantID != claimedTenantID {
		return fmt.Errorf("tenant isolation violation: record belongs to tenant %q, not %q",
			recordTenantID, claimedTenantID)
	}
	return nil
}
