package decimal

import (
	"strconv"
	"strings"
)

// EngineeringString returns the same representation as String except
// that exponents are multiples of three. It preserves the scale of zero
// and omits a zero exponent. If the engineering exponent would be
// outside the range of int, it uses String to preserve the value.
// It does not round or signal conditions.
func (x *Big) EngineeringString() string {
	if x == nil || x.isSpecial() || x.isZero() && x.Context.OperatingMode == Go {
		return x.String()
	}
	adj := x.adjusted()
	if x.exp <= 0 && adj >= -6 {
		return x.String()
	}

	var b strings.Builder
	b.Grow(x.Precision() + 8)
	if x.Signbit() {
		b.WriteByte('-')
	}
	// Floor the adjusted exponent to a multiple of three, including
	// for negative adjusted exponents.
	shift := adj % 3
	if shift < 0 {
		shift += 3
	}
	exp := adj
	if x.isZero() {
		// For zero, round the exponent up instead and compensate
		// with fractional zeros so that parsing recovers x.exp.
		if shift != 0 {
			exp += 3 - shift
			if exp < adj {
				return x.String()
			}
		}
		b.WriteString([...]string{"0", "0.0", "0.00"}[exp-adj])
	} else {
		exp -= shift
		if exp > adj {
			return x.String()
		}
		var digits []byte
		if x.isCompact() {
			digits = formatCompact(x.compact)
		} else {
			digits = formatUnscaled(&x.unscaled)
		}
		n := 1 + shift
		if len(digits) <= n {
			b.Write(digits)
			b.WriteString("00"[:n-len(digits)])
		} else {
			b.Write(digits[:n])
			b.WriteByte('.')
			b.Write(digits[n:])
		}
	}
	if exp != 0 {
		b.WriteByte(x.Context.OperatingMode.exponentMarker())
		if exp > 0 {
			b.WriteByte('+')
		}
		b.WriteString(strconv.Itoa(exp))
	}
	return b.String()
}
