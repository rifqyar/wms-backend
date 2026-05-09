package cache

import (
	"context"
	"time"
)

// Cache mendefinisikan kontrak untuk operasi caching.
// Membantu abstraksi agar domain tidak terikat langsung dengan implementasi Redis.
type Caching interface {
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Get(ctx context.Context, key string, dest interface{}) error
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) (bool, error)
	Close() error
}
