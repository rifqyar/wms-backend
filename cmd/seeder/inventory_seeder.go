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
	indofoodTenant, ok := tenants["INDOFOOD"]
	if !ok || indofoodTenant == nil {
		log_.Error("SafeGuard: Tenant INDOFOOD tidak ditemukan!")
		return
	}
	unileverTenant, ok := tenants["UNILEVER"]
	if !ok || unileverTenant == nil {
		log_.Error("SafeGuard: Tenant UNILEVER tidak ditemukan!")
		return
	}
	kalbeTenant, ok := tenants["KALBE"]
	if !ok || kalbeTenant == nil {
		log_.Error("SafeGuard: Tenant KALBE tidak ditemukan!")
		return
	}
	ggrmTenant, ok := tenants["GGRM"]
	if !ok || ggrmTenant == nil {
		log_.Error("SafeGuard: Tenant GGRM tidak ditemukan!")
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
	indofoodWH, ok := warehouses["INDOFOOD"]
	if !ok || indofoodWH == nil {
		log_.Error("SafeGuard: Warehouse INDOFOOD tidak ditemukan!")
		return
	}
	unileverWH, ok := warehouses["UNILEVER"]
	if !ok || unileverWH == nil {
		log_.Error("SafeGuard: Warehouse UNILEVER tidak ditemukan!")
		return
	}
	kalbeWH, ok := warehouses["KALBE"]
	if !ok || kalbeWH == nil {
		log_.Error("SafeGuard: Warehouse KALBE tidak ditemukan!")
		return
	}
	ggrmWH, ok := warehouses["GGRM"]
	if !ok || ggrmWH == nil {
		log_.Error("SafeGuard: Warehouse GGRM tidak ditemukan!")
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
	indomie, ok := products["INDOMIE"]
	if !ok || indomie == nil {
		log_.Error("SafeGuard: Product INDOMIE tidak ditemukan!")
		return
	}
	luxSoap, ok := products["LUX_SOAP"]
	if !ok || luxSoap == nil {
		log_.Error("SafeGuard: Product LUX_SOAP tidak ditemukan!")
		return
	}
	paracetamol, ok := products["PARACETAMOL"]
	if !ok || paracetamol == nil {
		log_.Error("SafeGuard: Product PARACETAMOL tidak ditemukan!")
		return
	}
	ggrmSurya, ok := products["GGRM_SURYA"]
	if !ok || ggrmSurya == nil {
		log_.Error("SafeGuard: Product GGRM_SURYA tidak ditemukan!")
		return
	}

	// 3. Tarik Storage Bins
	var coldStorageBin, steelStorageBin, indofoodStorageBin, unileverStorageBin, kalbeStorageBin, ggrmStorageBin shared_domain.BinLocation
	if err := db.Where("bin_code = ? AND warehouse_id = ?", "A1-R1-L1-P1", frozenWH.ID).First(&coldStorageBin).Error; err != nil {
		log_.Error("SafeGuard: Bin A1-R1-L1-P1 belum dibuat di database!")
		return
	}
	if err := db.Where("bin_code = ? AND warehouse_id = ?", "YARD-A1", steelWH.ID).First(&steelStorageBin).Error; err != nil {
		log_.Error("SafeGuard: Bin YARD-A1 belum dibuat di database!")
		return
	}
	if err := db.Where("bin_code = ? AND warehouse_id = ?", "IND-A1-R1", indofoodWH.ID).First(&indofoodStorageBin).Error; err != nil {
		log_.Error("SafeGuard: Bin IND-A1-R1 belum dibuat di database!")
		return
	}
	if err := db.Where("bin_code = ? AND warehouse_id = ?", "UNI-B1-R1", unileverWH.ID).First(&unileverStorageBin).Error; err != nil {
		log_.Error("SafeGuard: Bin UNI-B1-R1 belum dibuat di database!")
		return
	}
	if err := db.Where("bin_code = ? AND warehouse_id = ?", "KLB-C1-R1", kalbeWH.ID).First(&kalbeStorageBin).Error; err != nil {
		log_.Error("SafeGuard: Bin KLB-C1-R1 belum dibuat di database!")
		return
	}
	if err := db.Where("bin_code = ? AND warehouse_id = ?", "GGRM-D1-R1", ggrmWH.ID).First(&ggrmStorageBin).Error; err != nil {
		log_.Error("SafeGuard: Bin GGRM-D1-R1 belum dibuat di database!")
		return
	}

	expiryStr := "2026-12-31T00:00:00Z"
	expiryDate, _ := time.Parse(time.RFC3339, expiryStr)
	expiryDate2027 := expiryDate.AddDate(1, 0, 0)
	expiryDate2028 := expiryDate.AddDate(2, 0, 0)

	// 4. Eksekusi Create Stock (Aman dari Nil Pointer)
	createStock(db, frozenTenant.ID, frozenWH.ID, chicken.ID, coldStorageBin.ID, "BATCH-2026-001", "N/A", 1500.0, &expiryDate)
	createStock(db, frozenTenant.ID, frozenWH.ID, beef.ID, coldStorageBin.ID, "BATCH-2026-002", "N/A", 800.0, &expiryDate)
	createStock(db, steelTenant.ID, steelWH.ID, steelBeam.ID, steelStorageBin.ID, "BATCH-STEEL-01", "SERIAL-BEAM-0001", 1.0, nil)

	createStock(db, indofoodTenant.ID, indofoodWH.ID, indomie.ID, indofoodStorageBin.ID, "BATCH-INDO-001", "N/A", 5000.0, &expiryDate2027)
	createStock(db, indofoodTenant.ID, indofoodWH.ID, indomie.ID, indofoodStorageBin.ID, "BATCH-INDO-002", "N/A", 3000.0, &expiryDate2027)

	createStock(db, unileverTenant.ID, unileverWH.ID, luxSoap.ID, unileverStorageBin.ID, "BATCH-UNI-001", "N/A", 2000.0, &expiryDate2028)

	createStock(db, kalbeTenant.ID, kalbeWH.ID, paracetamol.ID, kalbeStorageBin.ID, "BATCH-KLB-001", "N/A", 10000.0, &expiryDate2028)

	createStock(db, ggrmTenant.ID, ggrmWH.ID, ggrmSurya.ID, ggrmStorageBin.ID, "BATCH-GGRM-001", "N/A", 4000.0, &expiryDate2027)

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
