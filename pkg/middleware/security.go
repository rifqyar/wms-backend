package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"golang.org/x/time/rate"
)

// SecurityHeaders sets enterprise-grade secure HTTP response headers.
// Includes XSS, clickjacking, content-type sniffing, and HSTS protection.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Content-Security-Policy", "default-src 'self'")
		c.Header("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		c.Header("Strict-Transport-Security", "max-age=63072000; includeSubDomains; preload")
		c.Header("Cache-Control", "no-store")
		c.Header("Pragma", "no-cache")
		c.Next()
	}
}

// CORS configures Cross-Origin Resource Sharing with fine-grained control.
func CORS(allowedOrigins []string, allowCredentials bool) gin.HandlerFunc {
	originsMap := make(map[string]bool, len(allowedOrigins))
	for _, o := range allowedOrigins {
		originsMap[o] = true
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" && originsMap[origin] {
			c.Header("Access-Control-Allow-Origin", origin)
			if allowCredentials {
				c.Header("Access-Control-Allow-Credentials", "true")
			}
			c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
			c.Header("Access-Control-Allow-Headers",
				"Authorization,Content-Type,X-CSRF-Token,X-Request-ID")
			c.Header("Access-Control-Expose-Headers", "X-Request-ID")
			c.Header("Access-Control-Max-Age", "86400")
		}

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// RateLimiter returns a simple in-memory rate limiter per IP address.
// For production, replace with a Redis-backed distributed rate limiter.
func RateLimiter(rps float64, burst int, log *zap.Logger) gin.HandlerFunc {
	type client struct {
		limiter  *rate.Limiter
		lastSeen time.Time
	}

	clients := make(map[string]*client)
	cleanup := time.NewTicker(5 * time.Minute)

	go func() {
		for range cleanup.C {
			cutoff := time.Now().Add(-10 * time.Minute)
			for ip, c := range clients {
				if c.lastSeen.Before(cutoff) {
					delete(clients, ip)
				}
			}
		}
	}()

	return func(c *gin.Context) {
		ip := c.ClientIP()

		if _, found := clients[ip]; !found {
			clients[ip] = &client{
				limiter: rate.NewLimiter(rate.Limit(rps), burst),
			}
		}
		clients[ip].lastSeen = time.Now()

		if !clients[ip].limiter.Allow() {
			if log != nil {
				log.Warn("rate limit exceeded", zap.String("ip", ip))
			}
			c.JSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"message": "too many requests",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// BodySizeLimiter rejects requests with a body exceeding maxBytes.
func BodySizeLimiter(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}

// IPWhitelist blocks requests from IPs not in the allowed list.
// If allowedIPs is empty, all IPs are permitted.
func IPWhitelist(allowedIPs []string) gin.HandlerFunc {
	if len(allowedIPs) == 0 {
		return func(c *gin.Context) { c.Next() }
	}

	allowed := make(map[string]bool, len(allowedIPs))
	for _, ip := range allowedIPs {
		allowed[strings.TrimSpace(ip)] = true
	}

	return func(c *gin.Context) {
		if !allowed[c.ClientIP()] {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "access denied"})
			c.Abort()
			return
		}
		c.Next()
	}
}
