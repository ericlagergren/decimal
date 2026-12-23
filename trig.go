package decimal

import (
	"math"
	"math/big"
)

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
	for p := c.precision() + 2*defaultExtraPrecision; p <= MaxPrecision; p *= 2 {
		ctx := Context{Precision: p}
		var r, sum, lo, hi Big
		q, ok := ctx.reduceAngle(&r, x)
		if !ok {
			break
		}
		// cos(x) = sin(x + pi/2). Shift only the quadrant.
		if fn == trigCos {
			q++
		}
		odd := q&1 != 0
		if fn != trigTan && odd && r.adjusted() < -(c.precision()/2+2) {
			// cos(r) is strictly below 1 for a nonzero, tiny residual.
			ctx.Sub(&sum, one.get(), New(1, c.precision()+3))
			if q&2 != 0 {
				sum.CopyNeg(&sum)
			}
			return c.finishAngle(z.Copy(&sum))
		}

		var den Big
		// At low precision the direct series avoids root extraction.
		if p < 64 {
			ctx.angleSeries(&sum, &r, odd)
			if fn == trigTan {
				ctx.angleSeries(&den, &r, !odd)
			}
		} else {
			s, co := &sum, &den
			if fn != trigTan {
				co = nil
			}
			if odd {
				s, co = co, s
			}
			ctx.halfAngle(s, co, &r)
		}
		if fn == trigTan {
			// tan(pi/2 + r) = -cos(r)/sin(r).
			ctx.Quo(&sum, &sum, &den)
			if odd {
				sum.CopyNeg(&sum)
			}
		} else if q&2 != 0 {
			sum.CopyNeg(&sum)
		}
		if !sum.IsFinite() {
			return c.OperatingMode.setNaN(z, InvalidOperation, qnan, sin)
		}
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

// reduceAngle writes r = x - n*pi/2 with |r| <= 1.4 and returns n mod 4.
// Precision for pi/2 grows with the digit count of n. Near multiples
// of pi/2, recompute it with enough digits to retain the residual.
func (ctx Context) reduceAngle(r, x *Big) (int, bool) {
	// For |x| <= 1.4 the cosine terms decrease from the start
	// (x²/2 < 1), and cosine remains well away from zero.
	if x.CmpAbs(onePtFour.get()) <= 0 {
		ctx.Set(r, x)
		return 0, true
	}
	// Each integer digit of x can cost a digit in the subtraction.
	base := ctx.Precision + x.adjusted() + 1
	var q, halfPi Big
	for p := base + 4; p <= MaxPrecision-16; {
		work := Context{Precision: p}
		work.pi2(&halfPi)
		work.QuoInt(&q, x, &halfPi)
		if !q.IsFinite() {
			break
		}
		n := int(q.compact & 3)
		if !q.isCompact() {
			n = int(q.unscaled.Uint64() & 3)
		}
		if x.Signbit() {
			n = -n
		}
		// FMA keeps the full product through cancellation. If the
		// truncated quotient leaves |r| > 1, move one quadrant.
		work.FMA(r, q.CopyNeg(&q), &halfPi, x)
		if r.CmpAbs(one.get()) > 0 {
			if x.Signbit() {
				work.Add(r, r, &halfPi)
				n--
			} else {
				work.Sub(r, r, &halfPi)
				n++
			}
		}
		if r.isZero() {
			// A nonzero decimal cannot be an exact multiple of pi/2.
			p *= 2
			continue
		}
		need := base - r.adjusted() + 2
		if p >= need {
			ctx.Round(r)
			return n & 3, true
		}
		p = need
	}
	return 0, false
}

// halfAngle reduces the number of terms at high precision by halving
// the argument k times. The series takes O(p/k) terms, followed by k
// doublings. Keep v = 1 - cos(t) = 2 sin²(t/2) to retain tiny differences
// from one. Each doubling replaces v by 2v(2-v).
// Either output may be nil if only one function is needed.
func (ctx Context) halfAngle(s, co, x *Big) {
	k := uint(math.Sqrt(float64(ctx.Precision)))
	var v, tmp Big
	var factor big.Int
	factor.SetUint64(1)
	factor.Lsh(&factor, k)
	ctx.Quo(&tmp, x, v.SetBigMantScale(&factor, 0))
	ctx.angleSeries(&v, &tmp, false)
	ctx.Mul(&v, &v, &v)
	for i := uint(1); i < k; i++ {
		ctx.Mul(&v, &v, two.get())
		ctx.Sub(&tmp, two.get(), &v)
		ctx.Mul(&v, &v, &tmp)
	}
	ctx.Mul(&v, &v, two.get())
	if co != nil {
		ctx.Sub(co, one.get(), &v)
	}
	if s != nil {
		// sin²(x) = (1 - cos(x)) * (1 + cos(x)).
		ctx.Sub(&tmp, two.get(), &v)
		ctx.Mul(&tmp, &v, &tmp)
		ctx.Sqrt(s, &tmp)
		s.CopySign(s, x)
	}
}

// angleSeries evaluates the sine or cosine series for |x| <= 1.4.
// All terms decrease in magnitude, so the first omitted term
// bounds the truncation error.
func (ctx Context) angleSeries(sum, x *Big, cosine bool) {
	var term, x2, divisor Big
	ctx.Mul(&x2, x, x)
	x2.CopyNeg(&x2)
	n := uint64(2)
	if cosine {
		term.SetUint64(1)
		n = 1
	} else {
		term.Copy(x)
	}
	sum.Copy(&term)
	for ; ; n += 2 {
		ctx.Mul(&term, &term, &x2)
		ctx.Quo(&term, &term, divisor.SetUint64(n*(n+1)))
		ctx.Add(sum, sum, &term)
		if !term.IsFinite() || term.isZero() || term.adjusted() < sum.adjusted()-ctx.Precision {
			break
		}
	}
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
		if c.RoundingMode.needsInc(false, cmp, !z.Signbit()) {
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
