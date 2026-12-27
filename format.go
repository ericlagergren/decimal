package decimal

import (
	"bytes"
	"fmt"
	"io"
	"math/big"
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

var zero = []byte{'0'}

// roundString rounds the plain numeric string (e.g., "1234") b.
func roundString(b []byte, mode RoundingMode, pos bool, prec int) []byte {
	if prec >= len(b) {
		return append(b, bytes.Repeat(zero, prec-len(b))...)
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

// formatCompact formats the compact decimal, x, as an unsigned integer.
func formatCompact(x uint64) []byte {
	var b [20]byte
	return strconv.AppendUint(b[0:0], uint64(x), 10)
}

// formatUnscaled formats the unscaled (non-compact) decimal, unscaled, as an
// unsigned integer.
func formatUnscaled(unscaled *big.Int) []byte {
	// math/big.MarshalText never returns an error, only nil, so there's no need
	// to check for an error. Use MarshalText instead of Append because it limits
	// us to one allocation.
	b, _ := unscaled.MarshalText()
	if b[0] == '-' {
		b = b[1:]
	}
	return b
}

// noWidth indicates the width of a formatted number wasn't set.
const noWidth = -1

type format byte

const (
	normal format = iota // either sci or plain, depending on x
	plain                // forced plain
	sci                  // forced sci
)

//go:generate stringer -type=format

type formatter struct {
	w interface {
		io.Writer
		io.ByteWriter
		WriteString(string) (int, error)
	}
	sign  byte  // leading '+' or ' ' flag
	fixed bool  // prec was derived from a number of places after the radix
	prec  int   // total precision
	n     int64 // cumulative number of bytes written to w
}

func (f *formatter) WriteByte(c byte) error {
	f.n++
	return f.w.WriteByte(c)
}

func (f *formatter) WriteString(s string) (int, error) {
	m, err := f.w.WriteString(s)
	f.n += int64(m)
	return m, err
}

func (f *formatter) Write(p []byte) (n int, err error) {
	n, err = f.w.Write(p)
	f.n += int64(n)
	return n, err
}

// Use GDA formatting even for an invalid mode so that the result of
// an InvalidContext operation can be printed and marshaled.
func (m OperatingMode) exponentMarker() byte {
	if m == Go {
		return 'e'
	}
	return 'E'
}

func (f *formatter) writeSign(neg bool) {
	if neg {
		f.WriteByte('-')
	} else if f.sign != 0 {
		f.WriteByte(f.sign)
	}
}

// writeZeros writes n zeros. Unlike io.CopyN, it does not allocate.
func (f *formatter) writeZeros(n int) {
	const zeros = "0000000000000000000000000000000000000000000000000000000000000000"
	for ; n > len(zeros); n -= len(zeros) {
		if _, err := f.WriteString(zeros); err != nil {
			return
		}
	}
	if n > 0 {
		f.WriteString(zeros[:n])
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

func (f *formatter) format(x *Big, format format, e byte) {
	if x == nil {
		f.WriteString("<nil>")
		return
	}

	o := x.Context.OperatingMode
	if x.isSpecial() {
		switch {
		case o != Go:
			f.WriteString(x.form.String())
			if x.IsNaN(0) {
				f.WriteString(x.PayloadDigits())
			}
		case x.IsNaN(0):
			f.WriteString("NaN")
		case x.IsInf(+1):
			f.WriteString("+Inf")
		default:
			f.WriteString("-Inf")
		}
		return
	}

	if x.isZero() && o == Go && !f.fixed {
		// Go mode omits the sign and exponent of zero. An explicit
		// number of places after the radix still applies.
		f.writeSign(false)
		f.WriteByte('0')
		return
	}

	neg := x.Signbit()
	f.writeSign(neg)

	var (
		b   []byte
		exp int
	)
	if f.prec > 0 {
		if x.isCompact() {
			b = formatCompact(x.compact)
		} else {
			b = formatUnscaled(&x.unscaled)
		}
		orig := len(b)
		b = roundString(b, x.Context.RoundingMode, !neg, f.prec)
		// The exponent of the last digit depends on the number of digits
		// requested. A carry from 999 to 1000 adds a digit on the left.
		exp = int(x.exp) + orig - f.prec
		if len(b) > f.prec && !f.fixed {
			// Keep the requested number of significant digits.
			b = b[:f.prec]
			exp++
		}
	} else if f.prec < 0 {
		f.prec = -f.prec
		exp = -f.prec
	} else {
		b = []byte{'0'}
	}

	// "Next, the adjusted exponent is calculated; this is the exponent, plus
	// the number of characters in the converted coefficient, less one. That
	// is, exponent+(clength-1), where clength is the length of the coefficient
	// in decimal digits.
	adj := exp + (len(b) - 1)
	if format != sci {
		if exp <= 0 && (format == plain || adj >= -6) {
			// "If the exponent is less than or equal to zero and the adjusted
			// exponent is greater than or equal to -6 the number will be
			// converted to a character form without using exponential notation."
			//
			// - http://speleotrove.com/decimal/daconvs.html#reftostr
			f.formatPlain(b, exp)
			return
		}

		// No decimal places, write b and fill with zeros.
		if format == plain && exp > 0 {
			f.Write(b)
			f.writeZeros(exp)
			return
		}
	}
	f.formatSci(b, adj, e)
}

// formatSci returns the scientific version of b.
func (f *formatter) formatSci(b []byte, adj int, e byte) {
	f.WriteByte(b[0])

	if len(b) > 1 {
		f.WriteByte('.')
		f.Write(b[1:])
	}

	// If negative, the call to strconv.Itoa will add the minus sign for us.
	f.WriteByte(e)
	if adj > 0 {
		f.WriteByte('+')
	}
	f.WriteString(strconv.Itoa(adj))
}

// formatPlain returns the plain string version of b.
func (f *formatter) formatPlain(b []byte, exp int) {
	const zeroRadix = "0."

	switch radix := len(b) + exp; {
	// log10(b) == scale, so immediately before b: 0.123456
	case radix == 0:
		f.WriteString(zeroRadix)
		f.Write(b)

	// log10(b) > scale, so somewhere inside b: 123.456
	case radix > 0:
		f.Write(b[:radix])
		if radix < len(b) {
			f.WriteByte('.')
			f.Write(b[radix:])
		}

	// log10(b) < scale, so before p "0s" and before b: 0.00000123456
	default:
		f.WriteString(zeroRadix)
		f.writeZeros(-radix)
		f.Write(b)
	}
}

// TODO(eric): can we merge zeroReader and spaceReader into a "singleReader" or
// something and still maintain the same performance?

// zeroReader is an io.Reader that, when read from, only provides the character
// '0'.
type zeroReader struct{}

// Read implements io.Reader.
func (z zeroReader) Read(p []byte) (n int, err error) {
	// zeroLiterals is 16 '0' bytes. It's used to speed up zeroReader's Read
	// method.
	const zeroLiterals = "0000000000000000"
	for n < len(p) {
		m := copy(p[n:], zeroLiterals)
		if m == 0 {
			break
		}
		n += m
	}
	return n, nil
}

// spaceReader is an io.Reader that, when read from, only provides the
// character ' '.
type spaceReader struct{}

// Read implements io.Reader.
func (s spaceReader) Read(p []byte) (n int, err error) {
	// spaceLiterals is 16 ' ' bytes. It's used to speed up spaceReader's Read
	// method.
	const spaceLiterals = "                "
	for n < len(p) {
		m := copy(p[n:], spaceLiterals)
		if m == 0 {
			break
		}
		n += m
	}
	return n, nil
}

// stateWrapper is a wrapper around an io.Writer to add WriteByte and
// WriteString methods.
type stateWrapper struct{ fmt.State }

func (w stateWrapper) WriteByte(c byte) error {
	_, err := w.Write([]byte{c})
	return err
}

func (w stateWrapper) WriteString(s string) (int, error) {
	return io.WriteString(w.State, s)
}
