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
		db, err = gorm.Open(postgres.New(postgres.Config{
			DSN:                  cfg.DSN(),
			PreferSimpleProtocol: cfg.UsePgBouncer,
		}), gormCfg)
		if err == nil {
			sqlDB, sqlErr := db.DB()
			if sqlErr != nil {
				return nil, sqlErr
			}

			// Tuning Connection Pool (Standar Enterprise)
			maxOpenConns := cfg.MaxOpenConns
			if maxOpenConns <= 0 {
				maxOpenConns = 2
			}
			maxIdleConns := cfg.MaxIdleConns
			if maxIdleConns < 0 {
				maxIdleConns = 0
			}
			if maxIdleConns > maxOpenConns {
				maxIdleConns = maxOpenConns
			}
			connMaxLifetime := cfg.ConnMaxLifetime
			if connMaxLifetime <= 0 {
				connMaxLifetime = 30 * time.Minute
			}
			connMaxIdleTime := cfg.ConnMaxIdleTime
			if connMaxIdleTime <= 0 {
				connMaxIdleTime = 5 * time.Minute
			}

			sqlDB.SetMaxOpenConns(maxOpenConns)
			sqlDB.SetMaxIdleConns(maxIdleConns)
			sqlDB.SetConnMaxLifetime(connMaxLifetime)
			sqlDB.SetConnMaxIdleTime(connMaxIdleTime)

			if pingErr := sqlDB.Ping(); pingErr == nil {
				log.Info("Successfully connected to PostgreSQL",
					zap.Int("attempt", attempt),
					zap.Bool("pgbouncer", cfg.UsePgBouncer),
					zap.Int("max_open_conns", maxOpenConns),
					zap.Int("max_idle_conns", maxIdleConns),
				)
				return db, nil
			} else {
				err = pingErr
			}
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
