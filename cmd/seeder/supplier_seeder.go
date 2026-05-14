package main

import (
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/master/domain"
	shared "github.com/rifqyar/wms-backend/internal/shared/domain"
)

// seedSupplierRow inserts one supplier if (tenant_id, supplier_code) does not exist yet.
// ID is omitted so PostgreSQL DEFAULT gen_random_uuid() on master.ms_suppliers applies.
func seedSupplierRow(db *gorm.DB, tenantID uuid.UUID, supplierCode, supplierName string) {
	var existing domain.Supplier
	if err := db.Where("tenant_id = ? AND supplier_code = ?", tenantID, supplierCode).First(&existing).Error; err == nil {
		return
	}
	row := domain.Supplier{
		TenantID:     tenantID,
		SupplierCode: supplierCode,
		SupplierName: supplierName,
		IsActive:     true,
	}
	if err := db.Omit("ID").Create(&row).Error; err != nil {
		log_.Warn("supplier seed skipped",
			zap.String("supplier_code", supplierCode),
			zap.String("tenant_id", tenantID.String()),
			zap.Error(err),
		)
	}
}

// SeedSuppliers adds realistic Indonesian supplier master data per business tenant.
// Re-runs are safe: UNIQUE (tenant_id, supplier_code) + existence check prevent duplicates.
func SeedSuppliers(tenants map[string]*shared.Tenant) {
	db := dbManager.Core()
	db.Exec("CREATE SCHEMA IF NOT EXISTS master;")
	if err := db.AutoMigrate(&domain.Supplier{}); err != nil {
		log_.Warn("supplier AutoMigrate", zap.Error(err))
	}

	type pair struct{ code, name string }

	// --- FROZEN: cold chain & protein distributors ---
	for _, p := range []pair{
		{"FRZ-SEED-01", "PT Indoguna Utama"},
		{"FRZ-SEED-02", "PT Charoen Pokphand Indonesia"},
		{"FRZ-SEED-03", "PT Fajar Mas Murni"},
		{"FRZ-SEED-04", "PT Berdikari Booku"},
	} {
		seedSupplierRow(db, tenants["FROZEN"].ID, p.code, p.name)
	}

	// --- STEEL: mills & distributors ---
	for _, p := range []pair{
		{"STL-SEED-01", "PT Krakatau Steel (Persero) Tbk"},
		{"STL-SEED-02", "PT Gunung Garuda"},
		{"STL-SEED-03", "PT Lion Metal Works"},
		{"STL-SEED-04", "PT Gunung Raja Paksi Tbk"},
	} {
		seedSupplierRow(db, tenants["STEEL"].ID, p.code, p.name)
	}

	// --- INDOFOOD: ingredients & co-manufacturing ---
	for _, p := range []pair{
		{"IND-SEED-01", "PT Salim Ivomas Pratama Tbk"},
		{"IND-SEED-02", "PT Primarasa Indonesia"},
		{"IND-SEED-03", "PT Sarimelati Kencana"},
		{"IND-SEED-04", "PT Tapioka Kung Li"},
	} {
		seedSupplierRow(db, tenants["INDOFOOD"].ID, p.code, p.name)
	}

	// --- UNILEVER: chemicals & contract manufacturing ---
	for _, p := range []pair{
		{"UNI-SEED-01", "PT Ogawa Indonesia"},
		{"UNI-SEED-02", "PT Harris Tsamara"},
		{"UNI-SEED-03", "PT Manggala Gelora Perkasa"},
		{"UNI-SEED-04", "PT Unilever Oleochemical Indonesia"},
	} {
		seedSupplierRow(db, tenants["UNILEVER"].ID, p.code, p.name)
	}

	// --- KALBE: pharma raw materials & tolling ---
	for _, p := range []pair{
		{"KLB-SEED-01", "PT Darya Varia Laboratoria"},
		{"KLB-SEED-02", "PT Pyridam Farma Tbk"},
		{"KLB-SEED-03", "PT Dexa Medica"},
		{"KLB-SEED-04", "PT Kimia Farma Tbk"},
	} {
		seedSupplierRow(db, tenants["KALBE"].ID, p.code, p.name)
	}

	// --- GGRM: tobacco leaf & packaging ---
	for _, p := range []pair{
		{"GGR-SEED-01", "PT Bentoel Internasional Investama Tbk"},
		{"GGR-SEED-02", "PT Nojorono Tobacco International"},
		{"GGR-SEED-03", "PT Gelora Djaja"},
		{"GGR-SEED-04", "PT Bukit Muria Jaya"},
	} {
		seedSupplierRow(db, tenants["GGRM"].ID, p.code, p.name)
	}

	log_.Info("seeded suppliers (idempotent, DB-generated UUIDs)")
}
