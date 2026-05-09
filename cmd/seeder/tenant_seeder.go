package main

import (
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/shared/domain"
)

// SeedTenants creates the super tenant and demo tenants.
func SeedTenants() map[string]*domain.Tenant {
	db := dbManager.Core()

	// Ensure schemas exist (if not handled by migrations)
	db.Exec("CREATE SCHEMA IF NOT EXISTS shared;")
	db.AutoMigrate(&domain.Tenant{})

	// Pre-defined UUIDs for deterministic seeding
	platformID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	frozenID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	steelID := uuid.MustParse("22222222-2222-2222-2222-222222222222")

	tenants := []domain.Tenant{
		{
			ID:         platformID,
			TenantCode: "PLATFORM",
			TenantName: "WMS Super Platform",
			TenantType: 0, // Super Tenant
			IsActive:   true,
		},
		{
			ID:         frozenID,
			TenantCode: "FROZEN",
			TenantName: "Frozen Food Company",
			TenantType: 1, // Enterprise
			IsActive:   true,
		},
		{
			ID:         steelID,
			TenantCode: "STEEL",
			TenantName: "Steel Manufacturing Company",
			TenantType: 1, // Enterprise
			IsActive:   true,
		},
	}

	for _, t := range tenants {
		// Use OnConflict to avoid duplicates on re-runs
		if err := db.Save(&t).Error; err != nil {
			log_.Error("failed to seed tenant", zap.String("tenant", t.TenantCode), zap.Error(err))
		}
	}

	log_.Info("seeded 3 tenants")

	return map[string]*domain.Tenant{
		"PLATFORM": &tenants[0],
		"FROZEN":   &tenants[1],
		"STEEL":    &tenants[2],
	}
}
