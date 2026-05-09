// Package errors defines the centralized domain error types and codes
// used across the entire WMS/OMS platform.
//
// Errors are structured to carry an HTTP status code, a machine-readable
// code, and a human-readable message. This allows clean separation between
// domain error semantics and HTTP transport concerns.
package errors

import (
	"errors"
	"fmt"
	"net/http"
)

// ---- Error Codes -------------------------------------------------------

// Code is a machine-readable error identifier.
type Code string

const (
	CodeNotFound            Code = "NOT_FOUND"
	CodeConflict            Code = "CONFLICT"
	CodeValidation          Code = "VALIDATION_ERROR"
	CodeUnauthorized        Code = "UNAUTHORIZED"
	CodeForbidden           Code = "FORBIDDEN"
	CodeInternal            Code = "INTERNAL_ERROR"
	CodeBadRequest          Code = "BAD_REQUEST"
	CodeInventoryConflict   Code = "INVENTORY_CONFLICT"
	CodeConcurrencyConflict Code = "CONCURRENCY_CONFLICT"
	CodeDuplicateEntry      Code = "DUPLICATE_ENTRY"
	CodeTenantViolation     Code = "TENANT_ISOLATION_VIOLATION"
	CodeTokenExpired        Code = "TOKEN_EXPIRED"
	CodeTokenInvalid        Code = "TOKEN_INVALID"
	CodeCSRFInvalid         Code = "CSRF_TOKEN_INVALID"
	CodeRateLimited         Code = "RATE_LIMITED"
	CodeWorkflowViolation   Code = "WORKFLOW_VIOLATION"
	CodeRuleViolation       Code = "RULE_VIOLATION"
)

// ---- AppError ----------------------------------------------------------

// AppError is the standard application error type.
// It wraps an HTTP status, machine-readable code, and message.
type AppError struct {
	HTTPStatus int    `json:"-"`
	Code       Code   `json:"code"`
	Message    string `json:"message"`
	Details    any    `json:"details,omitempty"`
	cause      error
}

func (e *AppError) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.cause)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// Unwrap allows errors.Is / errors.As to traverse the cause chain.
func (e *AppError) Unwrap() error { return e.cause }

// WithCause attaches a root cause to an AppError (returns same pointer for chaining).
func (e *AppError) WithCause(err error) *AppError {
	e.cause = err
	return e
}

// WithDetails attaches structured detail payload to an AppError.
func (e *AppError) WithDetails(details any) *AppError {
	e.Details = details
	return e
}

// ---- Constructors -------------------------------------------------------

// New creates a generic AppError.
func New(status int, code Code, message string) *AppError {
	return &AppError{HTTPStatus: status, Code: code, Message: message}
}

// ErrNotFound returns a 404 domain error.
func ErrNotFound(resource string) *AppError {
	return New(http.StatusNotFound, CodeNotFound, fmt.Sprintf("%s not found", resource))
}

// ErrConflict returns a 409 conflict error.
func ErrConflict(message string) *AppError {
	return New(http.StatusConflict, CodeConflict, message)
}

// ErrValidation returns a 422 validation error with optional field details.
func ErrValidation(message string) *AppError {
	return New(http.StatusUnprocessableEntity, CodeValidation, message)
}

// ErrBadRequest returns a 400 bad request error.
func ErrBadRequest(message string) *AppError {
	return New(http.StatusBadRequest, CodeBadRequest, message)
}

// ErrUnauthorized returns a 401 error.
func ErrUnauthorized(message string) *AppError {
	return New(http.StatusUnauthorized, CodeUnauthorized, message)
}

// ErrForbidden returns a 403 error.
func ErrForbidden(message string) *AppError {
	return New(http.StatusForbidden, CodeForbidden, message)
}

// ErrInternal returns a 500 internal server error. The raw cause is NOT exposed to clients.
func ErrInternal(message string) *AppError {
	return New(http.StatusInternalServerError, CodeInternal, message)
}

// ErrInventoryConflict returns a 409 error specific to inventory consistency violations.
func ErrInventoryConflict(message string) *AppError {
	return New(http.StatusConflict, CodeInventoryConflict, message)
}

// ErrConcurrency returns a 409 error for optimistic/pessimistic lock failures.
func ErrConcurrency(message string) *AppError {
	return New(http.StatusConflict, CodeConcurrencyConflict, message)
}

// ErrTenantViolation returns a 403 error for tenant isolation breaches.
func ErrTenantViolation() *AppError {
	return New(http.StatusForbidden, CodeTenantViolation, "tenant isolation violation")
}

// ErrTokenExpired returns a 401 error for expired JWT tokens.
func ErrTokenExpired() *AppError {
	return New(http.StatusUnauthorized, CodeTokenExpired, "token has expired")
}

// ErrTokenInvalid returns a 401 error for invalid JWT tokens.
func ErrTokenInvalid() *AppError {
	return New(http.StatusUnauthorized, CodeTokenInvalid, "token is invalid")
}

// ErrCSRF returns a 403 error for CSRF validation failure.
func ErrCSRF() *AppError {
	return New(http.StatusForbidden, CodeCSRFInvalid, "CSRF token validation failed")
}

// ErrRateLimited returns a 429 error.
func ErrRateLimited() *AppError {
	return New(http.StatusTooManyRequests, CodeRateLimited, "too many requests")
}

// ---- Sentinel errors ---------------------------------------------------

var (
	ErrRecordNotFound     = errors.New("record not found")
	ErrDuplicateKey       = errors.New("duplicate key violation")
	ErrDeadlockDetected   = errors.New("deadlock detected")
	ErrStaleVersion       = errors.New("stale version — concurrent modification detected")
	ErrInsufficientStock  = errors.New("insufficient stock for allocation")
)

// ---- Helpers -----------------------------------------------------------

// IsAppError checks whether err is an *AppError.
func IsAppError(err error) (*AppError, bool) {
	var ae *AppError
	if errors.As(err, &ae) {
		return ae, true
	}
	return nil, false
}
