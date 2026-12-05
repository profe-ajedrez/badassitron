package rounding_test

import (
	"errors"
	"fmt"
	"reflect"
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
	sharedMode := reflect.TypeFor[rounding.Mode]()
	for name, modeType := range map[string]reflect.Type{
		"dec128":  reflect.TypeFor[dec128.RoundingMode](),
		"dec256":  reflect.TypeFor[dec256.RoundingMode](),
		"dec512":  reflect.TypeFor[dec512.RoundingMode](),
		"optimus": reflect.TypeFor[optimus.RoundingMode](),
	} {
		if modeType != sharedMode {
			t.Errorf("%s.RoundingMode: got %v, want %v", name, modeType, sharedMode)
		}
	}

	mode := rounding.RoundingHalfEven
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
	if oldType, sharedType := reflect.TypeFor[legacy.Error](), reflect.TypeFor[decimalerrors.Error](); oldType != sharedType {
		t.Errorf("legacy error type: got %v, want %v", oldType, sharedType)
	}
	old, shared := legacy.Overflow, decimalerrors.Overflow
	if old.Error() != shared.Error() || !errors.Is(fmt.Errorf("wrapped: %w", old.Value()), shared.Value()) {
		t.Fatal("legacy error is not interoperable with the shared error")
	}
}
