package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	// HeaderWarehouseID adalah nama header yang harus dikirim oleh frontend
	HeaderWarehouseID = "X-Warehouse-Id"

	// CtxWarehouseID adalah key untuk mengambil warehouse_id di layer Usecase/Repo
	CtxWarehouseID = "x-warehouse-id"
)

// RequireWarehouse memastikan bahwa request memiliki target warehouse yang valid.
// Middleware ini biasanya diletakkan SETELAH AuthMiddleware.
func RequireWarehouse() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Tangkap ID Gudang dari Header Request
		warehouseID := c.GetHeader(HeaderWarehouseID)

		// Kalau endpoint ini emang butuh konteks gudang tapi headernya kosong, tolak!
		if warehouseID == "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error":   "Warehouse context missing",
				"message": "Header X-Warehouse-Id wajib dikirim untuk operasi ini",
				"code":    "ERR_MISSING_WAREHOUSE_HEADER",
			})
			return
		}

		// 2. Validasi Hak Akses (RBAC & Scope)
		// Catatan: Idealnya, AuthMiddleware sebelumnya udah ngekstrak list warehouse
		// yang boleh diakses user dari JWT Claims dan nyimpen di Gin Context (misal: "x-allowed-warehouses").

		allowedWarehouses, exists := c.Get("x-allowed-warehouses")
		if exists {
			isAllowed := false
			for _, allowedID := range allowedWarehouses.([]string) {
				// Kalau user adalah SuperAdmin (punya wildcard "*") atau ID-nya cocok
				if allowedID == "*" || allowedID == warehouseID {
					isAllowed = true
					break
				}
			}

			if !isAllowed {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
					"error":   "Forbidden",
					"message": "Mohon maaf anda tidak memiliki akses ke gudang ini!",
					"code":    "ERR_FORBIDDEN_WAREHOUSE",
				})
				return
			}
		}

		// 3. Simpan ke Context Gin biar bisa ditarik sama Repository
		c.Set(CtxWarehouseID, warehouseID)

		c.Next()
	}
}
