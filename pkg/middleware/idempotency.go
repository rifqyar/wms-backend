package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// responseBodyWriter captures the response body and status code.
type responseBodyWriter struct {
	gin.ResponseWriter
	body       *bytes.Buffer
	statusCode int
}

func (w *responseBodyWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w *responseBodyWriter) WriteHeader(statusCode int) {
	w.statusCode = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

// IdempotencyCacheEntry represents a cached HTTP response.
type IdempotencyCacheEntry struct {
	StatusCode int    `json:"status_code"`
	Body       []byte `json:"body"`
	Headers    map[string][]string `json:"headers"`
}

// Idempotency returns a gin.HandlerFunc that enforces idempotent requests.
// It uses the "Idempotency-Key" header to identify unique requests.
// This requires a Redis client.
func Idempotency(redisClient *redis.Client, expiration time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Only POST/PUT/PATCH/DELETE should be idempotent
		if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodOptions {
			c.Next()
			return
		}

		idempotencyKey := c.GetHeader("Idempotency-Key")
		if idempotencyKey == "" {
			c.Next()
			return
		}

		ctx := context.Background()
		cacheKey := "idempotency:" + idempotencyKey

		// 1. Check if the key exists
		cached, err := redisClient.Get(ctx, cacheKey).Bytes()
		if err == nil && len(cached) > 0 {
			// Cache hit: deserialize and return the cached response
			var entry IdempotencyCacheEntry
			if err := json.Unmarshal(cached, &entry); err == nil {
				for k, values := range entry.Headers {
					for _, v := range values {
						c.Writer.Header().Add(k, v)
					}
				}
				c.Writer.Header().Set("X-Idempotency-Hit", "true")
				c.Data(entry.StatusCode, "application/json", entry.Body)
				c.Abort()
				return
			}
		} else if err == redis.Nil {
			// To prevent race conditions on the same key, we set a temporary processing flag.
			// A true locking mechanism (like Redsync) is better, but SetNX is sufficient here.
			locked, err := redisClient.SetNX(ctx, cacheKey+":lock", "processing", expiration).Result()
			if err != nil || !locked {
				c.JSON(http.StatusConflict, gin.H{"error": "Concurrent request with same idempotency key is processing"})
				c.Abort()
				return
			}
		}

		// Clean up the lock when done
		defer redisClient.Del(ctx, cacheKey+":lock")

		// 2. Wrap the ResponseWriter to capture the output
		wb := &responseBodyWriter{
			ResponseWriter: c.Writer,
			body:           bytes.NewBufferString(""),
			statusCode:     http.StatusOK, // Default to 200
		}
		c.Writer = wb

		// 3. Process the request
		c.Next()

		// 4. Cache the response if it was successful (2xx or 4xx, but maybe not 5xx)
		if wb.statusCode >= 200 && wb.statusCode < 500 {
			entry := IdempotencyCacheEntry{
				StatusCode: wb.statusCode,
				Body:       wb.body.Bytes(),
				Headers:    wb.Header().Clone(),
			}

			// We don't cache internal server errors
			if entryBytes, err := json.Marshal(entry); err == nil {
				_ = redisClient.Set(ctx, cacheKey, entryBytes, expiration).Err()
			}
		}
	}
}
