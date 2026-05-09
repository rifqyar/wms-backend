package database

import (
	"time"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/rifqyar/wms-backend/configs"
)

// OpenPostgresDB membuka koneksi ke PostgreSQL menggunakan GORM
// dengan implementasi exponential backoff retry dan connection pooling.
func OpenPostgresDB(cfg configs.DatabaseConfig, log *zap.Logger, maxAttempts int) (*gorm.DB, error) {
	gormCfg := &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	}

	var db *gorm.DB
	var err error

	wait := 500 * time.Millisecond
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		db, err = gorm.Open(postgres.Open(cfg.DSN()), gormCfg)
		if err == nil {
			sqlDB, sqlErr := db.DB()
			if sqlErr != nil {
				return nil, sqlErr
			}

			// Tuning Connection Pool (Standar Enterprise)
			sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
			sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
			sqlDB.SetConnMaxLifetime(1 * time.Hour)
			sqlDB.SetConnMaxIdleTime(30 * time.Minute)

			log.Info("Successfully connected to PostgreSQL", zap.Int("attempt", attempt))
			return db, nil
		}

		log.Warn("Failed to connect to PostgreSQL, retrying...",
			zap.Int("attempt", attempt),
			zap.Error(err),
			zap.Duration("wait", wait),
		)

		time.Sleep(wait)
		wait *= 2 // Exponential backoff
	}

	return nil, err
}
