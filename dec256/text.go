package dec256

import (
	"github.com/profe-ajedrez/badassitron/dec128/errors"
	"github.com/profe-ajedrez/badassitron/dec256/uint256"
)

// parseText retains decimalwide.Parse's grammar, error precedence and zero
// normalization. Only significant coefficient digits
// are copied, so arbitrarily many leading zeros do not require extra storage.
func parseText[S string | []byte](s S) Dec256 {
	if len(s) == 0 {
		return Zero
	}
	negative := s[0] == '-'
	if negative || s[0] == '+' {
		s = s[1:]
	}
	if len(s) == 0 {
		return NaN(errors.InvalidFormat)
	}
	dot := -1
	for i := 0; i < len(s); i++ {
		if s[i] == '.' {
			dot = i
			break
		}
	}
	if dot == 0 || dot == len(s)-1 {
		return NaN(errors.InvalidFormat)
	}
	scale := 0
	if dot >= 0 {
		scale = len(s) - dot - 1
	}
	if scale > int(MaxPrecision) {
		return NaN(errors.PrecisionOutOfRange)
	}
	var digits [uint256.MaxStrLen]byte
	n := 0
	for i := 0; i < len(s); i++ {
		if i == dot {
			continue
		}
		c := s[i]
		if c < '0' || c > '9' {
			return NaN(errors.InvalidFormat)
		}
		if n == 0 && c == '0' {
			continue
		}
		if n < len(digits) {
			digits[n] = c
		}
		n++
	}
	if n > len(digits) {
		return NaN(errors.Overflow)
	}
	if n == 0 {
		return New(uint256.Zero, uint8(scale), negative)
	}
	coef, err := uint256.FromString(digits[:n])
	if err != errors.None {
		return NaN(err)
	}
	return New(coef, uint8(scale), negative)
}
