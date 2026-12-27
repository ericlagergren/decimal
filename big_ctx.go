package decimal

import (
	"math"
	"math/big"
	"math/bits"

	"github.com/ericlagergren/decimal/v4/internal/arith"
	cst "github.com/ericlagergren/decimal/v4/internal/c"
)

// Abs sets z to the absolute value of x and returns z.
func (c Context) Abs(z, x *Big) *Big {
	if x == nil {
		return c.invalidOperand(z)
	}
	if debug {
		x.validate()
	}
	if !c.CheckNaNs(z, x, nil) {
		c.finish(z.copyAbs(x))
	}
	return z
}

// Add sets z to x + y and returns z.
func (c Context) Add(z, x, y *Big) *Big {
	if x == nil || y == nil {
		return c.invalidOperand(z)
	}
	if debug {
		x.validate()
		y.validate()
	}
	if z.invalidContext(c) {
		return z
	}

	if x.IsFinite() && y.IsFinite() {
		z.form = c.add(z, x, x.form, y, y.form)
		return c.finish(z)
	}

	// NaN + NaN
	// NaN + y
	// x + NaN
	if c.checkNaNs(z, x, y) {
		return z
	}

	if x.form&inf != 0 {
		if y.form&inf != 0 && x.form^y.form == signbit {
			// +Inf + -Inf
			// -Inf + +Inf
			return c.OperatingMode.setNaN(z, InvalidOperation, qnan, addinfinf)
		}
		// ±Inf + y
		// +Inf + +Inf
		// -Inf + -Inf
		return c.Set(z, x)
	}
	// x + ±Inf
	return c.Set(z, y)
}

// add sets z to x + y, where x and y are both finite.
//
// The (*Big).form fields are ignored and must be provided as
// separate arguments in order to facilitate Context.Sub.
func (c Context) add(z, x *Big, xform form, y *Big, yform form) form {
	// addCompact, addMixed, and addBig all require X be the
	// "shifted" number, which means X must have the greater
	// exponent.
	hi, lo := x, y
	hisign, losign := xform, yform
	if hi.exp < lo.exp {
		hi, lo = lo, hi
		hisign, losign = losign, hisign
	}

	if sign, ok := c.tryTinyAdd(z, hi, hisign, lo, losign); ok {
		return sign
	}
	if !hi.isZero() && c.excessPadding(uint64(hi.exp)-uint64(lo.exp), x, y) {
		return c.OperatingMode.setNaN(z, InvalidOperation|InsufficientStorage, qnan, 0).form
	}

	var sign form
	if hi.isCompact() {
		if lo.isCompact() {
			sign = c.addCompact(z, hi.compact, hisign, lo.compact, losign, uint64(hi.exp-lo.exp))
		} else {
			sign = c.addMixed(z, &lo.unscaled, losign, lo.exp, hi.compact, hisign, hi.exp)
		}
	} else if lo.isCompact() {
		sign = c.addMixed(z, &hi.unscaled, hisign, hi.exp, lo.compact, losign, lo.exp)
	} else {
		sign = c.addBig(z, &hi.unscaled, hisign, &lo.unscaled, losign, uint64(hi.exp-lo.exp))
	}
	z.exp = lo.exp
	return sign
}

// tryTinyAdd attempts to set z to X + Y, but only if the
// addition requires such a large shift that the result of the
// addition would be the same if Y were replaced with a smaller
// value.
//
// For example, given
//
//    X = 5 * 10^0      // 5
//    Y = 3 * 10^-99999 // 3e-99999
//
// X would have to be shifted (multiplied) by
//
//    shift = 10 ^ (0 - (-99999)) =
//            10 ^ (0 + 99999)    =
//            10^99999
//
// which is a *large* number.
//
// If the desired precision for the addition is 16, the end
// result will be
// rounded down to
//
//    5.0000000000000000
//
// making the shift entirely useless.
//
// Instead, Y can be replaced with a smaller number that rounds
// down to the same result and avoids large shifts.
//
// tryTinyAdd reports whether the "tiny" addition was performed.
func (c Context) tryTinyAdd(z *Big, X *Big, Xsign form, Y *Big, Ysign form) (form, bool) {
	// Replacing Y by a sticky digit requires a final precision rounding.
	if c.OperatingMode == Go || c.precision() == UnlimitedPrecision || X.isZero() {
		return 0, false
	}

	shift := 1
	if xp, zp := X.Precision(), c.precision(); xp <= zp {
		shift += zp - xp + 1
	}
	// If the sticky digit would lie below MinInt, no input can
	// have an adjusted exponent smaller than that.
	if X.exp < -arith.MaxInt-1+shift {
		return 0, false
	}
	exp := X.exp - shift

	if Y.adjusted() >= exp {
		return 0, false
	}

	if c.excessPadding(uint64(X.exp)-uint64(exp), X, Y) {
		return c.OperatingMode.setNaN(z, InvalidOperation|InsufficientStorage, qnan, 0).form, true
	}

	var tiny uint64
	if Y.compact != 0 {
		tiny = 1
	}

	var sign form
	if X.isCompact() {
		sign = c.addCompact(z, X.compact, Xsign, tiny, Ysign, uint64(X.exp-exp))
	} else {
		sign = c.addMixed(z, &X.unscaled, Xsign, X.exp, tiny, Ysign, exp)
	}
	z.exp = exp
	return sign, true
}

// addCompact sets z to X + Y where
//
//    X = X0 * 10^shift
//
// and returns the resulting signbit.
func (c Context) addCompact(z *Big, X0 uint64, Xsign form, Y uint64, Ysign form, shift uint64) form {
	// Test whether X0 * 10^shift fits inside a uint64. If not,
	// fall back to big.Ints.
	X, ok := arith.MulPow10(X0, shift)
	if !ok && arith.Safe(shift) {
		// The shifted operand fits in two words and exceeds Y.
		p, _ := arith.Pow10(shift)
		hi, lo := bits.Mul64(X0, p)
		var carry uint64
		if Xsign == Ysign {
			lo, carry = bits.Add64(lo, Y, 0)
			hi += carry
		} else {
			lo, carry = bits.Sub64(lo, Y, 0)
			hi -= carry
		}
		if hi == 0 && lo != cst.Inflated {
			z.compact = lo
			z.precision = arith.Length(lo)
		} else {
			arith.Set(&z.unscaled, hi, lo)
			z.compact = cst.Inflated
			z.precision = arith.BigLength(&z.unscaled)
		}
		return Xsign
	}
	if !ok {
		X0 := z.unscaled.SetUint64(X0)
		X := arith.MulBigPow10(X0, X0, shift)
		// Because hi was promoted to a big.Int, it by definition
		// is larger than lo.
		//
		// Therefore, the resulting signbit is the same as hi's
		// signbit.
		//
		// Furthermore, we do not need to check if the result of
		// the operation is zero.
		if Xsign == Ysign {
			z.precision = arith.BigLength(arith.Add(&z.unscaled, X, Y))
			z.compact = cst.Inflated
		} else {
			arith.Sub(&z.unscaled, X, Y)
			z.norm()
		}
		return Xsign
	}

	// If the signs are the same, then X + Y = ℤ≠0.
	if Ysign == Xsign {
		if sum, c := bits.Add64(X, Y, 0); c == 0 {
			z.compact = sum
			if sum == cst.Inflated {
				z.unscaled.SetUint64(cst.Inflated)
			}
			z.precision = arith.Length(z.compact)
		} else {
			arith.Set(&z.unscaled, c, sum)
			z.precision = 20
			z.compact = cst.Inflated
		}
		return Xsign
	}

	sign := Xsign
	// X + (-Y) == X - Y == -(Y - X)
	// (-X) + Y == Y - X == -(X - Y)
	diff, b := bits.Sub64(X, Y, 0)
	if b != 0 {
		sign ^= signbit
		diff = Y - X
	}

	if diff != 0 {
		z.compact = diff
		z.precision = arith.Length(z.compact)
		return sign
	}

	sign = 0
	// On a zero result:
	//
	//    Otherwise, the sign of a zero result is 0 unless either
	//    both operands were negative or the signs of the
	//    operands were different and the rounding is
	//    round-floor.
	//
	// http://speleotrove.com/decimal/daops.html#refaddsub
	if c.RoundingMode == ToNegativeInf {
		sign = Xsign ^ Ysign // either 0 or 1
	}
	sign |= Xsign & Ysign

	z.compact = 0
	z.precision = 1
	return sign
}

// addMixed sets z to X + Y where
//
//    X = X * 10^shift
//
// and returns the resulting signbit.
func (c Context) addMixed(z *Big, X *big.Int, Xform form, xs int, Y uint64, Yform form, ys int) form {
	if xs < ys {
		shift := uint64(ys - xs)
		Y0, ok := arith.MulPow10(Y, shift)
		if !ok {
			yb := alias(&z.unscaled, X).SetUint64(Y)
			yb = arith.MulBigPow10(yb, yb, shift)
			return c.addBig(z, X, Xform, yb, Yform, 0)
		}
		Y = Y0
	} else if xs > ys {
		X = arith.MulBigPow10(&z.unscaled, X, uint64(xs-ys))
	}

	if Xform == Yform {
		arith.Add(&z.unscaled, X, Y)
		z.precision = arith.BigLength(&z.unscaled)
		z.compact = cst.Inflated
	} else {
		// X > Y
		arith.Sub(&z.unscaled, X, Y)
		z.norm()
	}
	return Xform
}

// addBig sets z to X + Y where
//
//    X = X0 * 10^shift
//
// and returns the resulting signbit.
func (c Context) addBig(z *Big, X *big.Int, Xsign form, Y *big.Int, Ysign form, shift uint64) form {
	// Guard the call so we don't allocate (via alias) if we don't need to.
	if shift != 0 {
		X = arith.MulBigPow10(alias(&z.unscaled, Y), X, shift)
	}

	if Xsign == Ysign {
		z.unscaled.Add(X, Y)
		z.compact = cst.Inflated
		z.precision = arith.BigLength(&z.unscaled)
		return Xsign
	}

	sign := Xsign
	// X + (-Y) == X - Y == -(Y - X)
	// (-X) + Y == Y - X == -(X - Y)
	if X.Cmp(Y) >= 0 {
		z.unscaled.Sub(X, Y)
	} else {
		sign ^= signbit
		z.unscaled.Sub(Y, X)
	}

	if z.unscaled.Sign() == 0 {
		z.compact = 0
		z.precision = 1
		sign = 0
		if c.RoundingMode == ToNegativeInf {
			sign = Xsign ^ Ysign // either 0 or 1
		}
		return sign | Xsign&Ysign
	}

	z.norm()
	return sign
}

// Acos returns the arccosine, in radians, of x.
//
// Range:
//     Input: -1 <= x <= 1
//     Output: 0 <= Acos(x) <= pi
//
// Special cases:
//     Acos(NaN)  = NaN
//     Acos(±Inf) = NaN
//     Acos(x)    = NaN if x < -1 or x > 1
//     Acos(-1)   = pi
//     Acos(1)    = 0
func (c Context) Acos(z, x *Big) *Big {
	if debug {
		x.validate()
	}
	if c.CheckNaNs(z, x, nil) {
		return z
	}

	cmp1 := x.CmpAbs(one.get())
	if cmp1 > 0 {
		return c.OperatingMode.setNaN(z, InvalidOperation, qnan, 0)
	}

	if cmp1 == 0 && !x.Signbit() {
		return z.SetUint64(0)
	}
	return c.angleApprox(z, func(ctx Context, v *Big) { ctx.acos(v, x) })
}

// acos approximates acos(x) for -1 <= x < 1.
func (c Context) acos(z, x *Big) {
	if x.isZero() {
		c.pi2(z)
	} else {
		approxAngle(z, x, c.Precision, angleAcos)
	}
}

// Asin returns the arcsine, in radians, of x.
//
// Range:
//     Input: -1 <= x <= 1
//     Output: -pi/2 <= Asin(x) <= pi/2
//
// Special cases:
//		Asin(NaN)  = NaN
//		Asin(±Inf) = NaN
//		Asin(x)    = NaN if x < -1 or x > 1
//		Asin(±1)   = ±pi/2
func (c Context) Asin(z, x *Big) *Big {
	if debug {
		x.validate()
	}
	if c.CheckNaNs(z, x, nil) {
		return z
	}

	cmp1 := x.CmpAbs(one.get())
	if cmp1 > 0 {
		return c.OperatingMode.setNaN(z, InvalidOperation, qnan, 0)
	}

	if x.isZero() {
		return z.setZero(x.form&signbit, 0)
	}

	// asin(x) = x + x**3/6 + ...
	if digits := max(x.Precision(), c.precision()); x.adjusted() < -(digits/2 + 2) {
		return c.nudgeAngle(z, x, digits, x.form&signbit)
	}
	return c.angleApprox(z, func(ctx Context, v *Big) { approxAngle(v, x, ctx.Precision, angleAsin) })
}

// Atan returns the arctangent, in radians, of x.
//
// Range:
//     Input: all real numbers
//     Output: -pi/2 <= Atan(x) <= pi/2
//
// Special cases:
//		Atan(NaN)  = NaN
//		Atan(±Inf) = ±x * pi/2
func (c Context) Atan(z, x *Big) *Big {
	if debug {
		x.validate()
	}
	if c.CheckNaNs(z, x, nil) {
		return z
	}

	if x.IsInf(0) {
		neg := x.Signbit()
		return c.angleApprox(z, func(ctx Context, v *Big) {
			ctx.pi2(v).SetSignbit(neg)
		})
	}

	if x.isZero() {
		return z.setZero(x.form&signbit, 0)
	}

	// atan(x) = x - x**3/3 + ...
	if digits := max(x.Precision(), c.precision()); x.adjusted() < -(digits/2 + 2) {
		return c.nudgeAngle(z, x, digits, ^x.form&signbit)
	}
	return c.angleApprox(z, func(ctx Context, v *Big) {
		approxAngle(v, x, ctx.Precision, angleAtan)
	})
}

// angleApprox sets z to the correctly rounded value of an irrational number.
// f evaluates it in a context without exponent limits.
func (c Context) angleApprox(z *Big, f func(ctx Context, v *Big)) *Big {
	if c.precision() > MaxPrecision-constGuard {
		return c.OperatingMode.setNaN(z, InvalidOperation|InvalidContext|InsufficientStorage, qnan, 0)
	}
	if v := c.roundApprox(z, func(v *Big, digits int) {
		f(Context{Precision: digits + defaultExtraPrecision}, v)
		v.Context.Conditions |= Inexact | Rounded
	}); v != nil {
		return c.OperatingMode.setNaN(z, InvalidOperation|InsufficientStorage, qnan, 0)
	}
	return z
}

// nudgeAngle sets z to the rounded value of an angle that differs from x
// by less than one unit in the digit after the given number of digits.
// Only the sign of the difference matters.
func (c Context) nudgeAngle(z, x *Big, digits int, sign form) *Big {
	if c.precision() == UnlimitedPrecision {
		return c.OperatingMode.setNaN(z, InvalidOperation|InvalidContext|InsufficientStorage, qnan, 0)
	}
	delta := New(1, digits+2-x.adjusted())
	z.form = c.add(z, x, x.form, delta, sign)
	return c.finishAngle(z)
}

// Atan2 calculates arctan of y/x and uses the signs of y and x to determine
// the valid quadrant
//
// Range:
//     y input: all real numbers
//     x input: all real numbers
//     Output: -pi < Atan2(y, x) <= pi
//
// Special cases:
//     Atan2(NaN, NaN)      = NaN
//     Atan2(y, NaN)        = NaN
//     Atan2(NaN, x)        = NaN
//     Atan2(±0, x >=0)     = ±0
//     Atan2(±0, x <= -0)   = ±pi
//     Atan2(y > 0, 0)      = +pi/2
//     Atan2(y < 0, 0)      = -pi/2
//     Atan2(±Inf, +Inf)    = ±pi/4
//     Atan2(±Inf, -Inf)    = ±3pi/4
//     Atan2(y, +Inf)       = 0
//     Atan2(y > 0, -Inf)   = +pi
//     Atan2(y < 0, -Inf)   = -pi
//     Atan2(±Inf, x)       = ±pi/2
//     Atan2(y, x > 0)      = Atan(y/x)
//     Atan2(y >= 0, x < 0) = Atan(y/x) + pi
//     Atan2(y < 0, x < 0)  = Atan(y/x) - pi
func (c Context) Atan2(z, y, x *Big) *Big {
	if y == nil || x == nil {
		return c.invalidOperand(z)
	}
	if debug {
		x.validate()
		y.validate()
	}
	if c.CheckNaNs(z, y, x) {
		return z
	}

	ysign := y.form & signbit
	switch {
	case y.Sign() == 0 && !x.Signbit(), x.IsInf(+1) && !y.IsInf(0):
		// Atan2(±0, x >= +0) = ±0
		// Atan2(y, +Inf)     = ±0
		return c.fix(z.setZero(ysign, 0))
	case x.isSpecial(), x.isZero(), y.isSpecial(), y.isZero():
		return c.angleApprox(z, func(ctx Context, v *Big) {
			ctx.atan2Specials(v, x, y)
			v.form |= ysign
		})
	default:
		return c.atan2(z, y, x)
	}
}

// atan2 sets z to the correctly rounded angle for finite nonzero operands.
func (c Context) atan2(z, y, x *Big) *Big {
	// The difference of two arbitrary exponents may not fit in an int.
	limit := func(e int) int { return max(-cst.MaxScaleInf, min(e, cst.MaxScaleInf)) }
	gap := limit(y.adjusted()) - limit(x.adjusted())
	ysign := y.form & signbit

	// Near the positive x axis the angle can be arbitrarily close to y/x,
	// which can be arbitrarily close to zero. The quotient of two integers
	// cannot be so close to a decimal of limited length, however. Enough
	// digits separate it from every rounding boundary.
	digits := c.precision() + x.Precision() + y.Precision() + 5
	if !x.Signbit() && gap < -(digits/2+3) {
		var q Big
		if gap < c.etiny()-5 {
			q.setTriple(1, ysign, c.etiny()-5) // just as far below half a unit
		} else {
			Context{Precision: digits}.Quo(&q, y, x)
		}
		return c.nudgeAngle(z, &q, digits, ysign^signbit)
	}

	return c.angleApprox(z, func(ctx Context, v *Big) {
		switch {
		case gap > ctx.Precision:
			ctx.pi2(v) // the angle to the y axis is negligible
		case gap < -ctx.Precision && x.Signbit():
			ctx.pi(v) // the angle to the negative x axis is negligible
		default:
			var q Big
			ctx.Quo(&q, y, x)
			approxAngle(v, q.SetSignbit(false), ctx.Precision, angleAtan)
			if x.Signbit() {
				ctx.Sub(v, ctx.pi(&q), v)
			}
		}
		v.form |= ysign
	})
}

// atan2Specials approximates the irrational special cases of atan2.
//
// Rounding and sign handling are performed by Atan2.
func (c Context) atan2Specials(z, x, y *Big) *Big {
	if y.Sign() == 0 {
		// Atan2(0, x <= -0) = ±pi
		return c.pi(z)
	}
	if x.Sign() == 0 {
		// Atan2(y, 0) = ±pi/2
		return c.pi2(z)
	}
	if x.IsInf(0) {
		if x.IsInf(+1) {
			// Atan2(±Inf, +Inf) = ±pi/4
			return c.Quo(z, c.pi(z), four.get())
		}
		if y.IsInf(0) {
			// Atan2(±Inf, -Inf) = ±3 * pi/4
			c.Quo(z, c.pi(z), four.get())
			return c.Mul(z, z, three.get())
		}
		// Atan2(y, -Inf) = ±pi
		return c.pi(z)
	}
	if y.IsInf(0) {
		// Atan2(±Inf, x) = ±pi/2
		return c.pi2(z)
	}
	panic("unreachable")
}

// Cos returns the cosine, in radians, of x.
//
// Argument reduction signals InvalidOperation and InsufficientStorage
// if the positive exponent exceeds 8192, the input precision, and the
// requested precision.
//
// Range:
//     Input: all real numbers
//     Output: -1 <= Cos(x) <= 1
//
// Special cases:
//		Cos(NaN)  = NaN
//		Cos(±Inf) = NaN
func (c Context) Cos(z, x *Big) *Big {
	return c.trig(z, x, trigCos)
}

// Ceil sets z to the least integer value greater than or equal
// to x and returns z. Like Floor, it does not round to the precision.
func (c Context) Ceil(z, x *Big) *Big {
	if c.CheckNaNs(z, x, nil) {
		return z
	}
	negative := c.RoundingMode == ToNegativeInf
	c.RoundingMode = ToPositiveInf
	c.RoundToInt(z.Copy(x))
	if z.IsFinite() && z.isZero() {
		// The sign of a zero result follows the rules for addition.
		z.SetSignbit(negative)
	}
	return z
}

// E sets z to e rounded to the context's precision, in every operating
// mode, and returns z. An exact result is impossible, so an unlimited
// precision signals InsufficientStorage.
func (c Context) E(z *Big) *Big {
	return c.constant(z, func(ctx Context, v *Big) { ctx.e(v) })
}

// constant sets z to the correctly rounded value of an irrational constant.
func (c Context) constant(z *Big, f func(ctx Context, v *Big)) *Big {
	if z.invalidContext(c) {
		return z
	}
	return c.angleApprox(z, f)
}

// constGuard bounds the extra digits used to evaluate an irrational number.
const constGuard = 32

// constMargin is the number of digits by which an approximation of a
// constant exceeds the context's precision before it is rounded.
const constMargin = 3

// e approximates e. The context must round to nearest without exponent
// limits.
func (c Context) e(z *Big) *Big {
	if c.Precision <= constPrec {
		return c.Set(z, _E.get())
	}

	if z.invalidContext(c) {
		return z // precision plus guard digits is out of range
	}
	return c.Set(z, splitE.get(c.Precision+constMargin))
}

// halfEven returns c with the rounding mode of Exp, Log and Log10. The
// General Decimal Arithmetic specification requires round-half-even for
// them regardless of the context. Go mode uses the context's mode.
func (c Context) halfEven() Context {
	if c.OperatingMode != Go {
		c.RoundingMode = ToNearestEven
	}
	return c
}

// Exp sets z to e**x and returns z.
//
// Except in Go mode, the result is always rounded to nearest, ties to even,
// as required by the General Decimal Arithmetic specification.
func (c Context) Exp(z, x *Big) *Big {
	if x == nil {
		return c.invalidOperand(z)
	}
	if debug {
		x.validate()
	}
	if c.CheckNaNs(z, x, nil) || c.checkMathLimits(z, x, nil) {
		return z
	}

	if x.IsInf(0) {
		if x.IsInf(+1) {
			// e ** +Inf = +Inf
			return z.SetInf(false)
		}
		// e ** -Inf = 0
		return z.SetUint64(0)
	}

	if x.isZero() {
		// e ** 0 = 1
		return z.SetUint64(1)
	}

	// Use the effective precision for argument reduction and guard digits.
	c = c.dup().halfEven()
	z = c.exp(z, x)
	if z.IsFinite() && z.Sign() != 0 && z.Precision() < c.Precision {
		if s := min(c.Precision-z.Precision(), z.exp-c.etiny()); s > 0 {
			c.shiftl(z, uint64(s))
			z.exp -= s
		}
	}
	// Go mode is lossless only for addition, subtraction and multiplication.
	return c.round(c.fix(z))
}

// expRange sets z to e**x and reports true if x is so large that the result
// overflows or underflows, or so small that it is next to one.
func (c Context) expRange(z, x *Big) bool {
	t := addExp(x.exp, x.Precision())
	if t < 0 {
		t = 0
	}
	const expMax = 19
	if t > expMax {
		z.Context.Conditions |= Inexact | Rounded
		if x.Signbit() {
			z.Context.Conditions |= Subnormal | Underflow
			if c.RoundingMode.needsInc(0, -1, true) {
				z.setTriple(1, 0, c.etiny())
				return true
			}
			z.Context.Conditions |= Clamped
			z.setZero(0, c.etiny())
			return true
		}
		z.Context.Conditions |= Overflow
		if c.Precision != UnlimitedPrecision && !c.RoundingMode.overflowToInf(true) {
			maxfor(&z.unscaled, c.Precision, +1)
			z.SetBigMantScale(&z.unscaled, -c.etop())
			return true
		}
		z.SetInf(false)
		return true
	}

	// Every other result is irrational and needs guard digits.
	if c.Precision > MaxPrecision-constGuard {
		c.OperatingMode.setNaN(z, InvalidOperation|InvalidContext|InsufficientStorage, qnan, 0)
		return true
	}

	// Just below 1 the spacing is ten times finer than just above it.
	// For negative x, exp(x) > 1 + x, so half a unit is safe.
	limit := int64(9)
	if x.Signbit() {
		limit = 5
	}
	if x.adjusted() <= -c.Precision && x.CmpAbs(New(limit, c.Precision+1)) <= 0 {
		z.Context.Conditions |= Rounded | Inexact
		// A nonzero argument places exp(x) strictly on one side of
		// one, even when the nearest result is indistinguishable.
		if x.Signbit() {
			// The exact result is below one even if it rounds up to one.
			if c.emin() == 0 {
				z.Context.Conditions |= Subnormal | Underflow
			}
			if !c.RoundingMode.needsInc(9, 1, true) {
				maxfor(&z.unscaled, c.Precision, +1)
				z.SetBigMantScale(&z.unscaled, c.Precision)
				return true
			}
		} else {
			// The truncated result is 1 at precision one and 1.0... otherwise.
			last := uint64(0)
			if c.Precision == 1 {
				last = 1
			}
			if c.RoundingMode.needsInc(last, -1, true) {
				arith.Add(&z.unscaled, arith.BigPow10(uint64(c.Precision-1)), 1)
				z.SetBigMantScale(&z.unscaled, c.Precision-1)
				return true
			}
		}
		z.SetMantScale(1, 0)
		return true
	}

	return false
}

func (c Context) exp(z, x *Big) *Big {
	if c.expRange(z, x) {
		return z
	}
	work := c
	work.Precision += max(x.adjusted(), -1) + 9
	work.OperatingMode = GDA // no panic
	if z.invalidContext(work) {
		return z
	}
	if x.compact == 1 && x.exp == 0 && !x.Signbit() {
		// e ** 1 = e. Keep guard digits for the final rounding.
		z.Context.Conditions |= Inexact | Rounded
		return (Context{Precision: c.Precision + 8}).e(z)
	}

	// Keep the original argument for retries.
	if z == x {
		x = getDec(c).Copy(x)
		defer putDec(x)
	}
	z.Context.Conditions |= Inexact | Rounded
	for prec := c.Precision; ; {
		approxExp(z, x, prec+6)
		if c.settled(z, prec+5) || !c.expNeedsRefinement(z, prec) {
			if z.adjusted() < c.emin() {
				// The discarded digits of z can be zero, but those of
				// the exact result cannot.
				z.Context.Conditions |= Subnormal | Underflow
			}
			return z
		}

		// For nonzero decimal x, exp(x) cannot lie on a decimal rounding boundary.
		// Double the guard budget until the rounding decision is stable.
		extra := prec - c.Precision + 8
		if prec > MaxPrecision-extra-32 {
			return c.OperatingMode.setNaN(z, InsufficientStorage|InvalidOperation, qnan, exp)
		}
		prec += extra
	}
}

// expNeedsRefinement checks whether perturbing the approximation can
// change the rounded result. For directed modes the boundary is a
// representable number. For nearest modes it is a midpoint. Allow for an
// error of 10**-5 units in the last of prec digits.
func (c Context) expNeedsRefinement(z *Big, prec int) bool {
	if !z.IsFinite() || z.isZero() || z.adjusted() < c.etiny()-1 {
		return false
	}
	var lo, hi Big
	delta := New(1, prec+5-z.adjusted())
	work := Context{Precision: prec + 8}
	work.Sub(&lo, z, delta)
	work.Add(&hi, z, delta)
	return c.Round(&lo).Cmp(c.Round(&hi)) != 0
}

// Floor sets z to the greatest integer value less than or equal
// to x and returns z.
func (c Context) Floor(z, x *Big) *Big {
	if c.CheckNaNs(z, x, nil) {
		return z
	}
	c.RoundingMode = ToNegativeInf
	return c.RoundToInt(z.Copy(x))
}

// FMA sets z to (x * y) + u without any intermediate rounding.
func (c Context) FMA(z, x, y, u *Big) *Big {
	if x == nil || y == nil || u == nil {
		return c.invalidOperand(z)
	}
	if z.invalidContext(c) {
		return z
	}
	// Only a condition raised by this product can suppress the addition.
	// Use a temporary when z is also the addend.
	old := z.Context.Conditions
	product := z
	if z == u {
		product = WithContext(z.Context)
	}
	// Go mode can panic on a NaN in either operation. Preserve the
	// receiver's sticky flags and any new flags even during unwinding.
	defer func() { z.Context.Conditions = old | product.Context.Conditions }()
	product.Context.Conditions = 0
	c.mul(product, x, y)
	if product.Context.Conditions&InvalidOperation == 0 {
		c.Add(product, product, u)
	}
	return z.setShared(product)
}

// Hypot sets z to Sqrt(p*p + q*q) and returns z.
func (c Context) Hypot(z, p, q *Big) *Big {
	if p == nil || q == nil {
		return c.invalidOperand(z)
	}
	if c.CheckNaNs(z, p, q) {
		return z
	}
	if p.IsInf(0) || q.IsInf(0) {
		return z.SetInf(false)
	}
	if p.CmpAbs(q) < 0 {
		p, q = q, p
	}
	if p.isZero() {
		return c.fix(z.setZero(0, min(p.exp, q.exp)))
	}

	// Work on integer coefficients at a common exponent. The sum of
	// squares can be out of range even when its root is representable.
	coeff := func(a *big.Int, x *Big) {
		if x.isCompact() {
			a.SetUint64(x.compact)
		} else {
			a.Set(&x.unscaled)
		}
	}
	prec, exp := c.precision(), p.exp
	var root, sum, tmp big.Int
	coeff(&root, p)
	tail := false
	if !q.isZero() {
		gap := subExp(p.adjusted(), q.adjusted())
		// For a sufficiently large gap, the positive correction is
		// smaller than both the guard digit and the last digit of p.
		// With unlimited precision the analogous test proves that, at
		// q's exponent, the sum lies strictly between adjacent squares.
		if prec == UnlimitedPrecision && gap > max(p.Precision(), q.Precision())+1 {
			return c.OperatingMode.setNaN(z, InvalidOperation|InvalidContext|InsufficientStorage, qnan, 0)
		}
		if gap > max(prec, p.Precision())+1 {
			tail = true
		} else {
			exp = min(p.exp, q.exp)
			coeff(&tmp, q)
			arith.MulBigPow10(&root, &root, uint64(p.exp-exp))
			arith.MulBigPow10(&tmp, &tmp, uint64(q.exp-exp))
			sum.Mul(&root, &root)
			sum.Add(&sum, tmp.Mul(&tmp, &tmp))
			arith.SqrtRem(&root, &tmp, &sum)
			tail = tmp.Sign() != 0
		}
	}

	// Keep one guard digit and remember whether any later digit
	// is nonzero, so a near tie cannot become an exact tie.
	adj := exp + arith.BigLength(&root) - 1
	target := max(adj-prec+1, c.etiny())
	if tail {
		if prec == UnlimitedPrecision {
			return c.OperatingMode.setNaN(z, InvalidOperation|InvalidContext|InsufficientStorage, qnan, 0)
		}
		if n := exp - target + 1; n > 0 {
			if sum.Sign() == 0 {
				arith.MulBigPow10(&root, &root, uint64(n))
			} else {
				arith.MulBigPow10(&sum, &sum, 2*uint64(n))
				arith.SqrtRem(&root, &tmp, &sum)
			}
			exp -= n
		}
	}

	if adj < c.emin() {
		z.Context.Conditions |= Subnormal
	}
	if shift := target - exp; shift > 0 {
		z.Context.Conditions |= Rounded
		cmp := -1
		if adj < target-1 {
			// Avoid constructing a power of ten for a distant underflow.
			root.SetUint64(0)
			tail = true
		} else {
			divisor := arith.BigPow10(uint64(shift))
			root.QuoRem(&root, divisor, &tmp)
			cmp = tmp.Lsh(&tmp, 1).Cmp(divisor)
			if cmp == 0 && tail {
				cmp = 1
			}
			tail = tail || tmp.Sign() != 0
		}
		exp = target
		if tail {
			z.Context.Conditions |= Inexact
			if c.RoundingMode.needsIncBig(&root, cmp, true) {
				root.Add(&root, cst.OneInt)
				if arith.BigLength(&root) > prec {
					root.Quo(&root, cst.TenInt)
					exp++
				}
			}
			if adj < c.emin() {
				z.Context.Conditions |= Underflow
				if root.Sign() == 0 {
					z.Context.Conditions |= Clamped
				}
			}
		}
	}

	// A carry during rounding can itself cause overflow.
	if exp+arith.BigLength(&root)-1 > c.emax() {
		z.Context.Conditions |= Overflow | Inexact | Rounded
		if prec == UnlimitedPrecision || c.RoundingMode.overflowToInf(true) {
			return z.SetInf(false)
		}
		maxfor(&root, prec, +1)
		exp = c.etop()
	}
	return c.fix(z.SetBigMantScale(&root, -exp))
}

// Log sets z to the natural logarithm of x and returns z.
// It rounds like Exp.
func (c Context) Log(z, x *Big) *Big {
	if x == nil {
		return c.invalidOperand(z)
	}
	if debug {
		x.validate()
	}
	if c.CheckNaNs(z, x, nil) || c.checkMathLimits(z, x, nil) {
		return z
	}
	if c.logSpecials(z, x) {
		return z
	}
	if x.Cmp(one.get()) == 0 {
		return z.SetUint64(0)
	}
	return c.logRounded(z, x, false)
}

// logRounded sets z to the correctly rounded value of log(x), or log10(x)
// if ten. The result must be irrational, so that more digits always settle
// the rounding decision.
func (c Context) logRounded(z, x *Big, ten bool) *Big {
	if c.precision() > MaxPrecision-constGuard {
		return c.OperatingMode.setNaN(z, InvalidOperation|InvalidContext|InsufficientStorage, qnan, 0)
	}
	c = c.halfEven()
	if v := c.roundApprox(z, func(v *Big, digits int) {
		approxLog(v, x, digits+1, ten)
		v.Context.Conditions |= Inexact | Rounded // even for a cached constant
	}); v != nil {
		return c.OperatingMode.setNaN(z, InvalidOperation|InsufficientStorage, qnan, 0)
	}
	return z
}

// Log10 sets z to the common logarithm of x and returns z.
// It rounds like Exp.
func (c Context) Log10(z, x *Big) *Big {
	if x == nil {
		return c.invalidOperand(z)
	}
	if debug {
		x.validate()
	}
	if c.CheckNaNs(z, x, nil) || c.checkMathLimits(z, x, nil) {
		return z
	}

	if c.logSpecials(z, x) {
		return z
	}

	// If x is a power of 10 the result is the exponent and exact.
	var tpow bool
	if x.isCompact() {
		tpow = arith.PowOfTen(x.compact)
	} else {
		tpow = arith.PowOfTenBig(&x.unscaled, x.Precision())
	}
	if tpow {
		z.SetMantScale(int64(x.adjusted()), 0)
		c = c.halfEven()
		return c.round(c.fix(z))
	}
	return c.logRounded(z, x, true)
}

// logSpecials checks for special values (Inf, NaN, 0) for
// logarithms.
func (c Context) logSpecials(z, x *Big) bool {
	if s := x.Sign(); s <= 0 {
		if s == 0 {
			// log 0 = -Inf
			z.SetInf(true)
		} else {
			// log -x is undefined.
			c.OperatingMode.setNaN(z, InvalidOperation, qnan, 0)
		}
		return true
	}

	if x.IsInf(+1) {
		// log +Inf = +Inf
		z.SetInf(false)
		return true
	}
	return false
}

// Mul sets z to x * y and returns z.
func (c Context) Mul(z, x, y *Big) *Big {
	if x == nil || y == nil {
		return c.invalidOperand(z)
	}
	if z.invalidContext(c) {
		return z
	}
	return c.finish(c.mul(z, x, y))
}

// mul is the implementation of Mul.
func (c Context) mul(z, x, y *Big) *Big {
	if debug {
		x.validate()
		y.validate()
	}

	sign := x.form&signbit ^ y.form&signbit

	if x.IsFinite() && y.IsFinite() {
		z.form = finite | sign
		z.exp = addExp(x.exp, y.exp)

		// Multiplication is simple, so inline it.
		if x.isCompact() {
			if y.isCompact() {
				hi, lo := bits.Mul64(x.compact, y.compact)
				if hi == 0 {
					z.compact = lo
					if lo == cst.Inflated {
						z.unscaled.SetUint64(cst.Inflated)
					}
					z.precision = arith.Length(lo)
					return z
				}
				arith.Set(&z.unscaled, hi, lo)
			} else { // y.isInflated
				arith.Mul(&z.unscaled, &y.unscaled, x.compact)
			}
		} else if y.isCompact() { // x.isInflated
			arith.Mul(&z.unscaled, &x.unscaled, y.compact)
		} else {
			z.unscaled.Mul(&x.unscaled, &y.unscaled)
		}
		return z.norm()
	}

	// NaN * NaN
	// NaN * y
	// x * NaN
	if c.checkNaNs(z, x, y) {
		return z
	}

	// At least one operand is infinite. Only finite operands can be
	// tested for zero, even when both operands alias the destination.
	if !(x.IsFinite() && x.isZero() || y.IsFinite() && y.isZero()) {
		// ±Inf * y
		// x * ±Inf
		// ±Inf * ±Inf
		return z.SetInf(sign != 0)
	}

	// 0 * ±Inf
	// ±Inf * 0
	return c.OperatingMode.setNaN(z, InvalidOperation, qnan, mul0inf)
}

// Neg sets z to -x and returns z.
//
// If x is positive infinity, z will be set to negative infinity
// and vice versa. If x == 0, z will be set to zero. It is an
// error if x is a NaN value
func (c Context) Neg(z, x *Big) *Big {
	if x == nil {
		return c.invalidOperand(z)
	}
	if debug {
		x.validate()
	}
	if !c.CheckNaNs(z, x, nil) {
		xform := x.form // copy in case z == x
		z.copyAbs(x)
		if !z.IsFinite() || z.compact != 0 || c.RoundingMode == ToNegativeInf {
			z.form = xform ^ signbit
		}
	}
	return c.finish(z)
}

// NextMinus sets z to the greatest representable number less than x.
// Negative infinity is unchanged. A zero result is positive.
func (c Context) NextMinus(z, x *Big) *Big {
	return c.next(z, x, ToNegativeInf)
}

// NextPlus sets z to the least representable number greater than x.
// Positive infinity is unchanged. A zero result is negative.
func (c Context) NextPlus(z, x *Big) *Big {
	return c.next(z, x, ToPositiveInf)
}

func (c Context) next(z, x *Big, direction RoundingMode) *Big {
	if x == nil {
		return c.invalidOperand(z)
	}
	if debug {
		x.validate()
	}
	if c.CheckNaNs(z, x, nil) {
		return z
	}

	down := direction == ToNegativeInf
	if x.IsInf(0) && x.Signbit() == down {
		return z.Copy(x)
	}
	if c.precision() == UnlimitedPrecision {
		// Without a precision limit there is no adjacent finite value.
		return c.OperatingMode.setNaN(z, InvalidOperation|InvalidContext, qnan, 0)
	}
	if x.IsInf(0) {
		maxfor(&z.unscaled, c.precision(), 1)
		return z.SetBigMantScale(&z.unscaled, -c.etop()).SetSignbit(!down)
	}
	if x.isZero() {
		return z.setTriple(1, 0, c.etiny()).SetSignbit(down)
	}

	// A directed rounding that changes x already gives the neighbor.
	// Stepping first can skip it, e.g. 1.2399999 toward +Inf at
	// precision 3 and Emin -2. Keep these flags private even if z == x.
	c.OperatingMode = GDA
	c.RoundingMode = direction
	var rounded Big
	if x.Precision() > c.precision() || x.exp < c.etiny() || x.adjusted() > c.emax() {
		c.Round(rounded.Copy(x))
		if rounded.Context.Conditions&Inexact != 0 {
			return z.Copy(&rounded)
		}
		x = &rounded
	}

	// x is representable. Move by less than one unit at Etiny and
	// round in the requested direction, including in Go mode.
	old := z.Context.Conditions
	delta := new(Big).SetMantScale(1, -c.etiny()+1).SetSignbit(down)
	c.Add(z, x, delta)
	z.Context.Conditions = old
	return z
}

// pi2 sets z to the mathematical constant pi / 2 and returns z.
func (c Context) pi2(z *Big) *Big {
	if c.Precision <= constPrec {
		return c.Set(z, _Pi2.get())
	}
	return c.Quo(z, c.pi(z), two.get())
}

// pi sets z to the mathematical constant pi and returns z.
func (c Context) pi(z *Big) *Big {
	if c.Precision <= constPrec {
		return c.Set(z, _Pi.get())
	}
	if z.invalidContext(c) {
		return z // precision plus guard digits is out of range
	}
	return c.Set(z, splitPi.get(c.Precision+constMargin))
}

// Pi sets z to pi rounded to the context's precision, in every operating
// mode, and returns z. An exact result is impossible, so an unlimited
// precision signals InsufficientStorage.
func (c Context) Pi(z *Big) *Big {
	return c.constant(z, func(ctx Context, v *Big) { ctx.pi(v) })
}

// Plus sets z to +x and returns z. A negative zero becomes positive
// unless rounding toward negative infinity. A signaling NaN is quieted
// and raises InvalidOperation. Use Set to preserve these input forms.
func (c Context) Plus(z, x *Big) *Big {
	if x == nil {
		return c.invalidOperand(z)
	}
	// Unary plus adds positive zero at the operand's exponent. Avoid
	// adding a zero limb to finite nonzero coefficients. In particular,
	// a negative value that rounds to zero must retain its sign.
	if x.IsFinite() && !x.isZero() {
		if z.invalidContext(c) {
			return z
		}
		return c.Set(z, x)
	}
	return c.Add(z, new(Big).setZero(0, x.exp), x)
}

// TODO(eric): (c Context) Pow(z, x, y, m *Big) *Big

// Pow sets z to x**y and returns z.
func (c Context) Pow(z, x, y *Big) *Big {
	if x == nil || y == nil {
		return c.invalidOperand(z)
	}
	if c.CheckNaNs(z, x, y) || c.checkMathLimits(z, x, y) {
		return z
	}

	if y.Sign() == 0 {
		if x.Sign() == 0 {
			// 0 ** 0 is undefined.
			return c.OperatingMode.setNaN(z, InvalidOperation, qnan, 0)
		}
		return z.SetUint64(1)
	}
	integral := y.IsInt()
	if x.Sign() < 0 && !integral {
		return c.OperatingMode.setNaN(z, InvalidOperation, qnan, 0)
	}
	if x.Sign() == 0 || x.IsInf(0) {
		// Only odd integer powers preserve a negative sign. A positive
		// decimal exponent makes y even without expanding its coefficient.
		neg := x.Signbit() && integral && y.exp <= 0 && y.Int(nil).Bit(0) != 0
		// A negative power interchanges zero and infinity.
		if x.IsInf(0) != y.Signbit() {
			return z.SetInf(neg)
		}
		return z.SetUint64(0).SetSignbit(neg)
	}

	if integral {
		// An unscaled ±1 needs only the parity of y. A positive
		// exponent makes y even, however many digits it represents.
		// Keep scaled bases such as 1.00 on the usual path so that
		// positive powers retain their preferred exponent.
		if x.exp == 0 && x.compact == 1 {
			neg := x.Signbit() && y.exp <= 0 && y.Int(nil).Bit(0) != 0
			return z.SetUint64(1).SetSignbit(neg)
		}
		return c.powIntegral(z, x, y)
	}

	// Infinite exponents have exact limiting values except at one.
	cmp := x.Cmp(one.get())
	if y.IsInf(0) && cmp != 0 {
		if (cmp > 0) != y.Signbit() {
			return z.SetInf(false)
		}
		return z.SetUint64(0)
	}

	prec := c.precision()
	switch {
	case cmp == 0:
		z.SetUint64(1)
	case y.Cmp(ptFive.get()) == 0:
		// Sqrt uses half-even. For other modes keep enough digits
		// to distinguish a midpoint by squaring it at the input scale.
		if c.RoundingMode == ToNearestEven || prec == UnlimitedPrecision {
			c.Sqrt(z, x)
		} else {
			work := Context{Precision: min(MaxPrecision, max(x.Precision(), 2*prec)+3)}
			work.Sqrt(z, x)
			c.round(c.fix(z))
		}
	case prec == UnlimitedPrecision:
		return c.OperatingMode.setNaN(z, InvalidOperation|InvalidContext|InsufficientStorage, qnan, 0)
	case y.adjusted() < -prec-20:
		// |y*ln(x)| < 10**-prec for every exponent of x. Only the side
		// of one on which the power lies matters.
		delta := New(1, prec+3)
		delta.SetSignbit((cmp > 0) == y.Signbit())
		work := Context{Precision: prec + 4}
		var v Big
		c.finishAngle(work.Add(&v, one.get(), delta))
		z.Context.Conditions |= v.Context.Conditions
		return z.Copy(&v)
	default:
		// The power is irrational unless x is a perfect power. Look for
		// a root only if the first attempt falls too close to a boundary.
		attempts := 0
		base, power, exact := x, y, false
		v := c.roundApprox(z, func(v *Big, digits int) {
			if attempts++; attempts == 2 {
				base, power, exact = rationalPower(x, y)
			}
			ctx := Context{Precision: digits}
			if exact {
				ctx.powInt(v, base, power)
			} else {
				ctx.powDec(v, base, power)
			}
		})
		if v != nil {
			return c.powRange(z, v, false)
		}
	}

	// Unlike square root, a non-integral power has full precision
	// and signals Inexact and Rounded even for a perfect square.
	if prec != UnlimitedPrecision && z.IsFinite() && !z.isZero() {
		z.Context.Conditions |= Inexact | Rounded
		if z.adjusted() < c.emin() {
			z.Context.Conditions |= Subnormal | Underflow
		}
		if n := min(prec-z.Precision(), z.exp-c.etiny()); n > 0 {
			c.shiftl(z, uint64(n))
			z.exp -= n
		}
	}
	return z
}

// powIntegral sets z to the correctly rounded value of x**y for the nonzero
// integer y and finite nonzero x.
func (c Context) powIntegral(z, x, y *Big) *Big {
	// A positive decimal exponent makes y even.
	neg := x.Signbit() && y.exp <= 0 && y.Int(nil).Bit(0) != 0

	// Do not expand an exponent that settles the result by its size alone.
	if n := y.adjusted(); n > 19 {
		// |ln(x)| >= |d| / max(1, |x|) for d = |x| - 1. Values of x
		// outside [0.1, 10) have |log10(x)| >= 1.
		scale, sign := 0, x.adjusted()
		if sign == 0 || sign == -1 {
			var d Big
			ContextUnlimited.Sub(&d, d.CopyAbs(x), one.get())
			if d.isZero() {
				return c.powOne(z, x, y, neg)
			}
			scale, sign = min(0, d.adjusted()), d.Sign()
		}
		// The adjusted exponent of the result exceeds 10**20.
		if n+scale-2 > 20 {
			v := new(Big)
			if (sign > 0) != y.Signbit() {
				v.SetInf(false)
			}
			return c.powRange(z, v, neg)
		}
	}

	if v := c.roundApprox(z, func(v *Big, digits int) {
		ctx := Context{Precision: digits}
		ctx.powInt(v, x, y)
	}); v != nil {
		return c.powRange(z, v, neg)
	}
	return z
}

// powOne sets z to x**y where |x| is one and y is too large to expand.
// Positive powers of 1.00 gain two fractional zeros per factor.
func (c Context) powOne(z, x, y *Big, neg bool) *Big {
	if x.exp == 0 || y.Signbit() {
		return z.SetUint64(1).SetSignbit(neg)
	}
	if c.precision() == UnlimitedPrecision {
		return c.OperatingMode.setNaN(z, InvalidOperation|InvalidContext|InsufficientStorage, qnan, 0)
	}
	z.SetUint64(1)
	n := min(c.precision()-1, -c.etiny())
	c.shiftl(z, uint64(n))
	z.exp = -n
	z.Context.Conditions |= Rounded
	return c.finish(z.SetSignbit(neg))
}

// powRange sets z to the result of a power whose approximation v left the
// full exponent range. The exact power is finite and nonzero, so the
// endpoint depends on the rounding mode.
func (c Context) powRange(z, v *Big, neg bool) *Big {
	var sign form
	if neg {
		sign = signbit
	}
	switch {
	case v.IsNaN(0):
		return c.OperatingMode.setNaN(z, v.Context.Conditions, qnan, 0)
	case v.IsInf(0):
		z.Context.Conditions |= Overflow | Inexact | Rounded
		if c.precision() == UnlimitedPrecision || c.RoundingMode.overflowToInf(!neg) {
			return z.SetInf(neg)
		}
		maxfor(&z.unscaled, c.precision(), +1)
		return z.SetBigMantScale(&z.unscaled, -c.etop()).SetSignbit(neg)
	default:
		z.Context.Conditions |= Subnormal | Underflow | Inexact | Rounded
		if c.RoundingMode.needsInc(0, -1, !neg) {
			return z.setTriple(1, sign, c.etiny())
		}
		z.Context.Conditions |= Clamped
		return z.setZero(sign, c.etiny())
	}
}

// rationalPower rewrites x**y as s**n for an integer n if the power is
// rational. Both x > 0 and x != 1 are required, and y must not be integral.
func rationalPower(x, y *Big) (s, n *Big, ok bool) {
	// For y = n/d in lowest terms, x must be the d-th power of a decimal
	// s != 1. That bounds d by the size of x. The coefficient of y can
	// cancel fewer than four factors of two or five per digit.
	if -y.exp > 4*y.Precision()+64 {
		return x, y, false
	}
	r := y.Rat(nil)
	limit := 4 * (int64(x.Precision()) + int64(arith.Abs(int64(x.exp))) + 1)
	if !r.Denom().IsInt64() || r.Denom().Int64() > limit {
		return x, y, false
	}
	d := new(Big).SetBigMantScale(r.Denom(), 0)
	inv := ContextUnlimited.Quo(new(Big), one.get(), d)

	// The root has at most as many digits as x.
	ctx := Context{Precision: x.Precision() + 3}
	s = ctx.powDec(new(Big), x, inv)
	s = ctx.Reduce(s)
	check := ctx.powInt(new(Big), s, d)
	if check.Context.Conditions&Inexact != 0 || check.Cmp(x) != 0 {
		return x, y, false
	}
	return s, new(Big).SetBigMantScale(r.Num(), 0), true
}

// powInt sets z = x**y for the integer y. The relative error is less than
// 10**-c.Precision. The result is exact unless Inexact is raised.
func (c Context) powInt(z, x, y *Big) *Big {
	ctx := Context{
		// Repeated squaring amplifies early rounding errors by up
		// to the exponent. Keep its digit count plus guard digits.
		Precision: min(UnlimitedPrecision, addExp(c.precision()+y.Precision()+8, -y.Scale())),
	}

	if yy, ok := y.Uint64(); ok {
		return ctx.powUint64(z, x, yy)
	}

	x0 := getDec(ctx)
	if y.Signbit() {
		if ctx.Precision < UnlimitedPrecision {
			ctx.Precision++
		}
		ctx.Quo(x0, one.get(), x)
	} else {
		x0.Copy(x)
	}
	// Read the exponent before initializing z, which may alias y.
	y0 := y.Int(nil)
	y0.Abs(y0)
	z.SetUint64(1)
	for y0.Sign() != 0 {
		if y0.Bit(0) != 0 {
			ctx.Mul(z, z, x0)
			if !z.IsFinite() || z.isZero() {
				break
			}
		}
		y0.Rsh(y0, 1)
		if y0.Sign() == 0 {
			break
		}
		ctx.Mul(x0, x0, x0)
		if x0.IsNaN(0) {
			z.Context.Conditions |= x0.Context.Conditions
			putDec(x0)
			return c.OperatingMode.setNaN(z, 0, qnan, 0)
		}
	}
	z.Context.Conditions |= x0.Context.Conditions
	putDec(x0)
	return z
}

// powUint64 sets z = x**y.
func (c Context) powUint64(z, x *Big, y uint64) *Big {
	x0 := getDec(c).Copy(x)
	x0.Context.Conditions = 0

	z.SetUint64(1)
	for y != 0 {
		if y&1 != 0 {
			c.Mul(z, z, x0)
			if !z.IsFinite() || z.isZero() {
				break
			}
		}
		y >>= 1
		if y == 0 {
			break
		}
		c.Mul(x0, x0, x0)
		if x0.IsNaN(0) {
			z.Context.Conditions |= x0.Context.Conditions
			putDec(x0)
			return c.OperatingMode.setNaN(z, 0, qnan, 0)
		}
	}
	z.Context.Conditions |= x0.Context.Conditions
	putDec(x0)
	return z
}

// powDec sets z = x**y for a decimal y.
func (c Context) powDec(z, x, y *Big) *Big {
	// The result is irrational or rounded, and its logarithm needs up to
	// powGuard more digits.
	const powGuard = 5 + 22
	if c.precision() > MaxPrecision-constGuard-powGuard {
		return c.OperatingMode.setNaN(z, InvalidOperation|InvalidContext|InsufficientStorage, qnan, 0)
	}
	if z == y {
		y = getDec(c).Copy(y)
		defer putDec(y)
	}
	neg := x.Signbit()
	if neg {
		x = getDec(c).CopyAbs(x)
		defer putDec(x)
	}

	// Each integer digit of y*log(x) requires another digit of log(x). An
	// exponent with more than 19 digits overflows or underflows, however.
	// Intermediate results may lie outside the exponent range of c.
	digits := y.adjusted() + 1 + arith.Length(3*uint64(arith.Abs(int64(x.adjusted())))+3)
	work := Context{Precision: c.precision() + 5 + max(0, min(digits, 22))}
	work.Mul(z, y, approxLog(z, x, work.Precision, false))
	work.Precision = c.precision() + 5
	if !work.expRange(z, z) {
		work.fix(approxExp(z, z, work.Precision))
	}
	z.Context.Conditions |= Inexact | Rounded
	if neg && z.IsFinite() {
		z.CopyNeg(z)
	}
	return z
}

// Quantize sets z to the number equal in value and sign to z with the scale, n.
//
// In order to perform truncation, set the Context's RoundingMode to ToZero.
func (c Context) Quantize(z *Big, n int) *Big {
	if debug {
		z.validate()
	}
	if z.invalidContext(c) {
		return z
	}

	n = -n
	if z.isSpecial() {
		if z.form&inf != 0 {
			return c.OperatingMode.setNaN(z, InvalidOperation, qnan, quantinf)
		}
		c.checkNaNs(z, z, nil)
		return z
	}

	if n > c.emax() || n < c.etiny() {
		return c.OperatingMode.setNaN(z, InvalidOperation, qnan, quantminmax)
	}

	if z.isZero() {
		z.exp = n
		return c.fix(z)
	}

	if z.adjusted() > c.emax() {
		return c.OperatingMode.setNaN(z, InvalidOperation, qnan, quantminmax)
	}
	shift := z.exp - n
	if z.Precision()+shift > c.precision() {
		return c.OperatingMode.setNaN(z, InvalidOperation, qnan, quantprec)
	}
	if shift > 0 && c.excessPadding(uint64(shift), z, z) {
		return c.OperatingMode.setNaN(z, InvalidOperation|InsufficientStorage, qnan, 0)
	}

	z.exp = n
	if shift > 0 {
		c.shiftl(z, uint64(shift))
	} else if shift < 0 {
		prev := z.Context.Conditions
		z.Context.Conditions |= Rounded
		m := c.RoundingMode
		neg := z.form & signbit
		switch {
		case -shift > z.Precision():
			// All digits lie below the rounding digit.
			z.setZero(neg, n)
			if m.needsInc(0, -1, neg == 0) {
				z.compact = 1
			}
			z.Context.Conditions |= Inexact
		case z.isCompact() && arith.Safe(uint64(-shift)):
			y, _ := arith.Pow10(uint64(-shift))
			z.quo(m, z.compact, neg, y, 0)
		default:
			if z.isCompact() {
				z.unscaled.SetUint64(z.compact)
			}
			z.quoBig(m, &z.unscaled, neg, arith.BigPow10(uint64(-shift)), 0)
		}

		// Division normalizes a carry by raising the exponent. Quantize
		// must keep the requested exponent or signal InvalidOperation.
		if z.exp != n {
			if z.adjusted() > c.emax() {
				z.Context.Conditions = prev
				return c.OperatingMode.setNaN(z, InvalidOperation, qnan, quantminmax)
			}
			if z.Precision() >= c.precision() {
				z.Context.Conditions = prev
				return c.OperatingMode.setNaN(z, InvalidOperation, qnan, quantprec)
			}
			c.shiftl(z, 1)
			z.exp = n
		}
	}
	// The quantum is at least Etiny, so fix cannot signal Underflow.
	return c.fix(z)
}

// Quo sets z to x / y and returns z.
func (c Context) Quo(z, x, y *Big) *Big {
	if x == nil || y == nil {
		return c.invalidOperand(z)
	}
	if debug {
		x.validate()
		y.validate()
	}
	if z.invalidContext(c) {
		return z
	}

	sign := (x.form & signbit) ^ (y.form & signbit)
	if x.isSpecial() || y.isSpecial() {
		// NaN / NaN
		// NaN / y
		// x / NaN
		if c.checkNaNs(z, x, y) {
			return z
		}

		if x.form&inf != 0 {
			if y.form&inf != 0 {
				// ±Inf / ±Inf
				return c.OperatingMode.setNaN(z, InvalidOperation, qnan, quoinfinf)
			}
			// ±Inf / y
			return z.SetInf(sign != 0)
		}
		// x / ±Inf
		z.Context.Conditions |= Clamped
		return z.setZero(sign, c.etiny())
	}

	if y.isZero() {
		if x.isZero() {
			// 0 / 0
			return c.OperatingMode.setNaN(z, InvalidOperation|DivisionUndefined, qnan, quo00)
		}
		// x / 0
		z.Context.Conditions |= DivisionByZero
		return z.SetInf(sign != 0)
	}
	if x.isZero() {
		// 0 / y
		return c.fix(z.setZero(sign, subExp(x.exp, y.exp)))
	}

	ideal := subExp(x.exp, y.exp)
	m, prec := c.RoundingMode, c.precision()
	if prec == UnlimitedPrecision {
		m = unnecessary
		prec = x.Precision() + int(math.Ceil(10*float64(y.Precision())/3))
	}

	// Find the quotient's adjusted exponent before rounding. Equal
	// significands give an exact power of ten, not an extra digit.
	adj := subExp(x.adjusted(), y.adjusted())
	var xb, yb *big.Int
	if x.isCompact() && y.isCompact() {
		if cmpNorm(y.compact, y.Precision(), x.compact, x.Precision()) {
			adj = subExp(adj, 1)
		}
	} else {
		xb, yb = &x.unscaled, &y.unscaled
		if x.isCompact() {
			xb = new(big.Int).SetUint64(x.compact)
		} else if y.isCompact() {
			yb = new(big.Int).SetUint64(y.compact)
		}
		if cmpNormBig(&z.unscaled, yb, y.Precision(), xb, x.Precision()) {
			adj = subExp(adj, 1)
		}
	}

	if ideal >= cst.MaxScaleInf {
		// Overflow regardless of the coefficients. The exponents may
		// have saturated, so the arithmetic below does not apply.
		return c.fix(z.setTriple(1, sign, cst.MaxScaleInf))
	}

	// Avoid constructing a huge denominator for values below half
	// the smallest representable unit.
	if adj < c.etiny()-1 {
		if m == unnecessary {
			// Match the inexact path in quo and quoBig.
			z.Context.Conditions |= Inexact | Rounded
			return c.OperatingMode.setNaN(z, InvalidOperation|InvalidContext|InsufficientStorage, qnan, quotermexp)
		}
		z.setZero(sign, c.etiny())
		z.Context.Conditions |= Subnormal | Underflow | Inexact | Rounded
		if m.needsInc(0, -1, sign == 0) {
			z.compact = 1
		} else {
			z.Context.Conditions |= Clamped
		}
		return z
	}

	// Divide once at the final exponent. Rounding first to prec digits
	// and then to Etiny can turn a non-tie into a tie.
	exp := max(adj-prec+1, c.etiny())
	shift := ideal - exp
	// For wide quotients avoid scaling up only to strip trailing
	// zeros. Never add places beyond the precision or Etiny limit.
	if xb == nil && prec > arith.MaxLength && shift > 0 {
		if n, ok := terminatingScale(x.compact, y.compact); ok && n < shift {
			shift = n
			exp = ideal - n
		}
	}
	z.exp = exp
	var exact bool
	if xb == nil {
		sx, sy, ok := x.compact, y.compact, true
		if shift > 0 {
			sx, ok = arith.MulPow10(sx, uint64(shift))
		} else if shift < 0 {
			sy, ok = arith.MulPow10(sy, uint64(-shift))
		}
		if ok {
			exact = z.quo(m, sx, x.form, sy, y.form)
		} else if shift > 0 && prec <= arith.MaxLength {
			exact, ok = z.quoScaled128(m, x.compact, y.compact, sign, shift)
		}
		if !ok {
			xb = new(big.Int).SetUint64(x.compact)
			yb = new(big.Int).SetUint64(y.compact)
		}
	}
	if xb != nil {
		if shift > 0 {
			xb = arith.MulBigPow10(alias(&z.unscaled, yb), xb, uint64(shift))
		} else if shift < 0 {
			yb = arith.MulBigPow10(alias(&z.unscaled, xb), yb, uint64(-shift))
		}
		exact = z.quoBig(m, xb, x.form, yb, y.form)
	}
	if !exact && m == unnecessary {
		return c.OperatingMode.setNaN(z, InvalidOperation|InvalidContext|InsufficientStorage, qnan, quotermexp)
	}
	if exact {
		if exp < ideal {
			c.reduceTo(z, ideal)
		} else if exp > ideal {
			z.Context.Conditions |= Rounded
		}
	}
	if adj < c.emin() {
		z.Context.Conditions |= Subnormal
		if !exact {
			z.Context.Conditions |= Underflow
			if z.isZero() {
				z.Context.Conditions |= Clamped
			}
			// A subnormal has room for a carry digit. Undo the
			// normalization performed by quo and quoBig.
			if z.exp > exp {
				c.shiftl(z, 1)
				z.exp = exp
			}
		}
	}
	return c.fix(z)
}

// quoScaled128 divides x*10^shift by y when the scaled dividend
// exceeds a word. A false ok leaves z unchanged for the big.Int path.
func (z *Big) quoScaled128(m RoundingMode, x, y uint64, sign form, shift int) (exact, ok bool) {
	// A small dividend may need more than 19 zeros to reach the
	// requested precision. Apply the excess first if it fits in a word.
	const maxShift = arith.PowTabLen - 1
	if shift > maxShift {
		x, ok = arith.MulPow10(x, uint64(shift-maxShift))
		if !ok {
			return false, false
		}
		shift = maxShift
	}
	p, _ := arith.Pow10(uint64(shift))
	hi, lo := bits.Mul64(x, p)
	return z.quo128(m, hi, lo, y, sign)
}

func (z *Big) quo(m RoundingMode, x uint64, xneg form, y uint64, yneg form) bool {
	return z.finishQuo(m, x/y, x%y, y, xneg^yneg)
}

// finishQuo rounds a compact quotient q with remainder r and divisor y.
// Both q and its possible increment must fit the compact representation.
func (z *Big) finishQuo(m RoundingMode, q, r, y uint64, sign form) bool {
	z.form = sign
	z.compact = q
	z.precision = arith.Length(q)

	if r == 0 {
		return true
	}

	z.Context.Conditions |= Inexact | Rounded
	if m == ToZero {
		return false
	}

	rc := 1
	if hi, lo := bits.Mul64(r, 2); hi == 0 {
		rc = arith.Cmp(lo, y)
	}

	if m.needsInc(q, rc, sign == 0) {
		z.Context.Conditions |= Rounded
		z.compact++

		// Test to see if we accidentally increased precision because of rounding.
		// For example, given n = 17 and RoundingMode = ToNearestEven, rounding
		//
		//   0.9999999999999999994284
		//
		// results in
		//
		//   0.99999999999999999 (precision = 17)
		//
		// which is rounded up to
		//
		//   1.00000000000000000 (precision = 18)
		if arith.Length(z.compact) != z.precision {
			z.compact /= 10
			z.exp++
		}
	}
	return false
}

// quo128 divides a two-word coefficient by y. If ok is false, the
// caller must use big.Int. No output is written on that path.
func (z *Big) quo128(m RoundingMode, hi, lo, y uint64, sign form) (exact, ok bool) {
	if hi >= y {
		return false, false // Div64 would overflow.
	}
	q, r := bits.Div64(hi, lo, y)
	if q >= cst.Inflated-1 {
		return false, false // The result or its increment could be the sentinel.
	}
	return z.finishQuo(m, q, r, y, sign), true
}

func (z *Big) quoBig(
	m RoundingMode,
	x *big.Int, xneg form,
	y *big.Int, yneg form,
) bool {
	// A rounded product often spans two words but has a compact
	// quotient. Read both operands before writing an aliased result.
	if y.IsUint64() && x.BitLen() <= 128 {
		var hi uint64
		w := x.Bits()
		if bits.UintSize == 64 {
			if len(w) == 2 {
				hi = uint64(w[1])
			}
		} else if len(w) > 2 {
			hi = uint64(w[2])
			if len(w) == 4 {
				hi |= uint64(w[3]) << 32
			}
		}
		if exact, ok := z.quo128(m, hi, x.Uint64(), y.Uint64(), xneg^yneg); ok {
			return exact
		}
	}

	z.compact = cst.Inflated
	z.form = xneg ^ yneg

	// math/big allocates a new quotient when it would overwrite an
	// operand. Divide into scratch storage instead and copy the result.
	tmp := intPool.Get().(*[2]big.Int)
	defer intPool.Put(tmp)
	q, r := tmp[0].QuoRem(x, y, &tmp[1])
	if y == &z.unscaled {
		// Rounding compares twice the remainder with the original divisor.
		y = new(big.Int).Set(y)
	}
	q = z.unscaled.Set(q)
	if r.Sign() == 0 {
		z.norm()
		return true
	}

	z.Context.Conditions |= Inexact | Rounded
	if m == ToZero {
		z.norm()
		return false
	}

	var rc int
	rv := r.Uint64()
	// Drop into integers if possible.
	if r.IsUint64() && y.IsUint64() && rv <= math.MaxUint64/2 {
		rc = arith.Cmp(rv*2, y.Uint64())
	} else {
		rc = r.Lsh(r, 1).CmpAbs(y)
	}

	if m.needsIncBig(q, rc, xneg == yneg) {
		z.Context.Conditions |= Rounded
		z.precision = arith.BigLength(q)
		arith.Add(q, q, 1)
		if arith.BigLength(q) != z.precision {
			q.Quo(q, cst.TenInt)
			z.exp++
		}
	}
	z.norm()
	return false
}

// QuoInt sets z to x / y with the remainder truncated. See QuoRem for more
// details.
func (c Context) QuoInt(z, x, y *Big) *Big {
	if x == nil || y == nil {
		return c.invalidOperand(z)
	}
	if debug {
		x.validate()
		y.validate()
	}
	if z.invalidContext(c) {
		return z
	}

	sign := (x.form & signbit) ^ (y.form & signbit)
	if x.IsFinite() && y.IsFinite() {
		if y.isZero() {
			if x.isZero() {
				// 0 / 0
				return c.OperatingMode.setNaN(z, InvalidOperation|DivisionUndefined, qnan, quo00)
			}
			// x / 0
			z.Context.Conditions |= DivisionByZero
			return z.SetInf(sign != 0)
		}
		if x.isZero() {
			// 0 / y
			return c.fix(z.setZero(sign, 0))
		}
		z, _ = c.quorem(z, nil, x, y)
		z.exp = 0
		if z.Precision() > c.precision() {
			return c.OperatingMode.setNaN(z, DivisionImpossible, qnan, quointprec)
		}
		return c.fix(z)
	}

	// NaN / NaN
	// NaN / y
	// x / NaN
	if c.checkNaNs(z, x, y) {
		return z
	}

	if x.form&inf != 0 {
		if y.form&inf != 0 {
			// ±Inf / ±Inf
			return c.OperatingMode.setNaN(z, InvalidOperation, qnan, quoinfinf)
		}
		// ±Inf / y
		return z.SetInf(sign != 0)
	}
	// x / ±Inf
	return z.setZero(sign, 0)
}

// QuoRem sets z to the quotient x / y and r to the remainder x % y, such that
// x = z * y + r, and returns the pair (z, r).
//
// A finite remainder is exact. Unlike the result of Rem, it is not rounded to
// the precision or the exponent limits, since that would break the identity.
//
// For infinities, NaNs and division by zero, z and r are the results of
// QuoInt and Rem. If the quotient has more digits than the precision, both
// are NaN and signal DivisionImpossible.
func (c Context) QuoRem(z, x, y, r *Big) (*Big, *Big) {
	if x == nil || y == nil {
		return c.invalidOperand(z), c.invalidOperand(r)
	}
	if debug {
		x.validate()
		y.validate()
	}
	if z.invalidContext(c) {
		r.invalidContext(c)
		return z, r
	}

	if !x.IsFinite() || !y.IsFinite() || y.isZero() {
		// The outputs can differ in value and conditions. Compute the
		// remainder first since z may alias either operand.
		var rem Big
		rem.Context = r.Context
		c.Rem(&rem, x, y)
		c.QuoInt(z, x, y)
		r.Context.Conditions = rem.Context.Conditions
		return z, r.setShared(&rem)
	}

	// Read both operands before writing the outputs.
	exp := min(x.exp, y.exp)
	rsign := x.form & signbit
	if x.isZero() {
		// 0 / y
		z.setZero(rsign^y.form&signbit, 0)
		r.setZero(rsign, exp)
		return c.fix(z), c.fix(r)
	}
	z, r = c.quorem(z, r, x, y)
	z.exp = 0
	r.exp = exp
	if z.IsFinite() && z.Precision() > c.precision() {
		c.OperatingMode.setNaN(z, DivisionImpossible, qnan, quointprec)
		c.OperatingMode.setNaN(r, DivisionImpossible, qnan, quointprec)
	}
	return z, r
}

func (c Context) quorem(z0, z1, x, y *Big) (*Big, *Big) {
	m := c.RoundingMode
	zp := c.precision()

	if subExp(x.adjusted(), y.adjusted()) > zp {
		if z0 != nil {
			c.OperatingMode.setNaN(z0, DivisionImpossible, qnan, quorem_)
		}
		if z1 != nil {
			c.OperatingMode.setNaN(z1, DivisionImpossible, qnan, quorem_)
		}
		return z0, z1
	}

	// If |x| < |y| and x already has the preferred remainder exponent,
	// avoid expanding y by a potentially enormous power of ten.
	if x.exp < y.exp && x.adjusted() < y.adjusted() {
		sign := (x.form ^ y.form) & signbit
		// Either output may alias either input. Copy x before zeroing z0.
		if z1 != nil {
			z1.Copy(x)
		}
		if z0 != nil {
			z0.setZero(sign, 0)
		}
		return z0, z1
	}

	pad := uint64(x.exp) - uint64(y.exp)
	if x.exp < y.exp {
		pad = -pad
	}
	if c.excessPadding(pad, x, y) {
		for _, z := range []*Big{z0, z1} {
			if z != nil {
				c.OperatingMode.setNaN(z, InvalidOperation|InsufficientStorage, qnan, 0)
			}
		}
		return z0, z1
	}

	z := z0
	if z == nil {
		z = z1
	}

	if x.isCompact() && y.isCompact() {
		shift := x.exp - y.exp
		if shift > 0 {
			if p, ok := arith.Pow10(uint64(shift)); ok {
				hi, lo := bits.Mul64(x.compact, p)
				if hi == 0 {
					return m.quorem(z0, z1, lo, x.form, y.compact, y.form)
				}
				// Div64 requires the quotient to fit in a word. Read
				// both inputs before writing either aliased output.
				if hi < y.compact {
					q, r := bits.Div64(hi, lo, y.compact)
					xsign, qsign, exp := x.form, x.form^y.form, y.exp
					if z0 != nil {
						// SetUint64 also handles the reserved compact value.
						z0.SetUint64(q).form = qsign
					}
					if z1 != nil {
						z1.setTriple(r, xsign, exp)
					}
					return z0, z1
				}
			}
			xb := z.unscaled.SetUint64(x.compact)
			xb = arith.MulBigPow10(xb, xb, uint64(shift))
			yb := new(big.Int).SetUint64(y.compact)
			return m.quoremBig(z0, z1, xb, x.form, yb, y.form)
		}
		if shift < 0 {
			if sy, ok := arith.MulPow10(y.compact, uint64(-shift)); ok {
				return m.quorem(z0, z1, x.compact, x.form, sy, y.form)
			}
			yb := z.unscaled.SetUint64(y.compact)
			yb = arith.MulBigPow10(yb, yb, uint64(-shift))
			xb := new(big.Int).SetUint64(x.compact)
			return m.quoremBig(z0, z1, xb, x.form, yb, y.form)
		}
		return m.quorem(z0, z1, x.compact, x.form, y.compact, y.form)
	}

	xb, yb := &x.unscaled, &y.unscaled
	if x.isCompact() {
		xb = new(big.Int).SetUint64(x.compact)
	} else if y.isCompact() {
		yb = new(big.Int).SetUint64(y.compact)
	}

	shift := x.exp - y.exp
	if shift > 0 {
		tmp := alias(&z.unscaled, yb)
		xb = arith.MulBigPow10(tmp, xb, uint64(shift))
	} else {
		tmp := alias(&z.unscaled, xb)
		yb = arith.MulBigPow10(tmp, yb, uint64(-shift))
	}
	return m.quoremBig(z0, z1, xb, x.form, yb, y.form)
}

// TODO(eric): quorem and quoremBig should not be methods on RoundingMode

func (m RoundingMode) quorem(
	z0, z1 *Big,
	x uint64, xneg form, y uint64, yneg form,
) (*Big, *Big) {
	if z0 != nil {
		z0.setTriple(x/y, xneg^yneg, 0)
	}
	if z1 != nil {
		z1.setTriple(x%y, xneg, 0)
	}
	return z0, z1
}

func (m RoundingMode) quoremBig(
	z0, z1 *Big,
	x *big.Int, xneg form,
	y *big.Int, yneg form,
) (*Big, *Big) {
	if z0 == nil {
		z1.unscaled.Rem(x, y)
		z1.form = xneg
		return z0, z1.norm()
	}

	if z1 != nil {
		z0.unscaled.QuoRem(x, y, &z1.unscaled)
		z1.form = xneg
		z1.norm()
	} else {
		z0.unscaled.QuoRem(x, y, new(big.Int))
	}
	z0.form = xneg ^ yneg
	return z0.norm(), z1
}

// Reduce reduces a finite z to its most simplest form.
func (c Context) Reduce(z *Big) *Big {
	if z == nil {
		return c.invalidOperand(z)
	}
	if debug {
		z.validate()
	}
	c.Round(z)
	return c.reduceTo(z, c.maxExponent())
}

// stripZeros divides an inflated coefficient by the largest power of ten
// that leaves it integral, without raising the exponent past limit.
func (z *Big) stripZeros(limit int) {
	// 10^n divides only multiples of 2^n.
	n := min(int(z.unscaled.TrailingZeroBits()), z.precision-1)
	if n == 0 || z.exp >= limit {
		return
	}
	if room := subExp(limit, z.exp); n > room {
		n = room
	}
	tmp := intPool.Get().(*[2]big.Int)
	defer intPool.Put(tmp)
	q, r := &tmp[0], &tmp[1]

	// Find the zeros of a long coefficient one binary digit of n at a
	// time, but only once its low digits show that there are many.
	const word = arith.PowTabLen - 1
	low, _ := arith.Pow10(word)
	if n > 4*word && arith.ModWord(&z.unscaled, low) == 0 {
		for k := 1 << uint(bits.Len(uint(n))-1); k > word; k >>= 1 {
			if k > n {
				continue
			}
			q.QuoRem(&z.unscaled, arith.BigPow10(uint64(k)), r)
			if r.Sign() == 0 {
				z.unscaled.Set(q)
				z.exp += k
				z.precision -= k
				n -= k
			}
		}
	}
	// Remove the rest by the word, which divides in place.
	for n > 0 {
		k := min(n, word)
		m := arith.ModWord(&z.unscaled, low)
		if m != 0 {
			i := 0
			for ; i < k && m%10 == 0; i++ {
				m /= 10
			}
			k, n = i, i
		}
		if k > 0 {
			z.unscaled.QuoRem(&z.unscaled, arith.BigPow10(uint64(k)), r)
			z.exp += k
			z.precision -= k
		}
		n -= k
	}
}

// reduceTo removes trailing zeros without raising the exponent past limit.
func (c Context) reduceTo(z *Big, limit int) *Big {
	if z.isSpecial() {
		// Same semantics as plus(z), i.e. z+0.
		c.checkNaNs(z, z, nil)
		return z
	}

	if z.isZero() {
		z.exp = 0
		z.precision = 1
		return z
	}

	if !z.isCompact() {
		if z.unscaled.Bit(0) != 0 {
			return z
		}

		z.stripZeros(limit)

		if z.precision >= 20 {
			return z.norm()
		}
		z.compact = z.unscaled.Uint64()
	}

	for ; z.exp+4 <= limit && z.compact >= 10000 && z.compact%10000 == 0; z.precision -= 4 {
		z.compact /= 10000
		z.exp += 4
	}
	for ; z.exp < limit && z.compact%10 == 0; z.precision-- {
		z.compact /= 10
		z.exp++
	}
	return z
}

// scaledRem returns (x * 10^shift) mod y for nonzero y.
func scaledRem(x uint64, shift uint, y uint64) uint64 {
	r, p := x%y, 10%y
	// Both factors are less than y, so every quotient fits a word.
	for {
		if shift&1 != 0 {
			hi, lo := bits.Mul64(r, p)
			_, r = bits.Div64(hi, lo, y)
		}
		shift >>= 1
		if shift == 0 {
			return r
		}
		hi, lo := bits.Mul64(p, p)
		_, p = bits.Div64(hi, lo, y)
	}
}

// Rem sets z to the remainder x % y.
//
// See QuoRem for more details.
func (c Context) Rem(z, x, y *Big) *Big {
	if x == nil || y == nil {
		return c.invalidOperand(z)
	}
	if debug {
		x.validate()
		y.validate()
	}
	if z.invalidContext(c) {
		return z
	}

	if x.IsFinite() && y.IsFinite() {
		if y.isZero() {
			if x.isZero() {
				// 0 / 0
				return c.OperatingMode.setNaN(z, InvalidOperation|DivisionUndefined, qnan, quo00)
			}
			// x / 0
			return c.OperatingMode.setNaN(z, InvalidOperation, qnan, remx0)
		}
		if x.isZero() {
			// 0 / y
			return c.fix(z.setZero(x.form&signbit, min(x.exp, y.exp)))
		}
		// If the integer quotient must fit, compute just the remainder.
		// At equality it may have an extra digit, so use the full path.
		if shift := x.exp - y.exp; shift >= arith.PowTabLen &&
			x.isCompact() && y.isCompact() && subExp(x.adjusted(), y.adjusted()) < c.precision() {
			r := scaledRem(x.compact, uint(shift), y.compact)
			return c.finish(z.setTriple(r, x.form&signbit, y.exp))
		}
		// TODO(eric): See if we can get rid of tmp. See issue
		// #72.
		var tmp Big
		// Save the common exponent before quorem overwrites either operand.
		exp := min(x.exp, y.exp)
		_, z = c.quorem(&tmp, z, x, y)
		z.exp = exp
		tmp.exp = 0
		if tmp.Precision() > c.precision() {
			return c.OperatingMode.setNaN(z, DivisionImpossible, qnan, quointprec)
		}
		return c.finish(z)
	}

	// NaN / NaN
	// NaN / y
	// x / NaN
	if c.checkNaNs(z, x, y) {
		return z
	}

	if x.form&inf != 0 {
		if y.form&inf != 0 {
			// ±Inf / ±Inf
			return c.OperatingMode.setNaN(z, InvalidOperation, qnan, quoinfinf)
		}
		// ±Inf / y
		return c.OperatingMode.setNaN(z, InvalidOperation, qnan, reminfy)
	}
	// x / ±Inf
	return c.Set(z, x)
}

// Round rounds z down to the Context's precision and returns z.
//
// For a finite z, result of Round will always be within the
// interval [⌊10**p⌋, z] where p = the precision of z. The result
// is undefined if z is not finite.
func (c Context) Round(z *Big) *Big {
	if debug {
		z.validate()
	}
	if z.invalidContext(c) {
		return z
	}
	return c.round(c.fix(z))
}

func (c Context) finish(z *Big) *Big {
	// Most results already fit, in which case fix and round do nothing.
	if !z.isSpecial() && !c.Clamp {
		p := z.Precision()
		adj := addExp(z.exp, p-1)
		if adj <= c.emax() && adj >= c.emin() && (p <= c.precision() || c.OperatingMode == Go) {
			return z
		}
	}
	c.fix(z)
	if c.OperatingMode == Go {
		return z
	}
	return c.round(z)
}

// round rounds z to the Context's precision, if necessary.
func (c Context) round(z *Big) *Big {
	n := c.precision()
	if n == UnlimitedPrecision || z.isSpecial() {
		return z
	}

	p := z.Precision()
	if p <= n {
		// Does not need to be rounded.
		return z
	}

	shift := p - n
	c.shiftr(z, uint64(shift))
	z.exp += shift
	z.Context.Conditions |= Rounded
	// A rounding carry can push the adjusted exponent past Emax.
	if z.adjusted() > c.emax() {
		return c.fix(z)
	}
	return z
}

// RoundToInt rounds z down to an integral value.
func (c Context) RoundToInt(z *Big) *Big {
	if c.CheckNaNs(z, z, nil) {
		return z
	}
	if z.isSpecial() || z.exp >= 0 {
		return z
	}
	// Integral rounding uses the rounding mode but ignores the context's
	// precision and exponent bounds. A carry can add one integer digit.
	c.MinScale, c.MaxScale = 0, 0
	c.MinScaleSet, c.MaxScaleSet = false, false
	c.Precision = z.Precision()
	return c.Quantize(z, 0)
}

// RoundToIntegralValue rounds z to an integral value using c's rounding mode.
// It behaves like RoundToInt without raising Inexact or Rounded. Conditions
// already set on z are preserved.
func (c Context) RoundToIntegralValue(z *Big) *Big {
	if z == nil {
		return c.invalidOperand(z)
	}
	old := z.Context.Conditions
	c.RoundToInt(z)
	z.Context.Conditions = old | (z.Context.Conditions &^ (Inexact | Rounded))
	return z
}

func (c Context) shiftl(z *Big, n uint64) {
	if z.isZero() {
		return
	}
	if z.isCompact() {
		if zc, ok := arith.MulPow10(z.compact, n); ok {
			z.setTriple(zc, z.form, z.exp)
			return
		}
		z.unscaled.SetUint64(z.compact)
		z.compact = cst.Inflated
	}
	arith.MulBigPow10(&z.unscaled, &z.unscaled, n)
	z.precision = arith.BigLength(&z.unscaled)
}

// shiftr divides the coefficient by 10^n and reports whether the result is exact.
func (c Context) shiftr(z *Big, n uint64) bool {
	if z.isZero() {
		return true
	}

	m := c.RoundingMode
	if n > uint64(z.Precision()) {
		// The result is strictly below half a unit. Directed modes can
		// still round it away from zero. For n == precision, use the
		// ordinary division path to distinguish ties.
		z.setZero(z.form, z.exp)
		if m.needsInc(0, -1, !z.Signbit()) {
			z.compact = 1
		}
		z.Context.Conditions |= Inexact | Rounded
		return false
	}

	if z.isCompact() {
		if y, ok := arith.Pow10(n); ok {
			return z.quo(m, z.compact, z.form, y, 0)
		}
		z.unscaled.SetUint64(z.compact)
		z.compact = cst.Inflated
	}
	// math/big allocates a copy of any divisor longer than a word.
	// Dividing a short coefficient by at most three words is faster.
	if bits.UintSize == 64 && n <= 3*(arith.PowTabLen-1) {
		if b := z.unscaled.BitLen(); b > 128 && b <= shiftrWords*64 {
			return z.shiftrShort(m, n)
		}
	}
	return z.quoBig(m, &z.unscaled, z.form, arith.BigPow10(n), 0)
}

// shiftrWords is the longest coefficient that shiftrShort accepts.
const shiftrWords = 8

// shiftrShort is shiftr for an inflated z of at most shiftrWords 64-bit
// words and 0 < n <= z.Precision(). It divides by one word at a time,
// starting with the lowest digits.
func (z *Big) shiftrShort(m RoundingMode, n uint64) bool {
	// Work on a copy. Dividing in place would leave a shallow copy of z
	// with leading zero words, which math/big does not permit.
	var buf [shiftrWords]big.Word
	w := buf[:copy(buf[:], z.unscaled.Bits())]
	var r, d uint64
	sticky := false
	for n > 0 {
		k := n
		if k > arith.PowTabLen-1 {
			k = arith.PowTabLen - 1
		}
		n -= k
		sticky = sticky || r != 0
		d, _ = arith.Pow10(k)
		r = 0
		for i := len(w) - 1; i >= 0; i-- {
			var q uint64
			q, r = bits.Div64(r, uint64(w[i]), d)
			w[i] = big.Word(q)
		}
		for len(w) > 0 && w[len(w)-1] == 0 {
			w = w[:len(w)-1]
		}
	}
	z.unscaled.SetBits(append(z.unscaled.Bits()[:0], w...))
	z.norm()
	if r == 0 && !sticky {
		return true
	}
	z.Context.Conditions |= Inexact | Rounded
	// d is even, and any earlier digit breaks a tie.
	rc := arith.Cmp(r, d/2)
	if rc == 0 && sticky {
		rc = 1
	}
	if m.needsIncBig(&z.unscaled, rc, z.form&signbit == 0) {
		p := z.precision
		arith.Add(&z.unscaled, &z.unscaled, 1)
		if z.norm(); z.precision != p {
			z.unscaled.Quo(&z.unscaled, cst.TenInt)
			z.exp++
			z.norm()
		}
	}
	return false
}

// Sqrt sets z to the square root of x and returns z.
// Square root always rounds to nearest, ties to even.
func (c Context) Sqrt(z, x *Big) *Big {
	if x == nil {
		return c.invalidOperand(z)
	}
	if c.CheckNaNs(z, x, nil) {
		return z
	}
	ideal := x.exp >> 1
	if x.Sign() == 0 {
		return c.fix(z.setZero(x.form, ideal))
	}
	if x.Signbit() {
		return c.OperatingMode.setNaN(z, InvalidOperation, qnan, 0)
	}
	if x.IsInf(+1) {
		return z.SetInf(false)
	}

	// Round at the final exponent, including when the result is tiny.
	adj := x.adjusted() >> 1
	if adj > c.emax() {
		z.Context.Conditions |= Overflow | Inexact | Rounded
		return z.SetInf(false)
	}
	if adj < c.emin() {
		z.Context.Conditions |= Subnormal
		if adj < c.etiny()-1 {
			z.Context.Conditions |= Underflow | Rounded | Inexact | Clamped
			return z.setZero(0, c.etiny())
		}
	}
	exp := max(adj-c.precision()+1, c.etiny())

	// Write x as n * 10^(2*ideal). Try the preferred exponent first
	// so exact roots retain their trailing zeros.
	var n, root, rem big.Int
	if x.isCompact() {
		n.SetUint64(x.compact)
	} else {
		n.Set(&x.unscaled)
	}
	if x.exp&1 != 0 {
		n.Mul(&n, cst.TenInt)
	}
	exact := !arith.NotSquare(&n)
	if exact || exp >= ideal {
		arith.SqrtRem(&root, &rem, &n)
		exact = rem.Sign() == 0
	}
	if exact && exp <= ideal {
		return c.fix(z.SetBigMantScale(&root, -ideal))
	}
	if c.precision() == UnlimitedPrecision {
		return c.OperatingMode.setNaN(z, InvalidOperation|InvalidContext|InsufficientStorage, qnan, 0)
	}

	z.Context.Conditions |= Rounded
	var up bool
	if exp > ideal {
		// Discard whole digits. A half followed by any fractional
		// part of the root is strictly above the midpoint.
		scale := arith.BigPow10(uint64(exp - ideal))
		root.QuoRem(&root, scale, &rem)
		cmp := rem.Lsh(&rem, 1).Cmp(scale)
		up = cmp > 0 || cmp == 0 && (!exact || root.Bit(0) != 0)
		exact = exact && rem.Sign() == 0
	} else {
		if exp < ideal {
			arith.MulBigPow10(&n, &n, uint64(2*(ideal-exp)))
			arith.SqrtRem(&root, &rem, &n)
		}
		// For integer n and q = floor(sqrt(n)), n > (q+1/2)^2
		// iff n - q^2 > q. Equality at the midpoint is impossible.
		up = rem.Cmp(&root) > 0
	}
	if up {
		root.Add(&root, cst.OneInt)
		if arith.BigLength(&root) > c.precision() {
			root.Quo(&root, cst.TenInt)
			exp++
		}
	}
	if !exact {
		z.Context.Conditions |= Inexact
		if adj < c.emin() {
			z.Context.Conditions |= Underflow
			if root.Sign() == 0 {
				z.Context.Conditions |= Clamped
			}
		}
	}
	c.RoundingMode = ToNearestEven
	return c.fix(z.SetBigMantScale(&root, -exp))
}

// Set sets z to x and returns z.
//
// The result might be rounded, even if z == x.
func (c Context) Set(z, x *Big) *Big {
	if x == nil {
		return c.invalidOperand(z)
	}
	if z.invalidContext(c) {
		return z
	}
	return c.finish(z.Copy(x))
}

// SetBigMantScale sets z to value × 10**(-scale), then applies c as in Set.
// Use Big.SetBigMantScale for an exact conversion.
func (c Context) SetBigMantScale(z *Big, value *big.Int, scale int) *Big {
	if z.invalidContext(c) {
		return z
	}
	return c.finish(z.SetBigMantScale(value, limitScale(scale)))
}

// SetFloat sets z to the exact value of x, then applies c as in Set.
// Use Big.SetFloat for an exact conversion.
func (c Context) SetFloat(z *Big, x *big.Float) *Big {
	if z.invalidContext(c) {
		return z
	}
	return c.finish(c.OperatingMode.setFloat(z, x))
}

// SetFloat64 sets z to the exact binary value of x, then applies c as in Set.
// Use Big.SetFloat64 for an exact conversion.
func (c Context) SetFloat64(z *Big, x float64) *Big {
	if z.invalidContext(c) {
		return z
	}
	return c.finish(c.OperatingMode.setFloat64(z, x))
}

// SetMantScale sets z to value × 10**(-scale), then applies c as in Set.
// Use Big.SetMantScale for an exact conversion.
func (c Context) SetMantScale(z *Big, value int64, scale int) *Big {
	if z.invalidContext(c) {
		return z
	}
	return c.finish(z.SetMantScale(value, limitScale(scale)))
}

// SetUint64 sets z to x, then applies c as in Set.
// Use Big.SetUint64 for an exact conversion.
func (c Context) SetUint64(z *Big, x uint64) *Big {
	if z.invalidContext(c) {
		return z
	}
	return c.finish(z.SetUint64(x))
}

// limitScale keeps the exponent of a coefficient away from the limits of an
// int. Scales beyond MaxScaleInf overflow or underflow in every context.
func limitScale(scale int) int {
	return max(-cst.MaxScaleInf, min(scale, cst.MaxScaleInf))
}

// SetRat sets z to the possibly rounded value of x and
// returns z.
func (c Context) SetRat(z *Big, x *big.Rat) *Big {
	if z.invalidContext(c) {
		return z
	}
	if x.IsInt() {
		return c.finish(z.SetBigMantScale(x.Num(), 0))
	}
	var num, denom Big
	num.SetBigMantScale(x.Num(), 0)
	denom.SetBigMantScale(x.Denom(), 0)
	return c.Quo(z, &num, &denom)
}

// SetString sets z to the value of s, returning z and a bool
// indicating success.
//
// See Big.SetString for valid formats. In GDA mode a NaN literal
// must use NaN or sNaN and its payload, excluding leading zeros,
// must fit the context precision (one fewer digit with Clamp).
// Otherwise ConversionSyntax is set.
//
// As with Big.SetString, the boolean reports library errors only. An
// invalid context gives a NaN with InvalidContext and true.
func (c Context) SetString(z *Big, s string) (*Big, bool) {
	if z.invalidContext(c) {
		return z, true
	}
	// Both GDA modes use the same literal grammar and payload limits.
	if c.OperatingMode == GDAWithDiagnostics {
		c.OperatingMode = GDA
	}
	old := z.Context.Conditions
	z.Context.Conditions = 0
	_, ok := z.SetString(s)
	flags := z.Context.Conditions
	z.Context.Conditions = old | flags
	if !ok {
		return nil, false
	}
	// If the exponent does not fit in an int, z holds a value chosen without
	// regard to c. Substitute one beyond every limit of c with the same sign
	// and let the final rounding choose the result and its conditions.
	switch {
	case flags&Overflow != 0:
		z.setTriple(1, z.form&signbit, cst.MaxScaleInf)
		z.Context.Conditions = old
	case flags&Underflow != 0:
		z.setTriple(1, z.form&signbit, -cst.MaxScaleInf)
		z.Context.Conditions = old
	case flags&Clamped != 0 && z.exp > 0:
		z.exp = cst.MaxScaleInf
	case flags&Clamped != 0:
		z.exp = -cst.MaxScaleInf
	}
	if c.OperatingMode == GDA && z.IsNaN(0) {
		// Big.SetString also accepts the extended qNaN spelling.
		if len(s) > 0 && (s[0] == '+' || s[0] == '-') {
			s = s[1:]
		}
		explicitQuiet := len(s) > 0 && (s[0] == 'q' || s[0] == 'Q')
		digits := 0
		if z.isInflated() {
			digits = arith.BigLength(&z.unscaled)
		} else if z.compact != 0 {
			digits = arith.Length(z.compact)
		}
		if explicitQuiet || digits > c.payloadDigits() {
			z.SetNaN(false)
			z.Context.Conditions |= ConversionSyntax
		}
	}
	return c.finish(z), true
}

// Sin returns the sine, in radians, of x.
//
// Argument reduction signals InvalidOperation and InsufficientStorage
// if the positive exponent exceeds 8192, the input precision, and the
// requested precision.
//
// Range:
//     Input: all real numbers
//     Output: -1 <= Sin(x) <= 1
//
// Special cases:
//     Sin(NaN) = NaN
//     Sin(Inf) = NaN
func (c Context) Sin(z, x *Big) *Big {
	return c.trig(z, x, trigSin)
}

// Sub sets z to x - y and returns z.
func (c Context) Sub(z, x, y *Big) *Big {
	if x == nil || y == nil {
		return c.invalidOperand(z)
	}
	if debug {
		x.validate()
		y.validate()
	}
	if z.invalidContext(c) {
		return z
	}

	if x.IsFinite() && y.IsFinite() {
		z.form = c.add(z, x, x.form, y, y.form^signbit)
		return c.finish(z)
	}

	// NaN - NaN
	// NaN - y
	// x - NaN
	if c.checkNaNs(z, x, y) {
		return z
	}

	if x.form&inf != 0 {
		if y.form&inf != 0 && (x.form&signbit == y.form&signbit) {
			// -Inf - -Inf
			// -Inf - -Inf
			return c.OperatingMode.setNaN(z, InvalidOperation, qnan, subinfinf)
		}
		// ±Inf - y
		// -Inf - +Inf
		// +Inf - -Inf
		return c.Set(z, x)
	}
	// x - ±Inf
	return c.Neg(z, y)
}

// Tan returns the tangent, in radians, of x.
//
// Argument reduction signals InvalidOperation and InsufficientStorage
// if the positive exponent exceeds 8192, the input precision, and the
// requested precision.
//
// Range:
//     Input: all real numbers
//     Output: all real numbers
//
// Special cases:
//     Tan(NaN) = NaN
//     Tan(±Inf) = NaN
func (c Context) Tan(z, x *Big) *Big {
	return c.trig(z, x, trigTan)
}
