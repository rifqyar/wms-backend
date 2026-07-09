package middleware

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// sensitiveHeaders lists header keys that must be redacted from logs.
var sensitiveHeaders = map[string]bool{
	"Authorization": true,
	"Cookie":        true,
	"Set-Cookie":    true,
}

// redactHeaders returns a sanitized copy of request headers
// with sensitive values redacted.
func redactHeaders(c *gin.Context) map[string]string {
	safe := make(map[string]string)
	for k, v := range c.Request.Header {
		if sensitiveHeaders[k] {
			safe[k] = "[REDACTED]"
		} else {
			safe[k] = strings.Join(v, ", ")
		}
	}
	return safe
}

// RequestLogger logs every HTTP request with method, path, status_code, latency,
// client_ip, user_agent, and request_id. Uses structured JSON via Zap.
func RequestLogger(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		requestID := c.GetString("request_id")
		tenantID := c.GetString(GinKeyTenantID)

		fields := []zap.Field{
			zap.Int("status_code", status),
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.String("query", query),
			zap.Duration("latency", latency),
			zap.String("client_ip", c.ClientIP()),
			zap.String("request_id", requestID),
			zap.String("user_agent", c.Request.UserAgent()),
		}
		if tenantID != "" {
			fields = append(fields, zap.String("tenant_id", tenantID))
		}
		if len(c.Errors) > 0 {
			fields = append(fields,
				zap.String("error", c.Errors.Last().Error()),
				zap.String("errors", c.Errors.String()),
			)
		}

		if status >= 500 {
			log.Error("request completed with server error", fields...)
		} else if status >= 400 {
			log.Warn("request completed with client error", fields...)
		} else {
			log.Info("request completed", fields...)
		}
	}
}

// AuditLog logs write operations (POST/PUT/PATCH/DELETE) to the audit trail.
// In production, this should write to the WMS_AUDITLOG database.
func AuditLog(log *zap.Logger) gin.HandlerFunc {
	writeMethods := map[string]bool{
		"POST": true, "PUT": true, "PATCH": true, "DELETE": true,
	}

	return func(c *gin.Context) {
		if !writeMethods[c.Request.Method] {
			c.Next()
			return
		}

		c.Next()

		principal := func() *string {
			if p := GetPrincipal(c); p != nil {
				s := p.UserID
				return &s
			}
			return nil
		}()

		fields := []zap.Field{
			zap.String("audit.method", c.Request.Method),
			zap.String("audit.path", c.Request.URL.Path),
			zap.Int("audit.status", c.Writer.Status()),
			zap.String("audit.request_id", c.GetString("request_id")),
			zap.String("audit.tenant_id", c.GetString(GinKeyTenantID)),
			zap.Time("audit.time", time.Now().UTC()),
		}
		if principal != nil {
			fields = append(fields, zap.String("audit.user_id", *principal))
		}

		log.Info("audit", fields...)
	}
}
