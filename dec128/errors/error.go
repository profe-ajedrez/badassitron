// Package errors retains the historical decimal error import path.
package errors

import "github.com/profe-ajedrez/badassitron/decimalerrors"

// Error is the shared decimal arithmetic error code.
type Error = decimalerrors.Error

const (
	None                   = decimalerrors.None
	NotANumber             = decimalerrors.NotANumber
	DivisionByZero         = decimalerrors.DivisionByZero
	Overflow               = decimalerrors.Overflow
	Underflow              = decimalerrors.Underflow
	Negative               = decimalerrors.Negative
	NotEnoughBytes         = decimalerrors.NotEnoughBytes
	InvalidFormat          = decimalerrors.InvalidFormat
	PrecisionOutOfRange    = decimalerrors.PrecisionOutOfRange
	RescaleToLessPrecision = decimalerrors.RescaleToLessPrecision
	SqrtNegative           = decimalerrors.SqrtNegative
)
