package adapter

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
)

type ErrorKind string

const (
	ErrorKindUnknownResult ErrorKind = "UNKNOWN_RESULT"
)

type ERPError struct {
	Kind      ErrorKind
	Operation string
	Err       error
}

func (e *ERPError) Error() string {
	if e == nil {
		return ""
	}
	if e.Err == nil {
		return fmt.Sprintf("%s: %s", e.Kind, e.Operation)
	}
	return fmt.Sprintf("%s: %s: %v", e.Kind, e.Operation, e.Err)
}

func (e *ERPError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func UnknownResultError(operation string, err error) error {
	return &ERPError{Kind: ErrorKindUnknownResult, Operation: operation, Err: err}
}

func IsUnknownResult(err error) bool {
	var erpErr *ERPError
	return errors.As(err, &erpErr) && erpErr.Kind == ErrorKindUnknownResult
}

func IsPotentialUnknownPostingError(err error) bool {
	if err == nil {
		return false
	}
	if IsUnknownResult(err) {
		return true
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	msg := strings.ToUpper(err.Error())
	for _, token := range []string{
		"TIMEOUT",
		"CONNECTION RESET",
		"BROKEN PIPE",
		"UNEXPECTED EOF",
		" EOF",
		"HTTP 500",
		"HTTP 502",
		"HTTP 503",
		"HTTP 504",
		"INVALID CHARACTER",
		"CANNOT UNMARSHAL",
		"UNEXPECTED END OF JSON",
	} {
		if strings.Contains(msg, token) {
			return true
		}
	}
	return false
}
