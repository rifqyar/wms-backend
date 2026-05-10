package transaction

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// Bikin nama type dan constant unik khusus buat UnitOfWork biar ga bentrok
// sama file manager.go di package yang sama.
type uowContextKey string

const uowTxKey uowContextKey = "uow_gorm_tx_key"

// UnitOfWork mendefinisikan interface untuk mengeksekusi sekumpulan operasi
// dalam satu database transaction.
type UnitOfWork interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

// gormUnitOfWork adalah implementasi UnitOfWork menggunakan GORM.
type gormUnitOfWork struct {
	db *gorm.DB
}

// NewGormUnitOfWork membuat instance baru dari gormUnitOfWork.
func NewGormUnitOfWork(db *gorm.DB) UnitOfWork {
	return &gormUnitOfWork{db: db}
}

// Do mengeksekusi function `fn` di dalam sebuah database transaction dengan auto-retry.
func (u *gormUnitOfWork) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	const maxRetries = 3
	var err error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		err = u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			// Simpan object transaction (tx) ke dalam context dengan key baru
			txCtx := context.WithValue(ctx, uowTxKey, tx)

			// Eksekusi fungsi bisnis lu
			if txErr := fn(txCtx); txErr != nil {
				return txErr
			}

			// Jika sukses, GORM akan otomatis melakukan Commit
			return nil
		})

		if err == nil {
			return nil // Success
		}

		// Check for serialization (40001) or deadlock (40P01) errors
		errStr := err.Error()
		if strings.Contains(errStr, "SQLSTATE 40001") || strings.Contains(errStr, "SQLSTATE 40P01") || strings.Contains(errStr, "deadlock detected") || strings.Contains(errStr, "could not serialize access") {
			if attempt < maxRetries {
				// Exponential backoff: 50ms, 100ms, 200ms
				backoff := time.Duration(50*(1<<attempt)) * time.Millisecond
				time.Sleep(backoff)
				continue
			}
		}

		// If it's not a retryable error or max retries exceeded, break and return
		return fmt.Errorf("transaction failed: %w", err)
	}

	return err
}

// GetTx mengekstrak instance GORM db/transaction dari context.
// Ini nanti dipanggil di layer Repository lu biar bisa lanjutin query dari transaksi yang sama.
func GetTx(ctx context.Context, defaultDB *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(uowTxKey).(*gorm.DB); ok {
		return tx
	}
	return defaultDB
}
