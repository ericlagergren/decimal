package decimal

import (
	"bytes"
	"errors"
	"io"
	"math"
	"strconv"

	"github.com/ericlagergren/decimal/v4/internal/arith"
	"github.com/ericlagergren/decimal/v4/internal/c"
)

// Discard any partial coefficient or diagnostic accumulated before the
// syntax error. Otherwise those digits become a spurious NaN payload.
func (z *Big) conversionSyntax() {
	z.SetNaN(false)
	z.Context.Conditions |= ConversionSyntax
}

func (z *Big) scan(r *byteScanner) error {
	if debug {
		defer func() { z.validate() }()
	}

	// http://speleotrove.com/decimal/daconvs.html#refnumsyn
	//
	//   sign           ::=  '+' | '-'
	//   digit          ::=  '0' | '1' | '2' | '3' | '4' | '5' | '6' | '7' |
	//                       '8' | '9'
	//   indicator      ::=  'e' | 'E'
	//   digits         ::=  digit [digit]...
	//   decimal-part   ::=  digits '.' [digits] | ['.'] digits
	//   exponent-part  ::=  indicator [sign] digits
	//   infinity       ::=  'Infinity' | 'Inf'
	//   nan            ::=  'NaN' [digits] | 'sNaN' [digits]
	//   numeric-value  ::=  decimal-part [exponent-part] | infinity
	//   numeric-string ::=  [sign] numeric-value | [sign] nan
	//
	// We deviate a little by being a tad bit more forgiving. For instance,
	// we allow case-insensitive nan and infinity values.

	// Before scanning, reset it to zero
	z.SetUint64(0)

	// Sign
	neg, err := scanSign(r)
	if err != nil {
		return err
	}

	z.form, err = z.scanForm(r)
	if err != nil {
		switch err {
		case ConversionSyntax:
			z.conversionSyntax()
		default:
			return err
		}
		return nil
	}

	if z.isSpecial() {
		if neg {
			z.form |= signbit
		}
		return nil
	}

	// Mantissa (as a unsigned integer)
	if err := z.scanMant(r); err != nil {
		switch err {
		case io.EOF:
			z.form = qnan
			return io.ErrUnexpectedEOF
		case ConversionSyntax:
			z.conversionSyntax()
		default:
			return err
		}
		return nil
	}

	// Exponent
	if err := z.scanExponent(r); err != nil && err != io.EOF {
		switch err {
		case Underflow, Overflow:
			if z.isZero() {
				// Zero has no magnitude to overflow. Only its exponent
				// is out of range.
				exp := MaxScale
				if err == Underflow {
					exp = MinScale
				}
				z.setZero(0, exp).SetSignbit(neg)
				z.Context.Conditions |= Clamped
				return nil
			}
			z.xflow(MinScale, err == Overflow, neg)
		case ConversionSyntax:
			z.conversionSyntax()
		default:
			return err
		}
		return nil
	}

	// Adjust for negative values.
	if neg {
		z.form |= signbit
	}
	return nil
}

func scanSign(r *byteScanner) (bool, error) {
	ch, err := r.ReadByte()
	if err != nil {
		return false, err
	}
	switch ch {
	case '+':
		return false, nil
	case '-':
		return true, nil
	default:
		return false, r.UnreadByte()
	}
}

func (z *Big) scanForm(r *byteScanner) (form, error) {
	ch, err := r.ReadByte()
	if err != nil {
		return 0, err
	}

	if (ch >= '0' && ch <= '9') || ch == '.' {
		return finite, r.UnreadByte()
	}

	signal := false
	switch ch {
	case 'i', 'I':
		return z.scanInfinity(r)
	case 'q', 'Q':
		// OK
	case 's', 'S':
		signal = true
	case 'n', 'N':
		r.UnreadByte()
	default:
		return 0, ConversionSyntax
	}

	const (
		s = "nan"
	)
	for i := 0; i < len(s); i++ {
		ch, err := r.ReadByte()
		if err != nil {
			if err == io.EOF {
				return 0, io.ErrUnexpectedEOF
			}
			return 0, err
		}
		if ch != s[i] && ch != s[i]-('a'-'A') {
			return 0, ConversionSyntax
		}
	}

	// Keep compact diagnostics allocation-free. On overflow collect the
	// remaining digits for a single conversion, just as for a coefficient.
	var payload uint64
	var wide []byte
	for {
		ch, err := r.ReadByte()
		if err != nil {
			if err == io.EOF {
				break
			}
			return 0, err
		}
		if ch < '0' || ch > '9' {
			return 0, ConversionSyntax
		}
		d := uint64(ch - '0')
		if wide == nil && payload <= (math.MaxUint64-d)/10 {
			payload = payload*10 + d
			continue
		}
		if wide == nil {
			wide = strconv.AppendUint(nil, payload, 10)
		}
		wide = append(wide, ch)
	}
	if wide != nil {
		z.unscaled.SetString(string(wide), 10)
		payload = c.Inflated
	} else if payload == c.Inflated {
		// MaxUint64 is itself a valid diagnostic.
		z.unscaled.SetUint64(payload)
	}
	z.compact = payload

	if signal {
		return snan, nil
	}
	return qnan, nil
}

func (z *Big) scanInfinity(r *byteScanner) (form, error) {
	const (
		s = "infinity"
	)
	for i := 1; i < len(s); i++ {
		ch, err := r.ReadByte()
		if err != nil {
			if err != io.EOF {
				return 0, err
			}
			if i == len("inf") {
				return inf, nil
			}
			return 0, io.ErrUnexpectedEOF
		}
		if ch != s[i] && ch != s[i]-('a'-'A') {
			return 0, ConversionSyntax
		}
	}
	// The full spelling, like the short form, must end the input.
	if _, err := r.ReadByte(); err != io.EOF {
		if err != nil {
			return 0, err
		}
		return 0, ConversionSyntax
	}
	return inf, nil
}

func (z *Big) scanMant(r *byteScanner) (err error) {
	buf := make([]byte, 0, 20)
	seenDot := false
	dot := 0
	big := false

Loop:
	for {
		ch, err := r.ReadByte()
		if err != nil {
			if err == io.EOF {
				break Loop
			}
			return err
		}

		// Common case.
		if ch >= '0' && ch <= '9' {
			buf = append(buf, ch)

			if !big {
				d := ch - '0'
				if d >= 10 {
					return ConversionSyntax
				}
				const cutoff = math.MaxUint64/10 + 1
				if z.compact >= cutoff {
					big = true
					continue
				}
				z.compact *= 10

				if z.compact+uint64(d) < z.compact {
					big = true
					continue
				}
				z.compact += uint64(d)
			}
			continue
		}

		switch ch {
		case '.':
			if seenDot {
				// Found two dots.
				return ConversionSyntax
			}
			seenDot = true
			dot = len(buf)
		case 'e', 'E':
			// Hit the exponent: we're done here.
			if err := r.UnreadByte(); err != nil {
				return err
			}
			break Loop
		default:
			return ConversionSyntax
		}
	}

	// A lone "." has no digits. The numeric grammar requires at least one.
	if len(buf) == 0 {
		return ConversionSyntax
	}

	if big || z.compact == c.Inflated {
		// Overflow implies at least one nonzero digit. Count the digits
		// directly instead of constructing a power of ten in BigLength.
		// Keep the original buffer length for the scale below.
		digits := bytes.TrimLeft(buf, "0")
		arith.SetDigits(&z.unscaled, digits)
		z.compact = c.Inflated
		z.precision = len(digits)
	} else {
		z.precision = arith.Length(z.compact)
	}

	if seenDot {
		z.exp = -(len(buf) - dot)
	}
	return nil
}

func (z *Big) scanExponent(r *byteScanner) error {
	ch, err := r.ReadByte()
	if err != nil {
		if err == io.EOF {
			return nil
		}
		return err
	}

	switch ch {
	case 'e', 'E':
		// OK
	default:
		return ConversionSyntax
	}

	ch, err = r.ReadByte()
	if err != nil {
		if err == io.EOF {
			// "1e" has an exponent mark and no digits.
			return ConversionSyntax
		}
		return err
	}
	var neg bool
	switch ch {
	case '+':
		// OK
	case '-':
		neg = true
	default:
		r.UnreadByte()
	}

	max := uint64(arith.MaxInt)
	if neg {
		max++ // -math.MinInt
	}

	// Read all the digits even if they are out of range, since anything
	// after them is still a syntax error.
	var exp uint64
	digits, tooBig := 0, false
	for {
		ch, err := r.ReadByte()
		if err != nil {
			if err == io.EOF {
				break
			}
			return err
		}
		if ch < '0' || ch > '9' {
			return ConversionSyntax
		}
		d := uint64(ch - '0')
		if tooBig = tooBig || exp > (max-d)/10; !tooBig {
			exp = exp*10 + d
		}
		digits++
	}

	// "1e+" and "1e-" have a sign and no digits.
	if digits == 0 {
		return ConversionSyntax
	}

	if tooBig {
		if neg {
			return Underflow
		}
		return Overflow
	}

	// z.exp is at most zero here: it only holds the number of digits
	// after the radix point. Make sure that applying the exponent
	// leaves both z.exp and the adjusted exponent representable.
	if neg {
		if exp > uint64(arith.MaxInt)+1-uint64(-z.exp) {
			return Underflow
		}
		z.exp -= int(exp)
	} else {
		if exp > uint64(arith.MaxInt)+uint64(-z.exp)-uint64(z.precision-1) {
			return Overflow
		}
		z.exp += int(exp)
	}
	return nil
}

// byteScanner is an io.ByteScanner over s, or over b if it is not nil. The
// scan methods take this concrete type so that it does not escape to the heap.
type byteScanner struct {
	s string
	b []byte
	i int // next byte to read
}

func (r *byteScanner) ReadByte() (c byte, err error) {
	switch {
	case r.b != nil && r.i < len(r.b):
		c = r.b[r.i]
	case r.b == nil && r.i < len(r.s):
		c = r.s[r.i]
	default:
		return 0, io.EOF
	}
	r.i++
	return c, nil
}

func (r *byteScanner) UnreadByte() error {
	if r.i <= 0 {
		return errors.New("decimal: UnreadByte at the beginning of the input")
	}
	r.i--
	return nil
}
