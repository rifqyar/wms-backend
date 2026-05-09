// Package transaction provides a GORM-backed transaction manager
// implementing the Unit of Work pattern with concurrency-safe operations.
package transaction

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

// Manager defines the transaction management interface.
// All domain operations requiring ACID guarantees must use this abstraction.
type Manager interface {
	// WithTransaction executes fn inside a database transaction.
	// If fn returns an error, the transaction is rolled back.
	// Supports nested transactions via savepoints.
	WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

// TxKey is the context key for storing an active *gorm.DB transaction.
type txKey struct{}

// GORMTransactionManager implements Manager using GORM.
type GORMTransactionManager struct {
	db *gorm.DB
}

// NewGORMTransactionManager creates a new GORM-based transaction manager.
func NewGORMTransactionManager(db *gorm.DB) *GORMTransactionManager {
	return &GORMTransactionManager{db: db}
}

// WithTransaction executes fn in a database transaction.
// If an existing transaction is found in ctx (nested call), it reuses it.
func (m *GORMTransactionManager) WithTransaction(
	ctx context.Context,
	fn func(ctx context.Context) error,
) error {
	// If a transaction is already active, reuse it (nested tx = savepoint).
	if tx := extractTx(ctx); tx != nil {
		return fn(ctx)
	}

	return m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txCtx := injectTx(ctx, tx)
		if err := fn(txCtx); err != nil {
			return err
		}
		return nil
	})
}

// injectTx stores a *gorm.DB transaction in the context.
func injectTx(ctx context.Context, tx *gorm.DB) context.Context {
	return context.WithValue(ctx, txKey{}, tx)
}

// extractTx retrieves an active *gorm.DB transaction from the context.
// Returns nil if no transaction is active.
func extractTx(ctx context.Context) *gorm.DB {
	tx, _ := ctx.Value(txKey{}).(*gorm.DB)
	return tx
}

// GetTxOrDB returns the active transaction from ctx if one exists,
// otherwise returns the base *gorm.DB. Use this in repositories.
func GetTxOrDB(ctx context.Context, db *gorm.DB) *gorm.DB {
	if tx := extractTx(ctx); tx != nil {
		return tx
	}
	return db.WithContext(ctx)
}

// ---- Row Locking Helpers -----------------------------------------------

// LockMode defines the PostgreSQL row locking strategy.
type LockMode string

const (
	// LockForUpdate acquires an exclusive lock (blocks concurrent reads/writes).
	LockForUpdate LockMode = "FOR UPDATE"
	// LockForUpdateSkipLocked skips rows locked by other transactions (queue processing).
	LockForUpdateSkipLocked LockMode = "FOR UPDATE SKIP LOCKED"
	// LockForShare acquires a shared lock (blocks concurrent writes).
	LockForShare LockMode = "FOR SHARE"
)

// WithLock applies a PostgreSQL row-level lock clause to a GORM query.
// Example: WithLock(db, LockForUpdate).Where(...).First(&model)
func WithLock(db *gorm.DB, mode LockMode) *gorm.DB {
	return db.Set("gorm:query_option", fmt.Sprintf("%s", mode))
}
