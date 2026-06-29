// Package database provides a multi-database connection manager for the WMS platform.
// It manages four logical PostgreSQL databases: Core, Platform, IAM, and AuditLog.
package database

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/rifqyar/wms-backend/configs"
)

// DBKey identifies which logical database to use.
type DBKey string

const (
	DBCore     DBKey = "core"
	DBPlatform DBKey = "platform"
	DBIAM      DBKey = "iam"
	DBAuditLog DBKey = "auditlog"
)

// Manager holds all active database connections.
type Manager struct {
	connections map[DBKey]*gorm.DB
	log         *zap.Logger
}

// NewManager creates and opens all configured database connections.
// It applies connection pooling and verifies connectivity with a ping.
func NewManager(cfg configs.DatabasesConfig, log *zap.Logger) (*Manager, error) {
	m := &Manager{
		connections: make(map[DBKey]*gorm.DB, 4),
		log:         log,
	}

	dbConfigs := map[DBKey]configs.DatabaseConfig{
		DBCore:     cfg.Core,
		DBPlatform: cfg.Platform,
		DBIAM:      cfg.IAM,
		DBAuditLog: cfg.AuditLog,
	}

	for key, dbCfg := range dbConfigs {
		db, err := openWithRetry(dbCfg, log, 5)
		if err != nil {
			return nil, fmt.Errorf("database[%s]: %w", key, err)
		}
		m.connections[key] = db
		log.Info("database connected", zap.String("db", string(key)), zap.String("name", dbCfg.Name))
	}

	return m, nil
}

// DB returns the *gorm.DB connection for the specified database key.
func (m *Manager) DB(key DBKey) *gorm.DB {
	db, ok := m.connections[key]
	if !ok {
		panic(fmt.Sprintf("database manager: unknown DB key: %s", key))
	}
	return db
}

// Core returns the WMS Core database connection.
func (m *Manager) Core() *gorm.DB { return m.DB(DBCore) }

// Platform returns the WMS Platform database connection.
func (m *Manager) Platform() *gorm.DB { return m.DB(DBPlatform) }

// IAM returns the WMS IAM database connection.
func (m *Manager) IAM() *gorm.DB { return m.DB(DBIAM) }

// AuditLog returns the WMS AuditLog database connection.
func (m *Manager) AuditLog() *gorm.DB { return m.DB(DBAuditLog) }

// Ping checks the health of all database connections.
func (m *Manager) Ping(ctx context.Context) map[DBKey]error {
	results := make(map[DBKey]error, len(m.connections))
	for key, db := range m.connections {
		sqlDB, err := db.DB()
		if err != nil {
			results[key] = err
			continue
		}
		results[key] = sqlDB.PingContext(ctx)
	}
	return results
}

// Close gracefully closes all database connections.
func (m *Manager) Close() {
	for key, db := range m.connections {
		sqlDB, err := db.DB()
		if err != nil {
			m.log.Warn("close db: get sql.DB failed", zap.String("db", string(key)))
			continue
		}
		if err := sqlDB.Close(); err != nil {
			m.log.Warn("close db: failed", zap.String("db", string(key)), zap.Error(err))
		}
	}
}

// openWithRetry attempts to open a PostgreSQL connection with exponential backoff.
func openWithRetry(cfg configs.DatabaseConfig, log *zap.Logger, maxAttempts int) (*gorm.DB, error) {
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
			// Connection pool settings.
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
				log.Info("database pool configured",
					zap.String("database", cfg.Name),
					zap.Bool("pgbouncer", cfg.UsePgBouncer),
					zap.Int("max_open_conns", maxOpenConns),
					zap.Int("max_idle_conns", maxIdleConns),
					zap.Duration("conn_max_lifetime", connMaxLifetime),
					zap.Duration("conn_max_idle_time", connMaxIdleTime),
				)
				return db, nil
			} else {
				err = pingErr
			}
		}

		log.Warn("database connection attempt failed, retrying",
			zap.Int("attempt", attempt),
			zap.Int("max", maxAttempts),
			zap.Duration("wait", wait),
		)
		time.Sleep(wait)
		wait *= 2
	}

	return nil, fmt.Errorf("failed to connect after %d attempts: %w", maxAttempts, err)
}
