package decimal

// NextToward sets z to the representable neighbor of x in the direction
// of y and returns z. Equal values retain x's exponent and take y's sign.
// A step to infinity signals overflow. A step below the minimum normal
// exponent signals underflow.
func (c Context) NextToward(z, x, y *Big) *Big {
	if x == nil || y == nil {
		return c.invalidOperand(z)
	}
	if c.CheckNaNs(z, x, y) {
		return z
	}
	switch x.Cmp(y) {
	case 0:
		return z.CopySign(x, y)
	case -1:
		c.NextPlus(z, x)
	case 1:
		c.NextMinus(z, x)
	}

	// NextPlus and NextMinus suppress range signals. NextToward
	// reports them based on the result, even for an exact step.
	if z.IsInf(0) {
		z.Context.Conditions |= Overflow | Inexact | Rounded
	} else if z.IsFinite() && z.adjusted() < c.emin() {
		z.Context.Conditions |= Underflow | Subnormal | Inexact | Rounded
		if z.isZero() {
			z.Context.Conditions |= Clamped
		}
	}
	return z
}

// NextToward sets z to the neighbor of x toward y using z.Context.
// See Context.NextToward for equal values and range signals.
func (z *Big) NextToward(x, y *Big) *Big {
	return z.Context.NextToward(z, x, y)
}
