package http

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/pkg/response"
)

// ScanTimeouts handles POST /api/v1/tasks/maintenance/scan-timeouts
// Typically this is invoked by a background CRON job or admin trigger.
func (h *Handler) ScanTimeouts(c *gin.Context) {
	ctx := shared.ContextFromGin(c)

	// Default timeout 30 minutes, or parse from query
	timeout := 30 * time.Minute
	if t := c.Query("timeout_minutes"); t != "" {
		if dur, err := time.ParseDuration(t + "m"); err == nil {
			timeout = dur
		}
	}

	count, err := h.timeoutScannerUC.Execute(ctx, timeout)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Timeout scan completed", map[string]interface{}{
		"tasks_reset_count": count,
	})
}
