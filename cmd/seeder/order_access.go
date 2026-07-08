package main

import (
	"fmt"

	iam_domain "github.com/rifqyar/wms-backend/internal/iam/domain"
	shared_domain "github.com/rifqyar/wms-backend/internal/shared/domain"
)

// SeedOrderAccessOnly seeds IAM permissions, roles, and users for OMS order
// work without touching product/demo master data.
func SeedOrderAccessOnly() error {
	data, err := loadExistingTenantWarehouseData()
	if err != nil {
		return err
	}
	return seedIAMMaster(data, false)
}

func loadExistingTenantWarehouseData() (*seededData, error) {
	data := &seededData{
		Tenants:    map[string]*shared_domain.Tenant{},
		Warehouses: map[string]map[string]*shared_domain.Warehouse{},
		Roles:      map[string]map[string]*iam_domain.Role{},
		Users:      map[string]*iam_domain.User{},
	}

	var tenants []shared_domain.Tenant
	if err := dbManager.Core().
		Where("is_active = ?", true).
		Order("tenant_code ASC").
		Find(&tenants).Error; err != nil {
		return nil, fmt.Errorf("load tenants: %w", err)
	}
	for idx := range tenants {
		data.Tenants[tenants[idx].TenantCode] = &tenants[idx]
	}

	var warehouses []shared_domain.Warehouse
	if err := dbManager.Core().
		Where("is_active = ?", true).
		Order("warehouse_code ASC").
		Find(&warehouses).Error; err != nil {
		return nil, fmt.Errorf("load warehouses: %w", err)
	}
	for idx := range warehouses {
		warehouse := &warehouses[idx]
		var tenantCode string
		for code, tenant := range data.Tenants {
			if tenant.ID == warehouse.TenantID {
				tenantCode = code
				break
			}
		}
		if tenantCode == "" {
			continue
		}
		if data.Warehouses[tenantCode] == nil {
			data.Warehouses[tenantCode] = map[string]*shared_domain.Warehouse{}
		}
		data.Warehouses[tenantCode][warehouse.WarehouseCode] = warehouse
	}

	return data, nil
}
