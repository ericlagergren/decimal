package decimal

import "github.com/ericlagergren/decimal/v4/internal/arith"

// roundApprox sets z to the correctly rounded value of a function that f
// approximates. The absolute error of f must be less than one unit in the
// last of the requested digits. A result without the Inexact condition is
// taken to be exact.
//
// If a perturbation of the last working digit could change the rounded
// result or its conditions, roundApprox calls f again for more digits. Except
// for exact results, the function must therefore never equal a decimal with
// one digit more than the precision, or the loop would not end.
//
// The approximation is evaluated without exponent limits. If it is still
// zero, infinite or NaN, roundApprox leaves z alone and returns it.
func (c Context) roundApprox(z *Big, f func(v *Big, digits int)) *Big {
	digits := c.precision()
	if digits != UnlimitedPrecision {
		digits += 4
	}
	for {
		var v Big
		f(&v, digits)
		if !v.IsFinite() || v.isZero() {
			return &v
		}
		if v.Context.Conditions&Inexact == 0 {
			z.Context.Conditions |= v.Context.Conditions
			c.round(c.fix(z.Copy(&v)))
			return nil
		}

		if c.settled(&v, digits) {
			z.Context.Conditions |= v.Context.Conditions | Inexact | Rounded
			c.round(z.Copy(&v))
			return nil
		}

		var lo, hi Big
		work := Context{Precision: digits + 4}
		delta := New(1, digits-1-v.adjusted())
		c.finishAngle(work.Sub(&lo, &v, delta))
		c.finishAngle(work.Add(&hi, &v, delta))
		if lo.Cmp(&hi) == 0 && lo.Context.Conditions == hi.Context.Conditions {
			z.Context.Conditions |= lo.Context.Conditions
			z.Copy(&lo)
			return nil
		}
		if digits > MaxPrecision/4 {
			return v.setNaN(InvalidOperation|InsufficientStorage, qnan, 0)
		}
		digits *= 2
	}
}

// settled reports whether an error of one unit in the given digit of the
// finite nonzero v cannot affect its rounded value or conditions. It decides
// the common case where the digits to be discarded are not next to zero, one
// half or one, and the result is neither subnormal nor close to overflow.
// Then the result is inexact, and c.round completes it.
func (c Context) settled(v *Big, digits int) bool {
	// Let the discarded digits be an integer below 10**n, and the error be
	// 10**e of its units.
	n, e := v.Precision()-c.precision(), max(v.Precision()-digits, 0)
	if n <= e || n >= arith.PowTabLen {
		return false
	}
	if adj := v.adjusted(); adj < c.emin() || adj >= c.emax() {
		return false
	}
	one, _ := arith.Pow10(uint64(n))
	unit, _ := arith.Pow10(uint64(e))
	var tail uint64
	if v.isCompact() {
		tail = v.compact % one
	} else {
		tail = arith.ModWord(&v.unscaled, one)
	}
	if half := one / 2; tail >= half {
		tail -= half
	}
	return tail > unit && tail < one/2-unit
}
