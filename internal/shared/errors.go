// Package shared provides domain-level sentinel errors for the WMS/OMS platform.
package shared

import "errors"

// ---- Inventory Errors --------------------------------------------------

var (
	ErrInsufficientStock    = errors.New("insufficient stock for the requested operation")
	ErrInvalidQuantity      = errors.New("quantity is invalid for the requested operation")
	ErrStockLocked          = errors.New("stock record is locked by another transaction")
	ErrBalanceNotFound      = errors.New("inventory balance record not found")
	ErrMovementImmutable    = errors.New("inventory movements are immutable and cannot be modified")
	ErrReservationExpired   = errors.New("reservation has expired")
	ErrReservationNotActive = errors.New("reservation is not in an active state")
	ErrAdjustmentNotPending = errors.New("adjustment is not in pending status")
)

// ---- IAM / Auth Errors -------------------------------------------------

var (
	ErrUserNotFound         = errors.New("user not found")
	ErrUserInactive         = errors.New("user account is not active")
	ErrUserLocked           = errors.New("user account is locked")
	ErrInvalidCredentials   = errors.New("invalid username or password")
	ErrSessionExpired       = errors.New("session has expired")
	ErrSessionRevoked       = errors.New("session has been revoked")
	ErrTokenExpired         = errors.New("refresh token has expired")
	ErrTokenRevoked         = errors.New("refresh token has been revoked")
	ErrInsufficientPermission = errors.New("insufficient permissions for this operation")
	ErrWarehouseAccessDenied  = errors.New("user does not have access to this warehouse")
)

// ---- OMS Errors --------------------------------------------------------

var (
	ErrOrderNotFound     = errors.New("order not found")
	ErrOrderNotAllocable = errors.New("order is not in a state that allows allocation")
	ErrOrderNotCancellable = errors.New("order cannot be cancelled in its current state")
	ErrOrderOnHold       = errors.New("order is currently on hold")
)

// ---- WMS Errors --------------------------------------------------------

var (
	ErrInboundNotFound      = errors.New("inbound header not found")
	ErrInboundNotReceivable = errors.New("inbound is not in a receivable state")
	ErrOutboundNotFound     = errors.New("outbound header not found")
	ErrPickingNotAllowed    = errors.New("picking is not allowed in current state")
	ErrPackingNotAllowed    = errors.New("packing is not allowed in current state")
)

// ---- Tenant/Context Errors --------------------------------------------

var (
	ErrTenantRequired    = errors.New("tenant_id is required for this operation")
	ErrWarehouseRequired = errors.New("warehouse_id is required for this operation")
	ErrNotFound          = errors.New("requested resource not found")
	ErrConflict          = errors.New("resource version conflict — retry operation")
	ErrConcurrencyConflict = errors.New("concurrent modification detected — retry")
)

// ---- Workflow / Rule Errors -------------------------------------------

var (
	ErrWorkflowTransitionInvalid = errors.New("invalid workflow state transition")
	ErrRuleEvaluationFailed      = errors.New("rule evaluation failed")
)
