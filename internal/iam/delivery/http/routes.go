//go:build ignore
package http

import (
	"github.com/gin-gonic/gin"
)

// RegisterRoutes meregistrasikan semua endpoint IAM ke router group yang diberikan.
// Sesuai arsitektur, semua route ini berada di bawah prefix /api/v1/iam
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	// Grouping untuk IAM module
	iam := router.Group("/iam")
	{
		// Public Routes (Bisa diakses tanpa token)
		iam.POST("/login", h.Login)
		iam.POST("/refresh", h.Refresh)

		// Protected Routes (Harus lewat Middleware Auth - akan kita pasang di main router)
		// Kita pisah begini biar logout aman dari penyalahgunaan
		iam.POST("/logout", h.Logout)
	}
}

