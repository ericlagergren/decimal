package decimal

import "github.com/ericlagergren/decimal/v4/internal/c"

// LogB sets z to the adjusted exponent of x, rounded to the context.
// Both infinities give positive infinity. Zero gives negative infinity
// and signals DivisionByZero.
func (ctx Context) LogB(z, x *Big) *Big {
	if x == nil {
		return ctx.invalidOperand(z)
	}
	if ctx.CheckNaNs(z, x, nil) {
		return z
	}
	if x.IsInf(0) {
		return z.SetInf(false)
	}
	if x.isZero() {
		z.Context.Conditions |= DivisionByZero
		return z.SetInf(true)
	}
	return ctx.finish(z.SetMantScale(int64(x.adjusted()), 0))
}

// LogB sets z to the adjusted exponent of x. See Context.LogB.
func (z *Big) LogB(x *Big) *Big { return z.Context.LogB(z, x) }

// ScaleB sets z to x times ten to the power y. The exponent of y
// must be zero and its magnitude must not exceed twice the sum of
// Emax and the precision. A larger or nonintegral count signals
// InvalidOperation.
func (ctx Context) ScaleB(z, x, y *Big) *Big {
	if x == nil || y == nil {
		return ctx.invalidOperand(z)
	}
	if ctx.CheckNaNs(z, x, y) {
		return z
	}
	limit := 2 * (int64(ctx.emax()) + int64(ctx.precision()))
	n, ok := y.Int64()
	if !ok || y.exp != 0 || n < -limit || n > limit {
		return ctx.OperatingMode.setNaN(z, InvalidOperation, qnan, 0)
	}
	if x.IsInf(0) {
		return z.Copy(x)
	}
	// Saturate outside the representable exponent range. In particular
	// the sum may not fit in int on 32-bit platforms.
	e := int64(x.exp)
	if n > 0 && e > int64(c.MaxScaleInf)-n {
		e = c.MaxScaleInf
	} else if n < 0 && e < -int64(c.MaxScaleInf)-n {
		e = -c.MaxScaleInf
	} else {
		e += n
	}
	z.Copy(x).exp = int(e)
	return ctx.finish(z)
}

// ScaleB sets z to x times ten to the power y. See Context.ScaleB.
func (z *Big) ScaleB(x, y *Big) *Big { return z.Context.ScaleB(z, x, y) }
