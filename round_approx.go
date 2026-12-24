package decimal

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
