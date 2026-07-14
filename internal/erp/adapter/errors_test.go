package adapter

import (
	"context"
	"errors"
	"testing"
)

func TestPotentialUnknownPostingErrorClassification(t *testing.T) {
	cases := []error{
		context.DeadlineExceeded,
		errors.New("read tcp 10.0.0.1: connection reset by peer"),
		errors.New("SAP B1 Service Layer returned HTTP 503: unavailable"),
		errors.New("invalid character '<' looking for beginning of value"),
	}

	for _, err := range cases {
		if !IsPotentialUnknownPostingError(err) {
			t.Fatalf("expected uncertain posting error for %v", err)
		}
	}

	if IsPotentialUnknownPostingError(errors.New("SAP B1 Service Layer returned HTTP 400: validation failed")) {
		t.Fatal("expected validation rejection to be a known failed result")
	}
}
