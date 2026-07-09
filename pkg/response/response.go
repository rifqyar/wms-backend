// Package response provides a standardized JSON response envelope
// for all HTTP handlers in the WMS/OMS platform.
//
// Every API response follows this shape:
//
//	{
//	  "success": true|false,
//	  "message": "...",
//	  "data":    {...},       // present on success
//	  "errors":  [...],      // present on validation failures
//	  "trace_id": "..."
//	}
package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// Envelope is the standard API response wrapper.
type Envelope struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Errors  any    `json:"errors,omitempty"`
	TraceID string `json:"trace_id,omitempty"`
	Meta    any    `json:"meta,omitempty"`
}

// OK sends a 200 success response with optional data payload.
func OK(c *gin.Context, message string, data any) {
	c.JSON(http.StatusOK, Envelope{
		Success: true,
		Message: message,
		Data:    data,
		TraceID: traceID(c),
	})
}

// Created sends a 201 created response.
func Created(c *gin.Context, message string, data any) {
	c.JSON(http.StatusCreated, Envelope{
		Success: true,
		Message: message,
		Data:    data,
		TraceID: traceID(c),
	})
}

// NoContent sends a 204 response with no body.
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// Paginated sends a 200 response with data and pagination metadata.
func Paginated(c *gin.Context, message string, data any, meta any) {
	c.JSON(http.StatusOK, Envelope{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    meta,
		TraceID: traceID(c),
	})
}

// Error sends an error response mapped from an AppError.
// Internal errors (5xx) do not expose the internal cause to the client.
func Error(c *gin.Context, err error) {
	if err != nil {
		_ = c.Error(err)
	}

	ae, ok := apperr.IsAppError(err)
	if !ok {
		// Unknown error — return a generic 500
		c.JSON(http.StatusInternalServerError, Envelope{
			Success: false,
			Message: "an internal error occurred",
			TraceID: traceID(c),
		})
		return
	}

	resp := Envelope{
		Success: false,
		Message: ae.Message,
		TraceID: traceID(c),
	}

	if ae.Details != nil {
		resp.Errors = ae.Details
	}

	c.JSON(ae.HTTPStatus, resp)
}

// ValidationError sends a 422 response with a map of field-level errors.
func ValidationError(c *gin.Context, fieldErrors map[string]string) {
	c.JSON(http.StatusUnprocessableEntity, Envelope{
		Success: false,
		Message: "validation failed",
		Errors:  fieldErrors,
		TraceID: traceID(c),
	})
}

// Abort sends an error and aborts the middleware chain.
func Abort(c *gin.Context, err error) {
	Error(c, err)
	c.Abort()
}

// traceID retrieves the request trace/correlation ID set by the request-id middleware.
func traceID(c *gin.Context) string {
	if id, exists := c.Get("request_id"); exists {
		if s, ok := id.(string); ok {
			return s
		}
	}
	return ""
}
