package decimal

// Trim removes insignificant trailing zeros from z and returns z.
// It preserves integer zeros in ordinary notation. See Context.Trim.
func (z *Big) Trim() *Big {
	return z.Context.Trim(z)
}

// Trim removes trailing fractional zeros from z without rounding.
// For positive exponents it removes trailing coefficient zeros up to
// the context's exponent limit. It preserves the sign of zero and
// leaves infinities, NaNs and existing conditions unchanged.
func (c Context) Trim(z *Big) *Big {
	if z == nil {
		return c.invalidOperand(z)
	}
	if z.isSpecial() {
		return z
	}
	limit := 0
	if z.exp > 0 {
		limit = c.maxExponent()
	}
	return c.reduceTo(z, limit)
}
