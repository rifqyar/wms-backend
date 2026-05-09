package transaction

import (
	"context"
	"fmt"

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

// Do mengeksekusi function `fn` di dalam sebuah database transaction.
func (u *gormUnitOfWork) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	// Memulai GORM Transaction
	return u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Simpan object transaction (tx) ke dalam context dengan key baru
		txCtx := context.WithValue(ctx, uowTxKey, tx)

		// Eksekusi fungsi bisnis lu
		if err := fn(txCtx); err != nil {
			// Jika error, GORM akan otomatis melakukan Rollback
			return fmt.Errorf("transaction failed, rolling back: %w", err)
		}

		// Jika sukses, GORM akan otomatis melakukan Commit
		return nil
	})
}

// GetTx mengekstrak instance GORM db/transaction dari context.
// Ini nanti dipanggil di layer Repository lu biar bisa lanjutin query dari transaksi yang sama.
func GetTx(ctx context.Context, defaultDB *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(uowTxKey).(*gorm.DB); ok {
		return tx
	}
	return defaultDB
}
