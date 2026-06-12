// Package jwtutil provides JWT access token and refresh token generation,
// validation, and rotation utilities for the WMS/OMS IAM system.
//
// JWT Claims include:
//   - user_id, tenant_id, warehouse_ids, roles, permissions, session_id
//   - portal_type, customer_id, supplier_id for external portal isolation
package jwtutil

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// ---- Claims ------------------------------------------------------------

// Claims extends jwt.RegisteredClaims with WMS-specific enterprise fields.
type Claims struct {
	jwt.RegisteredClaims

	UserID       string   `json:"user_id"`
	TenantID     string   `json:"tenant_id"`
	WarehouseIDs []string `json:"warehouse_ids"`
	Roles        []string `json:"roles"`
	Permissions  []string `json:"permissions"`
	SessionID    string   `json:"session_id"`
	PortalType   string   `json:"portal_type,omitempty"`
	CustomerID   string   `json:"customer_id,omitempty"`
	SupplierID   string   `json:"supplier_id,omitempty"`
}

// PortalContext carries the externally bound account identity for portal users.
// HTTP handlers must use these values for customer/supplier ownership filters.
type PortalContext struct {
	PortalType string
	CustomerID string
	SupplierID string
}

// ---- TokenPair ---------------------------------------------------------

// TokenPair holds an access token and a refresh token.
type TokenPair struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// ---- Config ------------------------------------------------------------

// Config holds the signing secrets and expiry durations.
type Config struct {
	AccessSecret  string
	RefreshSecret string
	AccessExpiry  time.Duration
	RefreshExpiry time.Duration
}

// ---- Manager -----------------------------------------------------------

// Manager handles all JWT operations.
type Manager struct {
	cfg Config
}

// NewManager creates a new JWT Manager.
func NewManager(cfg Config) *Manager {
	return &Manager{cfg: cfg}
}

// GenerateTokenPair mints a new access+refresh token pair for the given principal.
func (m *Manager) GenerateTokenPair(
	userID, tenantID, sessionID string,
	warehouseIDs, roles, permissions []string,
) (*TokenPair, error) {
	return m.GenerateTokenPairWithPortalContext(
		userID, tenantID, sessionID,
		warehouseIDs, roles, permissions,
		PortalContext{},
	)
}

// GenerateTokenPairWithPortalContext mints tokens and embeds external account
// ownership claims for customer/supplier portal users.
func (m *Manager) GenerateTokenPairWithPortalContext(
	userID, tenantID, sessionID string,
	warehouseIDs, roles, permissions []string,
	portal PortalContext,
) (*TokenPair, error) {
	now := time.Now()
	accessExpiry := now.Add(m.cfg.AccessExpiry)

	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(accessExpiry),
			ID:        uuid.NewString(),
		},
		UserID:       userID,
		TenantID:     tenantID,
		WarehouseIDs: warehouseIDs,
		Roles:        roles,
		Permissions:  permissions,
		SessionID:    sessionID,
		PortalType:   portal.PortalType,
		CustomerID:   portal.CustomerID,
		SupplierID:   portal.SupplierID,
	}

	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).
		SignedString([]byte(m.cfg.AccessSecret))
	if err != nil {
		return nil, fmt.Errorf("sign access token: %w", err)
	}

	refreshToken, err := m.generateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    accessExpiry,
	}, nil
}

// ValidateAccessToken parses and validates an access token, returning its claims.
func (m *Manager) ValidateAccessToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&Claims{},
		func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			return []byte(m.cfg.AccessSecret), nil
		},
	)
	if err != nil {
		if isExpiredError(err) {
			return nil, apperr.ErrTokenExpired()
		}
		return nil, apperr.ErrTokenInvalid()
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, apperr.ErrTokenInvalid()
	}

	return claims, nil
}

// HashRefreshToken returns a SHA-256 hash of the raw refresh token.
// Only the hash is stored in the database — never the raw token.
func HashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// generateRefreshToken creates a cryptographically secure 32-byte random token.
func (m *Manager) generateRefreshToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// isExpiredError checks whether the JWT parse error is an expiry error.
func isExpiredError(err error) bool {
	return err.Error() == "token has expired" ||
		err.Error() == jwt.ErrTokenExpired.Error()
}
