package main

import (
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/shared/domain"
)

func SeedWarehouses(tenants map[string]*domain.Tenant) map[string]*domain.Warehouse {
	db := dbManager.Core()

	db.AutoMigrate(&domain.Warehouse{}, &domain.BinLocation{})

	result := make(map[string]*domain.Warehouse)

	// Warehouses
	coldWH := createWarehouse(db, tenants["FROZEN"].ID, "WH-COLD-01", "Jakarta Cold Storage", "Asia/Jakarta", 1)
	steelWH := createWarehouse(db, tenants["STEEL"].ID, "WH-STEEL-01", "Cikarang Steel Yard", "Asia/Jakarta", 1)

	result["FROZEN"] = coldWH
	result["STEEL"] = steelWH

	// Bins for Cold WH
	createBin(db, coldWH.TenantID, coldWH.ID, "RCV-01", "Receiving", 1)
	createBin(db, coldWH.TenantID, coldWH.ID, "A1-R1-L1-P1", "Storage", 2)
	createBin(db, coldWH.TenantID, coldWH.ID, "A1-R1-L1-P2", "Storage", 2)
	createBin(db, coldWH.TenantID, coldWH.ID, "STG-01", "Staging", 3)

	// Bins for Steel WH
	createBin(db, steelWH.TenantID, steelWH.ID, "YARD-RCV", "Receiving", 1)
	createBin(db, steelWH.TenantID, steelWH.ID, "YARD-A1", "Storage", 2)

	log_.Info("seeded warehouses and bins safely")
	return result
}

func createWarehouse(db *gorm.DB, tenantID uuid.UUID, code, name, tz string, whType int16) *domain.Warehouse {
	var wh domain.Warehouse
	if err := db.Where("warehouse_code = ? AND tenant_id = ?", code, tenantID).First(&wh).Error; err != nil {
		wh = domain.Warehouse{
			ID:            uuid.New(),
			TenantID:      tenantID,
			WarehouseCode: code,
			WarehouseName: name,
			Timezone:      tz,
			WarehouseType: whType,
			IsActive:      true,
		}
		db.Create(&wh)
	}
	return &wh
}

func createBin(db *gorm.DB, tenantID, whID uuid.UUID, code, name string, binType int16) *domain.BinLocation {
	var bin domain.BinLocation
	if err := db.Where("bin_code = ? AND warehouse_id = ?", code, whID).First(&bin).Error; err != nil {
		bin = domain.BinLocation{
			ID:          uuid.New(),
			TenantID:    tenantID,
			WarehouseID: whID,
			BinCode:     code,
			BinType:     binType,
			IsPickable:  binType == 2,
			IsActive:    true,
		}
		db.Create(&bin)
	}
	return &bin
}
