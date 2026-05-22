package main

// Run the whole package (not main.go alone): from repo root, `go run ./cmd/seeder/`.

import (
	"log"
	"os"
	"strings"

	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/configs"
	"github.com/rifqyar/wms-backend/internal/infrastructure/database"
	"github.com/rifqyar/wms-backend/pkg/logger"
)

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

	resetData := strings.EqualFold(os.Getenv("SEED_RESET"), "true") ||
		strings.EqualFold(os.Getenv("SEED_RESET"), "1") ||
		strings.EqualFold(os.Getenv("RESET_DATA"), "true") ||
		strings.EqualFold(os.Getenv("RESET_DATA"), "1")

	log_.Info("starting master-data seeder...", zap.Bool("reset_data", resetData))

	log_.Info("--- Applying migrations ---")
	if err := dbManager.RunMigrations(); err != nil {
		log_.Fatal("failed to apply migrations", zap.Error(err))
	}

	orderAccessOnly := strings.EqualFold(os.Getenv("SEED_ORDER_ACCESS_ONLY"), "true") ||
		strings.EqualFold(os.Getenv("SEED_ORDER_ACCESS_ONLY"), "1")
	if orderAccessOnly {
		log_.Info("--- Seeding OMS order access only ---")
		if err := SeedOrderAccessOnly(); err != nil {
			log_.Fatal("failed to seed OMS order access", zap.Error(err))
		}
		log_.Info("OMS order access seed completed successfully!")
		return
	}

	if resetData {
		log_.Info("--- Resetting all application data ---")
		if err := ResetAllData(); err != nil {
			log_.Fatal("failed to reset application data", zap.Error(err))
		}
	} else {
		log_.Info("--- Skipping reset; idempotent seed only ---")
	}

	log_.Info("--- Seeding master data only ---")
	if _, err := SeedMasterData(); err != nil {
		log_.Fatal("failed to seed master data", zap.Error(err))
	}

	log_.Info("Master data reset and seed completed successfully!")
}
