package main

import (
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/shared/domain"
)

func SeedTenants() map[string]*domain.Tenant {
	db := dbManager.Core()

	db.Exec("CREATE SCHEMA IF NOT EXISTS shared;")
	db.AutoMigrate(&domain.Tenant{})

	platformID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	frozenID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	steelID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	indofoodID := uuid.MustParse("33333333-3333-3333-3333-333333333333")
	unileverID := uuid.MustParse("44444444-4444-4444-4444-444444444444")
	kalbeID := uuid.MustParse("55555555-5555-5555-5555-555555555555")
	ggrmID := uuid.MustParse("66666666-6666-6666-6666-666666666666")

	tenantData := []domain.Tenant{
		{ID: platformID, TenantCode: "PLATFORM", TenantName: "WMS Super Platform", TenantType: 0, IsActive: true},
		{ID: frozenID, TenantCode: "FROZEN", TenantName: "Frozen Food Company", TenantType: 1, IsActive: true},
		{ID: steelID, TenantCode: "STEEL", TenantName: "Steel Manufacturing Corp", TenantType: 1, IsActive: true},
		{ID: indofoodID, TenantCode: "INDOFOOD", TenantName: "PT Indofood Sukses Makmur Tbk", TenantType: 1, IsActive: true},
		{ID: unileverID, TenantCode: "UNILEVER", TenantName: "PT Unilever Indonesia Tbk", TenantType: 1, IsActive: true},
		{ID: kalbeID, TenantCode: "KALBE", TenantName: "PT Kalbe Farma Tbk", TenantType: 1, IsActive: true},
		{ID: ggrmID, TenantCode: "GGRM", TenantName: "PT Gudang Garam Tbk", TenantType: 1, IsActive: true},
	}

	result := make(map[string]*domain.Tenant)

	for _, t := range tenantData {
		var existing domain.Tenant
		// Cek biar nggak duplikat
		if err := db.Where("tenant_code = ?", t.TenantCode).First(&existing).Error; err != nil {
			db.Create(&t)
			result[t.TenantCode] = &t
		} else {
			result[existing.TenantCode] = &existing
		}
	}

	log_.Info("seeded tenants safely")
	return result
}
