package decimal

// RemNear sets z to x - n*y, where n is the integer nearest to x/y,
// breaking ties toward the even integer. A zero result has the sign of
// x. If n exceeds the context precision, RemNear signals DivisionImpossible.
func (c Context) RemNear(z, x, y *Big) *Big {
	if x == nil || y == nil {
		return c.invalidOperand(z)
	}
	// The exceptional cases and the preferred exponent for zero
	// are the same as for the ordinary remainder.
	if !x.IsFinite() || !y.IsFinite() || x.isZero() || y.isZero() {
		return c.Rem(z, x, y)
	}
	if z.invalidContext(c) {
		return z
	}
	if subExp(x.adjusted(), y.adjusted()) > c.precision() {
		return c.OperatingMode.setNaN(z, DivisionImpossible, qnan, quorem_)
	}

	// Keep the unrounded remainder and both operands until the
	// nearest quotient has been selected. z may alias either input.
	var q, r Big
	c.quorem(&q, &r, x, y)
	if !q.IsFinite() {
		// The operands are finite, so there was not enough storage.
		return c.OperatingMode.setNaN(z, q.Context.Conditions, qnan, 0)
	}
	q.exp = 0
	r.exp = min(x.exp, y.exp)
	if q.Precision() > c.precision() {
		return c.OperatingMode.setNaN(z, DivisionImpossible, qnan, quointprec)
	}

	var twice Big
	cmp := c.mul(&twice, &r, two.get()).CmpAbs(y)
	odd := q.compact&1 != 0
	if !q.isCompact() {
		odd = q.unscaled.Bit(0) != 0
	}
	if cmp > 0 || cmp == 0 && odd {
		// Rounding the integer away from zero can add a digit,
		// for example 999.5 -> 1000 at precision 3.
		if q.Precision() == c.precision() {
			q.form = c.add(&q, &q, 0, one.get(), 0)
			if q.Precision() > c.precision() {
				return c.OperatingMode.setNaN(z, DivisionImpossible, qnan, quointprec)
			}
		}
		// Subtract |y| with the sign of x, independently of y's sign.
		z.form = c.add(z, &r, r.form, y, r.form^signbit)
		return c.finish(z)
	}
	return c.Set(z, &r)
}

// RemNear sets z to the IEEE remainder of x and y using z.Context.
// See Context.RemNear for the quotient and tie rules.
func (z *Big) RemNear(x, y *Big) *Big {
	return z.Context.RemNear(z, x, y)
}
