// Package rounding defines shared decimal rounding policies.
package rounding

// Mode identifies how a discarded fraction is rounded.
type Mode uint8

const (
	RoundingTowardZero Mode = iota
	RoundingAwayFromZero
	RoundingFloor
	RoundingCeil
	RoundingHalfTowardZero
	RoundingHalfAwayFromZero
	RoundingHalfEven
)
