// Package decimaltext formats fixed-width decimal coefficients without arithmetic.
package decimaltext

// Append appends decimal digits at the given scale. The caller supplies a
// nonempty unsigned digit sequence, with zero represented by a single '0'.
// Negative zero is intentionally normalized, as in the historical StringFixed.
func Append(dst, digits []byte, scale int, negative, fixed bool) []byte {
	zero := len(digits) == 1 && digits[0] == '0'
	if zero && !fixed {
		return append(dst, '0')
	}
	if !fixed {
		for scale > 0 && digits[len(digits)-1] == '0' {
			digits = digits[:len(digits)-1]
			scale--
		}
	}
	if negative && !zero {
		dst = append(dst, '-')
	}
	if scale == 0 {
		return append(dst, digits...)
	}
	if whole := len(digits) - scale; whole > 0 {
		dst = append(dst, digits[:whole]...)
		dst = append(dst, '.')
		return append(dst, digits[whole:]...)
	}
	dst = append(dst, '0', '.')
	const zeros = "00000000000000000000000000000000000000000000000000000000000000000000000000000"
	dst = append(dst, zeros[:scale-len(digits)]...)
	return append(dst, digits...)
}
