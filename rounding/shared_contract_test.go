package rounding_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/profe-ajedrez/badassitron/dec128"
	legacy "github.com/profe-ajedrez/badassitron/dec128/errors"
	"github.com/profe-ajedrez/badassitron/dec256"
	"github.com/profe-ajedrez/badassitron/dec512"
	"github.com/profe-ajedrez/badassitron/decimalerrors"
	"github.com/profe-ajedrez/badassitron/optimus"
	"github.com/profe-ajedrez/badassitron/rounding"
)

// TestSharedContracts verifies type identity and interoperability for all four
// decimal backends, including the historical error type and its methods.
func TestSharedContracts(t *testing.T) {
	var mode rounding.Mode = rounding.RoundingHalfEven
	var _ dec128.RoundingMode = mode
	var _ dec256.RoundingMode = mode
	var _ dec512.RoundingMode = mode
	var _ optimus.RoundingMode = mode
	for name, result := range map[string]string{
		"dec128":  dec128.FromInt(5).DivRound(dec128.FromInt(2), 0, mode).StringFixed(),
		"dec256":  dec256.FromInt(5).DivRound(dec256.FromInt(2), 0, mode).StringFixed(),
		"dec512":  dec512.FromInt(5).DivRound(dec512.FromInt(2), 0, mode).StringFixed(),
		"optimus": optimus.FromInt(5).DivRound(optimus.FromInt(2), 0, mode).StringFixed(),
	} {
		if result != "2" {
			t.Errorf("%s: got %s, want 2", name, result)
		}
	}
	var old legacy.Error = decimalerrors.Overflow
	var shared decimalerrors.Error = old
	if old.Error() != shared.Error() || !errors.Is(fmt.Errorf("wrapped: %w", old.Value()), decimalerrors.Overflow.Value()) {
		t.Fatal("legacy error is not interoperable with the shared error")
	}
}
