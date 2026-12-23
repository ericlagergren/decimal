package decimal

// QuantizeLike sets z to x rounded to the exponent of y. Two infinities
// return x. A single infinity signals InvalidOperation. NaNs follow the
// usual operand priority rules.
func (c Context) QuantizeLike(z, x, y *Big) *Big {
	return c.quantum(z, x, y, false)
}

// QuantizeLike rounds x to the exponent of y. See Context.QuantizeLike.
func (z *Big) QuantizeLike(x, y *Big) *Big { return z.Context.QuantizeLike(z, x, y) }

// Rescale sets z to x rounded to exponent y. The value of y must be
// integral. Positive y rounds to tens, hundreds and larger powers of ten.
// The special-value rules are the same as for QuantizeLike.
func (c Context) Rescale(z, x, y *Big) *Big { return c.quantum(z, x, y, true) }

// Rescale rounds x to exponent y. See Context.Rescale.
func (z *Big) Rescale(x, y *Big) *Big { return z.Context.Rescale(z, x, y) }

func (c Context) quantum(z, x, y *Big, rescale bool) *Big {
	if x == nil || y == nil {
		return c.invalidOperand(z)
	}
	if c.CheckNaNs(z, x, y) {
		return z
	}
	if x.IsInf(0) || y.IsInf(0) {
		if x.IsInf(0) && y.IsInf(0) {
			return z.Copy(x)
		}
		return c.OperatingMode.setNaN(z, InvalidOperation, qnan, quantinf)
	}
	// Read y before copying x, since the destination may alias either.
	exponent := y.exp
	if rescale {
		n, ok := y.Int64()
		if !ok || !y.IsInt() || n < int64(c.etiny()) || n > int64(c.emax()) {
			return c.OperatingMode.setNaN(z, InvalidOperation, qnan, quantminmax)
		}
		exponent = int(n)
	}
	return c.Quantize(z.Copy(x), -exponent)
}
