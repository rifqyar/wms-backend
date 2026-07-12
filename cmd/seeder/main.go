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

	seedMode := strings.ToLower(strings.TrimSpace(os.Getenv("SEED_MODE")))
	if seedMode == "" {
		seedMode = "base"
	}
	resetData := envBool("SEED_RESET") || envBool("RESET_DATA")

	log_.Info("starting seeder...", zap.String("mode", seedMode), zap.Bool("reset_data", resetData))

	if resetData {
		log_.Info("--- Pre-resetting application data before migrations ---")
		if err := ResetAllData(); err != nil {
			log_.Fatal("failed to pre-reset application data", zap.Error(err))
		}
	}

	log_.Info("--- Applying migrations ---")
	if err := dbManager.RunMigrations(); err != nil {
		log_.Fatal("failed to apply migrations", zap.Error(err))
	}

	orderAccessOnly := envBool("SEED_ORDER_ACCESS_ONLY")
	if orderAccessOnly {
		log_.Info("--- Seeding OMS order access only ---")
		if err := SeedOrderAccessOnly(); err != nil {
			log_.Fatal("failed to seed OMS order access", zap.Error(err))
		}
		log_.Info("OMS order access seed completed successfully!")
		return
	}

	if resetData {
		log_.Info("--- Resetting all application data after migrations ---")
		if err := ResetAllData(); err != nil {
			log_.Fatal("failed to reset application data", zap.Error(err))
		}
	} else {
		log_.Info("--- Skipping reset; idempotent seed only ---")
	}

	switch seedMode {
	case "base":
		log_.Info("--- Seeding base data ---")
		if _, err := SeedBaseData(); err != nil {
			log_.Fatal("failed to seed base data", zap.Error(err))
		}
	case "users":
		log_.Info("--- Seeding users ---")
		data, err := SeedBaseData()
		if err != nil {
			log_.Fatal("failed to seed base data before users", zap.Error(err))
		}
		if err := SeedUserData(data); err != nil {
			log_.Fatal("failed to seed users", zap.Error(err))
		}
	case "demo":
		log_.Info("--- Seeding demo data ---")
		data, err := SeedBaseData()
		if err != nil {
			log_.Fatal("failed to seed base data before demo", zap.Error(err))
		}
		if err := SeedDemoData(data); err != nil {
			log_.Fatal("failed to seed demo data", zap.Error(err))
		}
	case "all":
		log_.Info("--- Seeding base, users, and demo data ---")
		if _, err := SeedMasterData(); err != nil {
			log_.Fatal("failed to seed all data", zap.Error(err))
		}
	default:
		log_.Fatal("unsupported SEED_MODE", zap.String("mode", seedMode))
	}

	log_.Info("Seeder completed successfully!", zap.String("mode", seedMode))
}

func envBool(key string) bool {
	return strings.EqualFold(os.Getenv(key), "true") ||
		strings.EqualFold(os.Getenv(key), "1") ||
		strings.EqualFold(os.Getenv(key), "yes")
}
