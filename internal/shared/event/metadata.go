package event

// Metadata carries cross-cutting event context for distributed tracing
// and event correlation across domain boundaries.
type Metadata struct {
	// CorrelationID links all events originating from the same business operation.
	CorrelationID string `json:"correlation_id"`
	// CausationID is the ID of the event or command that caused this event.
	CausationID string `json:"causation_id"`
	// TenantID identifies the tenant that owns this event.
	TenantID string `json:"tenant_id"`
	// UserID identifies the user who triggered the originating command.
	UserID string `json:"user_id"`
	// RequestID is the HTTP request correlation ID.
	RequestID string `json:"request_id"`
}

// NewMetadata constructs a Metadata with the given tenant and correlation context.
func NewMetadata(tenantID, correlationID, causationID, userID, requestID string) Metadata {
	return Metadata{
		TenantID:      tenantID,
		CorrelationID: correlationID,
		CausationID:   causationID,
		UserID:        userID,
		RequestID:     requestID,
	}
}
