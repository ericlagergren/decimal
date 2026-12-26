package decimal

import (
	"math"
	"math/big"

	"github.com/ericlagergren/decimal/v4/internal/arith"
)

// Shift sets z to x with its coefficient shifted by y decimal places and
// returns z. Positive counts shift left, negative counts shift right.
// The coefficient is truncated or padded on the left to the working
// precision before shifting. Vacated digits are zero. The sign and
// exponent are preserved, even for a zero result. No rounding occurs.
//
// The count must have exponent zero and magnitude no greater than the
// working precision. Shift requires a finite precision.
func (c Context) Shift(z, x, y *Big) *Big {
	return c.moveDigits(z, x, y, false)
}

// Shift shifts the coefficient of x by y decimal places. See Context.Shift.
func (z *Big) Shift(x, y *Big) *Big {
	return z.Context.Shift(z, x, y)
}

// Rotate sets z to x with its coefficient rotated by y decimal places and
// returns z. It behaves like Shift except that digits leaving either end
// reappear at the other end.
func (c Context) Rotate(z, x, y *Big) *Big {
	return c.moveDigits(z, x, y, true)
}

// Rotate rotates the coefficient of x by y decimal places. See Context.Rotate.
func (z *Big) Rotate(x, y *Big) *Big {
	return z.Context.Rotate(z, x, y)
}

func (c Context) moveDigits(z, x, y *Big, rotate bool) *Big {
	if x == nil || y == nil {
		return c.invalidOperand(z)
	}
	if c.CheckNaNs(z, x, y) {
		return z
	}
	p := c.precision()
	if p == UnlimitedPrecision {
		return c.OperatingMode.setNaN(z, InvalidContext, qnan, 0)
	}
	// Every valid count fits the compact representation, even on 64-bit systems.
	if !y.IsFinite() || y.exp != 0 || y.compact > uint64(p) {
		return c.OperatingMode.setNaN(z, InvalidOperation, qnan, 0)
	}
	if x.IsInf(0) || x.isZero() {
		return z.Copy(x)
	}

	n, right := int(y.compact), y.Signbit()
	if rotate && right {
		// A right rotation by n is a left rotation by p-n.
		n, right = p-n, false
	}
	if rotate && n == p {
		n = 0
	}
	if n == p || (right && n >= x.Precision()) {
		return z.setZero(x.form, x.exp)
	}
	if n == 0 && x.Precision() <= p {
		return z.Copy(x)
	}

	// Work on the coefficient alone. Only build powers of ten as large
	// as the input or output, regardless of the context precision.
	exp, neg, size := x.exp, x.Signbit(), x.Precision()
	v := &z.unscaled
	if x.isCompact() {
		v.SetUint64(x.compact)
	} else {
		v.Set(&x.unscaled)
	}
	if size > p {
		v.Rem(v, arith.BigPow10(uint64(p)))
	}
	if right {
		v.Quo(v, arith.BigPow10(uint64(n)))
	} else if n != 0 {
		var carry big.Int
		if size > p-n {
			base := arith.BigPow10(uint64(p - n))
			if rotate {
				carry.QuoRem(v, base, v)
			} else {
				v.Rem(v, base)
			}
		}
		if v.Sign() != 0 {
			if n > math.MaxInt32 {
				return c.OperatingMode.setNaN(z, InsufficientStorage, qnan, 0)
			}
			arith.MulBigPow10(v, v, uint64(n))
		}
		v.Add(v, &carry)
	}
	return z.SetBigMantScale(v, -exp).SetSignbit(neg)
}
