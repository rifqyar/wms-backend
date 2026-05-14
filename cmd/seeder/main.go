package main

// Run the whole package (not main.go alone): from repo root, `go run ./cmd/seeder/`.

import (
	"log"
	"os"

	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/configs"
	"github.com/rifqyar/wms-backend/internal/infrastructure/database"
	"github.com/rifqyar/wms-backend/pkg/logger"
)

// Global DB manager reference
var dbManager *database.Manager
var log_ *zap.Logger

func main() {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "./configs"
	}

	cfg, err := configs.Load(configPath)
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	log_, err = logger.New("debug", "console")
	if err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}
	defer func() { _ = log_.Sync() }()

	dbManager, err = database.NewManager(cfg.Databases, log_)
	if err != nil {
		log_.Fatal("failed to initialize database manager", zap.Error(err))
	}

	log_.Info("starting enterprise seeder...")

	// 1. Seed Tenants
	log_.Info("--- Seeding Tenants ---")
	tenants := SeedTenants()

	// 2. Seed Users & Auth
	log_.Info("--- Seeding Users & Auth ---")
	SeedUsersAndAuth(tenants)

	// 3. Seed Warehouses
	log_.Info("--- Seeding Warehouses ---")
	warehouses := SeedWarehouses(tenants)

	// 3b. Seed Suppliers (master.ms_suppliers — idempotent, UUID from DB default)
	log_.Info("--- Seeding Suppliers ---")
	SeedSuppliers(tenants)

	// 4. Seed Products
	log_.Info("--- Seeding Products ---")
	products := SeedProducts(tenants)

	// 5. Seed Inventory
	log_.Info("--- Seeding Inventory ---")
	SeedInventory(tenants, warehouses, products)

	// 6. Seed OMS & WMS flows
	log_.Info("--- Seeding OMS & WMS ---")
	SeedOrders(tenants, warehouses, products)

	// 7. Seed Forms Master Data
	log_.Info("--- Seeding Forms ---")
	SeedForms(tenants)

	log_.Info("Seeding completed successfully!")
}
