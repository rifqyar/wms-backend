package main

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	inv_domain "github.com/rifqyar/wms-backend/internal/inventory/domain"
	master_domain "github.com/rifqyar/wms-backend/internal/master/domain"
	shared_domain "github.com/rifqyar/wms-backend/internal/shared/domain"
)

// SeedInventory generates opening balances and historical movements.
func SeedInventory(tenants map[string]*shared_domain.Tenant, warehouses map[string]*shared_domain.Warehouse, products map[string]*master_domain.Product) {
	db := dbManager.Core()

	db.Exec("CREATE SCHEMA IF NOT EXISTS inventory;")
	db.AutoMigrate(&inv_domain.InventoryStatusRecord{}, &inv_domain.InventoryBalance{}, &inv_domain.InventoryMovement{}, &inv_domain.InventoryReservation{})

	// 1. Default Statuses
	db.Where("id = 1").FirstOrCreate(&inv_domain.InventoryStatusRecord{ID: 1, StatusCode: "AVAILABLE", StatusName: "Available", IsAvailable: true})
	db.Where("id = 2").FirstOrCreate(&inv_domain.InventoryStatusRecord{ID: 2, StatusCode: "DAMAGED", StatusName: "Damaged", IsAvailable: false})
	db.Where("id = 3").FirstOrCreate(&inv_domain.InventoryStatusRecord{ID: 3, StatusCode: "QUARANTINE", StatusName: "Quarantine", IsAvailable: false})

	// 2. SAFE GUARDS: Pastikan semua data master di map tidak nil sebelum dipanggil!
	frozenTenant, ok := tenants["FROZEN"]
	if !ok || frozenTenant == nil {
		log_.Error("SafeGuard: Tenant FROZEN tidak ditemukan!")
		return
	}
	steelTenant, ok := tenants["STEEL"]
	if !ok || steelTenant == nil {
		log_.Error("SafeGuard: Tenant STEEL tidak ditemukan!")
		return
	}
	frozenWH, ok := warehouses["FROZEN"]
	if !ok || frozenWH == nil {
		log_.Error("SafeGuard: Warehouse FROZEN tidak ditemukan!")
		return
	}
	steelWH, ok := warehouses["STEEL"]
	if !ok || steelWH == nil {
		log_.Error("SafeGuard: Warehouse STEEL tidak ditemukan!")
		return
	}
	chicken, ok := products["CHICKEN"]
	if !ok || chicken == nil {
		log_.Error("SafeGuard: Product CHICKEN tidak ditemukan!")
		return
	}
	beef, ok := products["BEEF"]
	if !ok || beef == nil {
		log_.Error("SafeGuard: Product BEEF tidak ditemukan!")
		return
	}
	steelBeam, ok := products["STEEL_BEAM"]
	if !ok || steelBeam == nil {
		log_.Error("SafeGuard: Product STEEL_BEAM tidak ditemukan!")
		return
	}

	// 3. Tarik Storage Bins
	var coldStorageBin, steelStorageBin shared_domain.BinLocation
	if err := db.Where("bin_code = ? AND warehouse_id = ?", "A1-R1-L1-P1", frozenWH.ID).First(&coldStorageBin).Error; err != nil {
		log_.Error("SafeGuard: Bin A1-R1-L1-P1 belum dibuat di database!")
		return
	}
	if err := db.Where("bin_code = ? AND warehouse_id = ?", "YARD-A1", steelWH.ID).First(&steelStorageBin).Error; err != nil {
		log_.Error("SafeGuard: Bin YARD-A1 belum dibuat di database!")
		return
	}

	expiryStr := "2026-12-31T00:00:00Z"
	expiryDate, _ := time.Parse(time.RFC3339, expiryStr)

	// 4. Eksekusi Create Stock (Aman dari Nil Pointer)
	createStock(db, frozenTenant.ID, frozenWH.ID, chicken.ID, coldStorageBin.ID, "BATCH-2026-001", "N/A", 1500.0, &expiryDate)
	createStock(db, frozenTenant.ID, frozenWH.ID, beef.ID, coldStorageBin.ID, "BATCH-2026-002", "N/A", 800.0, &expiryDate)
	createStock(db, steelTenant.ID, steelWH.ID, steelBeam.ID, steelStorageBin.ID, "BATCH-STEEL-01", "SERIAL-BEAM-0001", 1.0, nil)

	log_.Info("seeded inventory opening balances safely")
}

func createStock(db *gorm.DB, tenantID, whID, prodID, binID uuid.UUID, batchNo, serialNo string, qty float64, expiry *time.Time) {
	var stock inv_domain.InventoryBalance
	// Cek apakah opening balance ini udah pernah dibuat
	err := db.Where("tenant_id = ? AND warehouse_id = ? AND product_id = ? AND bin_location_id = ? AND batch_no = ? AND serial_no = ?",
		tenantID, whID, prodID, binID, batchNo, serialNo).First(&stock).Error

	if err != nil {
		stock = inv_domain.InventoryBalance{
			TenantID:        tenantID,
			WarehouseID:     whID,
			ProductID:       prodID,
			BinLocationID:   binID,
			InventoryStatus: 1, // Available
			BatchNo:         batchNo,
			SerialNo:        serialNo,
			QtyOnHand:       qty,
			QtyAvailable:    qty,
			QtyAllocated:    0,
			ExpiryDate:      expiry,
			UpdatedAt:       time.Now().UTC(),
		}
		db.Create(&stock)

		// Pakai constructor NewInventoryMovement biar presisi sama struct lu
		move := inv_domain.NewInventoryMovement(
			tenantID,
			whID,
			prodID,
			uuid.New(), // ReferenceID
			"MOV-OPEN-"+uuid.NewString()[:8],
			inv_domain.MovementType(10), // 10 = Opening Balance
			inv_domain.ReferenceType(4), // 4 = Adjustment / System
			nil,
			binID,
			1, // InventoryStatus (Available)
			batchNo,
			serialNo,
			qty,
			"PCS",
			time.Now().UTC(),
			nil, // CreatedBy
		)
		db.Create(move)
	}
}
