package main

import (
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/shared/domain"
)

// SeedWarehouses creates the demo warehouses and bin locations.
func SeedWarehouses(tenants map[string]*domain.Tenant) map[string]*domain.Warehouse {
	db := dbManager.Core()

	db.AutoMigrate(
		&domain.Warehouse{},
		&domain.BinLocation{},
	)

	// Warehouses
	coldWH := &domain.Warehouse{
		ID:            uuid.New(),
		TenantID:      tenants["FROZEN"].ID,
		WarehouseCode: "WH-COLD-01",
		WarehouseName: "Jakarta Cold Storage",
		Timezone:      "Asia/Jakarta",
		WarehouseType: 1,
		IsActive:      true,
	}

	steelWH := &domain.Warehouse{
		ID:            uuid.New(),
		TenantID:      tenants["STEEL"].ID,
		WarehouseCode: "WH-STEEL-01",
		WarehouseName: "Cikarang Steel Yard",
		Timezone:      "Asia/Jakarta",
		WarehouseType: 1,
		IsActive:      true,
	}

	db.Save(coldWH)
	db.Save(steelWH)

	// Bins for Cold WH
	createBin(coldWH.TenantID, coldWH.ID, "RCV-01", "Receiving", 1)
	createBin(coldWH.TenantID, coldWH.ID, "A1-R1-L1-P1", "Storage", 2)
	createBin(coldWH.TenantID, coldWH.ID, "A1-R1-L1-P2", "Storage", 2)
	createBin(coldWH.TenantID, coldWH.ID, "STG-01", "Staging", 3)

	// Bins for Steel WH
	createBin(steelWH.TenantID, steelWH.ID, "YARD-RCV", "Receiving", 1)
	createBin(steelWH.TenantID, steelWH.ID, "ZONE-A", "Storage", 2)
	createBin(steelWH.TenantID, steelWH.ID, "YARD-SHP", "Shipping", 3)

	log_.Info("seeded 2 warehouses and bins")

	return map[string]*domain.Warehouse{
		"COLD":  coldWH,
		"STEEL": steelWH,
	}
}

func createBin(tenantID, whID uuid.UUID, code, desc string, binType int16) {
	db := dbManager.Core()
	bin := &domain.BinLocation{
		ID:          uuid.New(),
		TenantID:    tenantID,
		WarehouseID: whID,
		BinCode:     code,
		BinType:     binType,
		IsPickable:  binType == 2,
		IsActive:    true,
	}
	db.Save(bin)
}
