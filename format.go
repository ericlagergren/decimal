package decimal

import (
	"strconv"

	"github.com/ericlagergren/decimal/v4/internal/arith"
)

// allZeros returns true if every character in b is '0'.
func allZeros(b []byte) bool {
	for _, c := range b {
		if c != '0' {
			return false
		}
	}
	return true
}

// roundString rounds the plain numeric string (e.g., "1234") b.
func roundString(b []byte, mode RoundingMode, pos bool, prec int) []byte {
	if prec >= len(b) {
		return appendRepeat(b, '0', prec-len(b))
	}

	// Trim zeros until prec. This is useful when we can round exactly by simply
	// chopping zeros off the end of the number.
	if allZeros(b[prec:]) {
		return b[:prec]
	}

	// Compare every discarded digit with half a unit in the last place.
	// A leading 5 is a tie only if nothing but zeros follows it.
	half := int(b[prec]) - '5'
	if half == 0 && !allZeros(b[prec+1:]) {
		half = 1
	}
	i := prec - 1
	if !mode.needsInc(uint64(b[i]-'0'), half, pos) {
		return b[:prec]
	}

	b = b[:prec+1]
	b[i]++
	if b[i] != '9'+1 {
		return b[:prec]
	}

	// We had to carry.
	b[i] = '0'

	for i--; i >= 0; i-- {
		if b[i] != '9' {
			b[i]++
			break
		}
		b[i] = '0'
	}

	// Carried all the way over to the first column, so slide the buffer down
	// and instead of reallocating.
	if b[0] == '0' {
		copy(b[1:], b)
		b[0] = '1'
		// We might end up with an extra digit of precision. E.g., given the
		// decimal 9.9 with a requested precision of 1, we'd convert 99 -> 10.
		// Let the calling code handle that case.
		prec++
	}
	return b[:prec]
}

// appendCoefficient appends the digits of x's coefficient to b.
func (x *Big) appendCoefficient(b []byte) []byte {
	if x.isCompact() {
		return strconv.AppendUint(b, x.compact, 10)
	}
	return arith.AppendBig(b, &x.unscaled)
}

type format byte

const (
	normal format = iota // either sci or plain, depending on x
	plain                // forced plain
	sci                  // forced sci
)

//go:generate stringer -type=format

type formatter struct {
	// Format streams long runs of zeros between b[:at] and b[at:].
	at, zeros int
	sign      byte // leading '+' or ' ' flag
	fixed     bool // prec was derived from a number of places after the radix
	prec      int  // total precision
}

const (
	// shortFormat is the size of the buffers on the stack that hold most
	// formatted numbers.
	shortFormat = 64

	// maxOverhead is the most that String adds to the digits of the
	// coefficient: a sign, a radix, an exponent and leading zeros.
	maxOverhead = 24
)

// appendString appends the result of String to b.
func (x *Big) appendString(b []byte) []byte {
	f := formatter{prec: x.Precision()}
	return f.append(b, x, normal, x.Context.OperatingMode.exponentMarker())
}

// Use GDA formatting even for an invalid mode so that the result of
// an InvalidContext operation can be printed and marshaled.
func (m OperatingMode) exponentMarker() byte {
	if m == Go {
		return 'e'
	}
	return 'E'
}

func (f formatter) appendSign(b []byte, neg bool) []byte {
	if neg {
		return append(b, '-')
	}
	if f.sign != 0 {
		return append(b, f.sign)
	}
	return b
}

// extend adds n bytes with unspecified contents to b.
func extend(b []byte, n int) []byte {
	if n > cap(b)-len(b) {
		b = append(make([]byte, 0, len(b)+n+maxOverhead), b...)
	}
	return b[:len(b)+n]
}

// appendRepeat appends n copies of c to b, or none if n is negative.
func appendRepeat(b []byte, c byte, n int) []byte {
	if n <= 0 {
		return b
	}
	end := len(b)
	b = extend(b, n)
	fill(b[end:], c)
	return b
}

// insertRepeat inserts n copies of c at index i of b.
func insertRepeat(b []byte, i int, c byte, n int) []byte {
	end := len(b)
	b = extend(b, n)
	copy(b[i+n:], b[i:end])
	fill(b[i:i+n], c)
	return b
}

// fill sets every byte of b, which is not empty, to c.
func fill(b []byte, c byte) {
	b[0] = c
	for n := 1; n < len(b); n *= 2 {
		copy(b[n:], b[:n])
	}
}

// plainFits reports whether the length of the plain form of a finite x fits in
// an int. zeros is the number of zeros appended after the radix or, if fixed,
// the exact number of digits after it.
func (x *Big) plainFits(zeros int, fixed bool) bool {
	// Leave room for a sign, a leading zero, the radix and a carry.
	room := arith.MaxInt - 4 - x.Precision() - zeros
	switch {
	case x.exp <= 0 && !fixed:
		return -room <= x.exp
	case x.isZero() && fixed:
		return room >= 0 // regardless of x's exponent
	default:
		return max(x.exp, 0) <= room
	}
}

// append appends the formatted x to b. It returns b rather than hold it in f
// so that b can be on the caller's stack.
func (f *formatter) append(b []byte, x *Big, format format, e byte) []byte {
	if x == nil {
		return append(b, "<nil>"...)
	}

	o := x.Context.OperatingMode
	if x.isSpecial() {
		switch {
		case o != Go:
			b = append(b, x.form.String()...)
			if x.IsNaN(0) {
				b = append(b, x.PayloadDigits()...)
			}
			return b
		case x.IsNaN(0):
			return append(b, "NaN"...)
		case x.IsInf(+1):
			return append(b, "+Inf"...)
		default:
			return append(b, "-Inf"...)
		}
	}

	if x.isZero() && o == Go && !f.fixed {
		// Go mode omits the sign and exponent of zero. An explicit
		// number of places after the radix still applies.
		return append(f.appendSign(b, false), '0')
	}

	neg := x.Signbit()
	b = f.appendSign(b, neg)

	var (
		short  [shortFormat]byte
		digits = short[:0]
		exp    int
	)
	if f.prec > 0 {
		digits = x.appendCoefficient(digits)
		orig := len(digits)
		digits = roundString(digits, x.Context.RoundingMode, !neg, f.prec)
		// The exponent of the last digit depends on the number of digits
		// requested. A carry from 999 to 1000 adds a digit on the left.
		exp = int(x.exp) + orig - f.prec
		if len(digits) > f.prec && !f.fixed {
			// Keep the requested number of significant digits.
			digits = digits[:f.prec]
			exp++
		}
	} else if f.prec < 0 {
		exp = f.prec // nothing but zeros after the radix
	} else {
		digits = append(digits, '0')
	}

	// "Next, the adjusted exponent is calculated; this is the exponent, plus
	// the number of characters in the converted coefficient, less one. That
	// is, exponent+(clength-1), where clength is the length of the coefficient
	// in decimal digits.
	adj := exp + (len(digits) - 1)
	if format != sci {
		if exp <= 0 && (format == plain || adj >= -6) {
			// "If the exponent is less than or equal to zero and the adjusted
			// exponent is greater than or equal to -6 the number will be
			// converted to a character form without using exponential notation."
			//
			// - http://speleotrove.com/decimal/daconvs.html#reftostr
			return f.appendPlain(b, digits, exp)
		}

		// No decimal places, write the digits and fill with zeros.
		if format == plain && exp > 0 {
			b = append(b, digits...)
			return f.appendZeros(b, exp)
		}
	}
	return appendSci(b, digits, adj, e)
}

// appendSci appends the scientific version of digits to b.
func appendSci(b, digits []byte, adj int, e byte) []byte {
	b = append(b, digits[0])
	if len(digits) > 1 {
		b = append(b, '.')
		b = append(b, digits[1:]...)
	}

	// If negative, the call to strconv.AppendInt will add the minus sign for us.
	b = append(b, e)
	if adj > 0 {
		b = append(b, '+')
	}
	return strconv.AppendInt(b, int64(adj), 10)
}

// appendPlain appends the plain string version of digits to b.
func (f *formatter) appendPlain(b, digits []byte, exp int) []byte {
	const zeroRadix = "0."

	switch radix := len(digits) + exp; {
	// log10(digits) == scale, so immediately before digits: 0.123456
	case radix == 0:
		b = append(b, zeroRadix...)
		return append(b, digits...)

	// log10(digits) > scale, so somewhere inside digits: 123.456
	case radix > 0:
		b = append(b, digits[:radix]...)
		if radix < len(digits) {
			b = append(b, '.')
			b = append(b, digits[radix:]...)
		}
		return b

	// log10(digits) < scale, so before p "0s" and before digits: 0.00000123456
	default:
		b = append(b, zeroRadix...)
		b = f.appendZeros(b, -radix)
		return append(b, digits...)
	}
}

// appendZeros defers long runs of zeros in plain notation to avoid
// allocating a buffer proportional to an arbitrary exponent. Normal
// notation switches to scientific form well before this threshold.
func (f *formatter) appendZeros(b []byte, n int) []byte {
	if n <= 4096 {
		return appendRepeat(b, '0', n)
	}
	f.at, f.zeros = len(b), n
	return b
}
