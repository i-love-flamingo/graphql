package safe_test

import (
	"errors"
	"fmt"
	"testing"

	"flamingo.me/graphql/safe"
)

func TestNewIsVerbatimSafeError(t *testing.T) {
	t.Parallel()

	err := safe.New("voucher expired")

	var se safe.Error
	if !errors.As(err, &se) || se.Safe() != "voucher expired" || se.Error() != "voucher expired" {
		t.Fatalf("unexpected error %v", err)
	}

	if !safe.IsVerbatim(err) {
		t.Fatal("expected verbatim")
	}
}

func TestExposeHidesInternalMessage(t *testing.T) {
	t.Parallel()

	cause := errors.New("magento 400")
	err := safe.Expose(cause, "not_applicable")

	var se safe.Error
	if !errors.As(err, &se) || se.Safe() != "not_applicable" || err.Error() != "magento 400" {
		t.Fatalf("unexpected error %v", err)
	}

	if safe.IsVerbatim(err) {
		t.Fatal("expected not verbatim")
	}

	if !errors.Is(err, cause) || !errors.Is(errors.Unwrap(err), cause) {
		t.Fatal("unwrap chain broken")
	}
}

func TestExposeNil(t *testing.T) {
	t.Parallel()

	if err := safe.Expose(nil, "x"); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestIsAndAsThroughWrapping(t *testing.T) {
	t.Parallel()

	sentinel := safe.New("boom")
	cause := errors.New("db down")
	exposed := safe.Expose(cause, "oops")

	for name, err := range map[string]error{
		"new":    fmt.Errorf("ctx: %w", sentinel),
		"expose": fmt.Errorf("ctx: %w", exposed),
	} {
		var se safe.Error
		if !errors.As(err, &se) {
			t.Fatalf("%s: As failed", name)
		}
	}

	if !errors.Is(fmt.Errorf("a: %w", sentinel), sentinel) {
		t.Fatal("Is sentinel failed")
	}

	if !errors.Is(fmt.Errorf("a: %w", exposed), cause) {
		t.Fatal("Is cause failed")
	}

	if !safe.IsVerbatim(fmt.Errorf("a: %w", sentinel)) || safe.IsVerbatim(fmt.Errorf("a: %w", exposed)) {
		t.Fatal("verbatim detection through wrapping failed")
	}
}
