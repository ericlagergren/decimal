package decimal

type trigFunc uint8

const (
	trigSin trigFunc = iota
	trigCos
	trigTan
)

func (c Context) trig(z, x *Big, fn trigFunc) *Big {
	if debug {
		x.validate()
	}
	if c.CheckNaNs(z, x, nil) {
		return z
	}
	if x.IsInf(0) {
		return c.OperatingMode.setNaN(z, InvalidOperation, qnan, 0)
	}
	if x.isZero() {
		if fn == trigCos {
			return z.SetUint64(1)
		}
		return z.setZero(x.form&signbit, 0)
	}

	// Reduction can expand a compact input into x.exp digits of pi
	// and several comparably sized temporaries. Cover the full decimal128
	// exponent range, and allow larger reductions when the caller already
	// supplied or requested that many significant digits.
	digits := max(x.Precision(), c.precision())
	if x.exp > max(8192, digits) {
		return c.OperatingMode.setNaN(z, InvalidOperation|InsufficientStorage, qnan, 0)
	}

	// If the cubic correction lies beyond both the input and output
	// digits, only its sign matters for rounding and ties.
	if fn != trigCos && x.adjusted() < -(digits/2+2) {
		delta := New(1, digits+2-x.adjusted())
		sign := x.form
		if fn == trigSin {
			sign ^= signbit
		}
		z.form = c.add(z, x, x.form, delta, sign)
		return c.finishAngle(z)
	}

	// Retry with more digits if a perturbation of the last few working
	// digits could change the rounded result or its subnormal status.
	tiny := fn == trigCos && x.adjusted() < -(c.precision()/2+2)
	for p := c.precision() + 2*defaultExtraPrecision; p <= MaxPrecision; p *= 2 {
		var sum, lo, hi Big
		if tiny || approxTrig(&sum, x, p, fn) {
			// The result is strictly between ±1 for a nonzero residual.
			neg := sum.Signbit()
			Context{Precision: p}.Sub(&sum, one.get(), New(1, c.precision()+3))
			return c.finishAngle(z.Copy(sum.SetSignbit(neg)))
		}
		if c.settled(&sum, p-2) {
			z.Context.Conditions |= Inexact | Rounded
			return c.round(z.Copy(&sum))
		}
		ctx := Context{Precision: p + 3}
		delta := New(1, p-3-sum.adjusted())
		c.finishAngle(ctx.Sub(&lo, &sum, delta))
		c.finishAngle(ctx.Add(&hi, &sum, delta))
		if lo.Cmp(&hi) == 0 && lo.Context.Conditions == hi.Context.Conditions {
			z.Context.Conditions |= lo.Context.Conditions
			return z.Copy(&lo)
		}
	}
	return c.OperatingMode.setNaN(z, InvalidOperation|InsufficientStorage, qnan, sin)
}

// finishAngle rounds a nonzero trigonometric result once. For subnormals
// the unit in the last place is fixed, even across a carry.
func (c Context) finishAngle(z *Big) *Big {
	z.Context.Conditions |= Inexact | Rounded
	if z.adjusted() > c.emax() {
		return c.fix(z)
	}
	if z.adjusted() >= c.emin() {
		return c.round(z)
	}

	tiny := c.etiny()
	z.Context.Conditions |= Subnormal | Underflow
	if z.adjusted() < tiny {
		// Distinguish the two sides of half a unit before discarding
		// the entire coefficient. This also avoids a huge divisor.
		cmp := z.CmpAbs(New(5, 1-tiny))
		if c.RoundingMode.needsInc(0, cmp, !z.Signbit()) {
			return z.setTriple(1, z.form, tiny)
		}
		z.Context.Conditions |= Clamped
		return z.setZero(z.form, tiny)
	}

	c.Quantize(z, -tiny)
	if z.exp > tiny {
		c.shiftl(z, 1)
		z.exp = tiny
	}
	return z
}
