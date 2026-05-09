package main

import (
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	inv_domain "github.com/rifqyar/wms-backend/internal/inventory/domain"
	master_domain "github.com/rifqyar/wms-backend/internal/master/domain"
	shared_domain "github.com/rifqyar/wms-backend/internal/shared/domain"
)

// SeedInventory generates opening balances and historical movements.
func SeedInventory(
	tenants map[string]*shared_domain.Tenant,
	warehouses map[string]*shared_domain.Warehouse,
	products map[string]*master_domain.Product,
) {
	db := dbManager.Core()

	db.Exec("CREATE SCHEMA IF NOT EXISTS inventory;")
	db.AutoMigrate(
		&inv_domain.InventoryStatusRecord{},
		&inv_domain.InventoryBalance{},
		&inv_domain.InventoryMovement{},
		&inv_domain.InventoryReservation{},
	)

	// --- Ensure default inventory statuses exist ---
	db.Save(&inv_domain.InventoryStatusRecord{ID: 1, StatusCode: "AVAILABLE", StatusName: "Available", IsAvailable: true})
	db.Save(&inv_domain.InventoryStatusRecord{ID: 2, StatusCode: "DAMAGED", StatusName: "Damaged", IsAvailable: false})
	db.Save(&inv_domain.InventoryStatusRecord{ID: 3, StatusCode: "QUARANTINE", StatusName: "Quarantine", IsAvailable: false})

	// --- Get Storage Bins ---
	var coldStorageBin, steelStorageBin shared_domain.BinLocation
	db.Where("warehouse_id = ? AND bin_type = 2", warehouses["COLD"].ID).First(&coldStorageBin)
	db.Where("warehouse_id = ? AND bin_type = 2", warehouses["STEEL"].ID).First(&steelStorageBin)

	// --- Frozen Food Inventory (FEFO tracked) ---
	expiryChicken := time.Now().AddDate(0, 3, 0) // Expires in 3 months
	createStock(
		tenants["FROZEN"].ID, warehouses["COLD"].ID, products["CHICKEN"].ID, coldStorageBin.ID,
		"BATCH-CHICKEN-2026-05", "", 1500.0, &expiryChicken,
	)

	expiryBeef := time.Now().AddDate(0, 6, 0) // Expires in 6 months
	createStock(
		tenants["FROZEN"].ID, warehouses["COLD"].ID, products["BEEF"].ID, coldStorageBin.ID,
		"BATCH-BEEF-2026-05", "", 800.0, &expiryBeef,
	)

	// --- Steel Yard Inventory (Serial tracked) ---
	// Steel beams are serial tracked, meaning qty=1 per serial.
	createStock(
		tenants["STEEL"].ID, warehouses["STEEL"].ID, products["STEEL_BEAM"].ID, steelStorageBin.ID,
		"BATCH-STEEL-01", "SERIAL-BEAM-0001", 1.0, nil,
	)
	createStock(
		tenants["STEEL"].ID, warehouses["STEEL"].ID, products["STEEL_BEAM"].ID, steelStorageBin.ID,
		"BATCH-STEEL-01", "SERIAL-BEAM-0002", 1.0, nil,
	)

	log_.Info("seeded inventory opening balances")
}

func createStock(
	tenantID, whID, prodID, binID uuid.UUID,
	batchNo, serialNo string, qty float64, expiry *time.Time,
) {
	dbTx := dbManager.Core()
	stock := &inv_domain.InventoryBalance{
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

	if err := dbTx.Save(stock).Error; err != nil {
		log_.Error("failed to seed inventory balance", zap.Error(err))
	}

	// Create initial movement (simulating opening balance)
	move := &inv_domain.InventoryMovement{
		ID:            uuid.New(),
		TenantID:      tenantID,
		WarehouseID:   whID,
		MovementNo:    "MOV-OPENING-" + uuid.NewString()[:8],
		MovementType:  10, // Opening Balance
		MovementDate:  time.Now().UTC(),
		ProductID:     prodID,
		TargetBinID:   &binID,
		BatchNo:       batchNo,
		SerialNo:      serialNo,
		Qty:           qty,
		UOM:           "PCS",
		ReferenceType: 99, // System Adjustment
		ReferenceID:   uuid.Nil,
	}

	if err := dbTx.Save(move).Error; err != nil {
		log_.Error("failed to seed inventory movement", zap.Error(err))
	}
}
