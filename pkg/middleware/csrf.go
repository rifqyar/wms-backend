package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/rifqyar/wms-backend/pkg/csrf"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/response"
)

// CSRF returns a middleware that enforces Double Submit Cookie CSRF protection.
// It reads the CSRF token from both the cookie and the X-CSRF-Token header,
// then validates they match and the signature is valid.
//
// Safe methods (GET, HEAD, OPTIONS) are exempt from CSRF checks.
func CSRF(manager *csrf.Manager) gin.HandlerFunc {
	safeMethods := map[string]bool{
		"GET": true, "HEAD": true, "OPTIONS": true,
	}

	return func(c *gin.Context) {
		if safeMethods[c.Request.Method] {
			c.Next()
			return
		}

		cookieToken, err := c.Cookie(csrf.CookieName)
		if err != nil || cookieToken == "" {
			response.Abort(c, apperr.ErrCSRF())
			return
		}

		headerToken := c.GetHeader(csrf.HeaderName)
		if err := manager.Validate(cookieToken, headerToken); err != nil {
			response.Abort(c, apperr.ErrCSRF())
			return
		}

		c.Next()
	}
}
