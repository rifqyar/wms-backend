// Package cache provides a Redis-backed cache abstraction for the WMS platform.
package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/rifqyar/wms-backend/configs"
	"go.uber.org/zap"
)

// ErrCacheMiss is returned when a key is not found in the cache.
var ErrCacheMiss = errors.New("cache: key not found")

// Cache defines the caching interface.
type Cache interface {
	Get(ctx context.Context, key string, dest any) error
	Set(ctx context.Context, key string, value any, ttl time.Duration) error
	Delete(ctx context.Context, keys ...string) error
	Exists(ctx context.Context, key string) (bool, error)
	Flush(ctx context.Context, pattern string) error
}

// RedisCache implements Cache using Redis.
type RedisCache struct {
	client *redis.Client
	log    *zap.Logger
}

// NewRedisClient creates and pings a new Redis client connection.
func NewRedisClient(cfg configs.RedisConfig, log *zap.Logger) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr(),
		Password: cfg.Password,
		DB:       cfg.DB,
		PoolSize: cfg.PoolSize,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis: ping failed: %w", err)
	}

	log.Info("redis connected", zap.String("addr", cfg.Addr()))
	return client, nil
}

// NewRedisCache creates a new RedisCache.
func NewRedisCache(client *redis.Client, log *zap.Logger) *RedisCache {
	return &RedisCache{client: client, log: log}
}

// Get retrieves a JSON-encoded value from Redis and unmarshals it into dest.
func (c *RedisCache) Get(ctx context.Context, key string, dest any) error {
	val, err := c.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return ErrCacheMiss
	}
	if err != nil {
		return fmt.Errorf("cache get [%s]: %w", key, err)
	}
	return json.Unmarshal([]byte(val), dest)
}

// Set serializes value as JSON and stores it in Redis with the given TTL.
func (c *RedisCache) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("cache set marshal [%s]: %w", key, err)
	}
	if err := c.client.Set(ctx, key, data, ttl).Err(); err != nil {
		return fmt.Errorf("cache set [%s]: %w", key, err)
	}
	return nil
}

// Delete removes one or more keys from Redis.
func (c *RedisCache) Delete(ctx context.Context, keys ...string) error {
	if err := c.client.Del(ctx, keys...).Err(); err != nil {
		return fmt.Errorf("cache delete: %w", err)
	}
	return nil
}

// Exists checks whether a key is present in Redis.
func (c *RedisCache) Exists(ctx context.Context, key string) (bool, error) {
	n, err := c.client.Exists(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("cache exists [%s]: %w", key, err)
	}
	return n > 0, nil
}

// Flush deletes all keys matching a glob pattern (use with caution in production).
func (c *RedisCache) Flush(ctx context.Context, pattern string) error {
	var cursor uint64
	for {
		keys, next, err := c.client.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return err
		}
		if len(keys) > 0 {
			if err := c.client.Del(ctx, keys...).Err(); err != nil {
				return err
			}
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
	return nil
}

// ---- Cache Key Builders ------------------------------------------------

// Key constructs a namespaced cache key: "wms:{tenant}:{module}:{id}"
func Key(tenant, module, id string) string {
	return fmt.Sprintf("wms:%s:%s:%s", tenant, module, id)
}
