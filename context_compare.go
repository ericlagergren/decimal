package decimal

// Compare sets z to -1, 0 or +1 according to the ordering of x and y.
// A NaN operand yields a quiet NaN. A signaling NaN raises InvalidOperation.
// Use Big.Cmp for an integer result when both operands are numbers.
func (c Context) Compare(z, x, y *Big) *Big {
	if c.CheckNaNs(z, x, y) {
		return z
	}
	return z.SetMantScale(int64(x.Cmp(y)), 0)
}

// CompareSignal is like Compare but raises InvalidOperation for any NaN.
func (c Context) CompareSignal(z, x, y *Big) *Big {
	if z.invalidContext(c) {
		return z
	}
	if x.IsNaN(0) || y.IsNaN(0) {
		z.Context.Conditions |= InvalidOperation
		c.checkNaNs(z, x, y)
		return z
	}
	return z.SetMantScale(int64(x.Cmp(y)), 0)
}

// Max sets z to the greater of x and y, applying c after selection.
// Ties and quiet NaNs follow Max. A signaling NaN raises InvalidOperation
// and yields a quiet NaN.
func (c Context) Max(z, x, y *Big) *Big {
	return c.extreme(z, x, y, false, +1)
}

// MaxAbs is like Context.Max but compares magnitudes first.
func (c Context) MaxAbs(z, x, y *Big) *Big {
	return c.extreme(z, x, y, true, +1)
}

// Min sets z to the lesser of x and y, applying c after selection.
// Ties follow Min. NaNs are handled as in Context.Max.
func (c Context) Min(z, x, y *Big) *Big {
	return c.extreme(z, x, y, false, -1)
}

// MinAbs is like Context.Min but compares magnitudes first.
func (c Context) MinAbs(z, x, y *Big) *Big {
	return c.extreme(z, x, y, true, -1)
}

func (c Context) extreme(z, x, y *Big, abs bool, want int) *Big {
	if z.invalidContext(c) {
		return z
	}
	v := extreme(x, y, abs, want)
	if c.checkNaNs(z, v, nil) {
		return z
	}
	return c.finish(z.Copy(v))
}
