package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Timeout aborts the request with 503 Service Unavailable if the handler
// does not complete within the specified duration.
func Timeout(d time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), d)
		defer cancel()

		// Replace the request context with the timeout-aware version.
		c.Request = c.Request.WithContext(ctx)

		finished := make(chan struct{}, 1)
		go func() {
			c.Next()
			finished <- struct{}{}
		}()

		select {
		case <-finished:
			// Handler completed in time.
		case <-ctx.Done():
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"success": false,
				"message": "request timeout",
			})
			c.Abort()
		}
	}
}
