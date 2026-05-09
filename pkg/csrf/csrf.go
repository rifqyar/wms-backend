// Package csrf implements enterprise-grade Double Submit Cookie CSRF protection.
//
// Strategy:
//  1. Server sets a CSRF cookie (HttpOnly=false so JS can read it).
//  2. JS reads the cookie and sends the value in X-CSRF-Token header.
//  3. Server validates cookie value == header value (double-submit pattern).
//  4. Tokens are HMAC-signed with a server secret to prevent forgery.
package csrf

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

const (
	// HeaderName is the expected request header carrying the CSRF token.
	HeaderName = "X-CSRF-Token"
	// CookieName is the name of the CSRF cookie set by the server.
	CookieName = "csrf_token"
)

// Manager handles CSRF token generation and validation.
type Manager struct {
	secret      []byte
	tokenExpiry time.Duration
	secure      bool // true in production (HTTPS only)
}

// NewManager creates a CSRF manager.
func NewManager(secret string, tokenExpiry time.Duration, secure bool) *Manager {
	return &Manager{
		secret:      []byte(secret),
		tokenExpiry: tokenExpiry,
		secure:      secure,
	}
}

// GenerateToken creates a new signed CSRF token.
// Format: <random_nonce>.<hmac_signature>
func (m *Manager) GenerateToken() (string, error) {
	nonce := make([]byte, 16)
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("csrf: generate nonce: %w", err)
	}
	nonceHex := hex.EncodeToString(nonce)
	sig := m.sign(nonceHex)
	return nonceHex + "." + sig, nil
}

// Validate checks that the cookie token matches the header token and
// the HMAC signature is valid.
func (m *Manager) Validate(cookieToken, headerToken string) error {
	if cookieToken == "" || headerToken == "" {
		return apperr.ErrCSRF()
	}
	// Constant-time compare to prevent timing attacks.
	if !hmac.Equal([]byte(cookieToken), []byte(headerToken)) {
		return apperr.ErrCSRF()
	}
	// Validate the signature portion.
	if !m.verifySignature(headerToken) {
		return apperr.ErrCSRF()
	}
	return nil
}

// SetCookie sets the CSRF cookie on the response.
func (m *Manager) SetCookie(c *gin.Context, token string) {
	maxAge := int(m.tokenExpiry.Seconds())
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     CookieName,
		Value:    token,
		MaxAge:   maxAge,
		Path:     "/",
		HttpOnly: false,     // Must be readable by JS for double-submit
		Secure:   m.secure,
		SameSite: http.SameSiteStrictMode,
	})
}

// sign produces an HMAC-SHA256 signature for the given data.
func (m *Manager) sign(data string) string {
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte(data))
	return hex.EncodeToString(mac.Sum(nil))
}

// verifySignature checks that a token of format <nonce>.<sig> is valid.
func (m *Manager) verifySignature(token string) bool {
	for i := len(token) - 1; i >= 0; i-- {
		if token[i] == '.' {
			nonce := token[:i]
			providedSig := token[i+1:]
			expectedSig := m.sign(nonce)
			return hmac.Equal([]byte(providedSig), []byte(expectedSig))
		}
	}
	return false
}
