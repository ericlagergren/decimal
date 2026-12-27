package decimal

import (
	"math"
	"math/big"
	"math/bits"
	"sync"

	"github.com/ericlagergren/decimal/v4/internal/arith"
	cst "github.com/ericlagergren/decimal/v4/internal/c"
)

// The exponential, logarithm and trigonometric functions are approximated in
// binary fixed point: the integer m stands for m / 2**f. A product costs a
// multiplication and a shift, where the decimal format needs a division by a
// power of ten to round it. The series use rectangular splitting, so that
// n terms take about 2*sqrt(n) full products and n divisions by a word.
//
// Every operation truncates and is off by less than one unit 2**-f. The
// guard bits absorb the sum of these errors with room to spare. Callers in
// turn verify that the error cannot affect the rounded decimal result.

// fixedGuard is the number of extra bits that covers the rounding errors of
// one evaluation, not including those amplified by argument doubling.
const fixedGuard = 10

// fixed provides scratch space for evaluations.
type fixed struct {
	prod, quo, rem, word big.Int // used by the basic operations
	powers               []big.Int
	step                 big.Int // for series
	y, v, w              big.Int // for exp and sinCos
	e, s, c, num, den    big.Int // for log and atan2
	konst                big.Int
	in, out, out2, m, n  big.Int // for the callers
}

var fixedPool = sync.Pool{New: func() interface{} { return new(fixed) }}

// mul sets z = x*y.
func (k *fixed) mul(z, x, y *big.Int, f uint) {
	k.prod.Mul(x, y)
	z.Rsh(&k.prod, f)
}

// div sets z = x/y.
func (k *fixed) div(z, x, y *big.Int, f uint) {
	k.prod.Lsh(x, f)
	z.QuoRem(&k.prod, y, &k.rem)
}

// divWord sets z = z/d.
func (k *fixed) divWord(z *big.Int, d uint64) {
	k.word.SetUint64(d)
	z.QuoRem(z, &k.word, &k.rem)
}

// setDecimal sets z to |x| * 2**f, truncated.
func (k *fixed) setDecimal(z *big.Int, x *Big, f uint) {
	if adj := x.adjusted(); adj < 0 && digitBits(-adj-1) > f+1 {
		// Avoid a huge divisor.
		z.SetUint64(0)
		return
	}
	m := &x.unscaled
	if x.isCompact() {
		m = k.word.SetUint64(x.compact)
	}
	if x.exp >= 0 {
		k.prod.Mul(m, arith.BigPow10(uint64(x.exp)))
		z.Lsh(&k.prod, f)
		return
	}
	k.prod.Lsh(m, f)
	z.QuoRem(&k.prod, arith.BigPow10(uint64(-x.exp)), &k.rem)
}

// decimal sets z to m / 2**f with at least the given number of digits.
func (k *fixed) decimal(z *Big, m *big.Int, f uint, digits int) *Big {
	// The adjusted exponent is this estimate or one more.
	adj := int(math.Floor(float64(m.BitLen()-1-int(f)) * (math.Ln2 / math.Ln10)))
	scale := max(digits-1-adj, 0)
	k.prod.Mul(m, arith.BigPow10(uint64(scale)))
	return z.SetBigMantScale(k.quo.Rsh(&k.prod, f), scale)
}

// fixedBits returns the bits needed for a relative error far below one unit
// in the last of the given number of decimal digits.
func fixedBits(digits int) uint {
	return uint(float64(digits)*(math.Ln10/math.Ln2)) + 4
}

type seriesKind uint8

const (
	expSeries seriesKind = iota // Σ t**i / i!
	sinSeries                   // Σ (-t)**i / (2i+1)!
	cosSeries                   // Σ (-t)**i * 2 / (2i+2)!
)

// divisor returns the quotient of the factorials of terms i-1 and i.
func (s seriesKind) divisor(i int) uint64 {
	n := uint64(i)
	switch s {
	case expSeries:
		return n
	case sinSeries:
		return 2 * n * (2*n + 1)
	default:
		return (2*n + 1) * (2*n + 2)
	}
}

// series sums a series for 0 <= t < 1. Its error is below four units.
func (k *fixed) series(z, t *big.Int, f uint, kind seriesKind) {
	// Omit the terms below 2**-f.
	gain := int(f) - t.BitLen()
	n := 1
	for sum := 0; sum <= int(f); n++ {
		sum += gain + bits.Len64(kind.divisor(n)) - 1
	}

	// Split the terms into rows of cols terms. Row r is t**(r*cols) times a
	// polynomial with one word-sized division for each term.
	cols := int(math.Sqrt(float64(n)) + 0.5)
	for len(k.powers) <= cols {
		k.powers = append(k.powers, big.Int{})
	}
	k.powers[0].SetUint64(1)
	k.powers[0].Lsh(&k.powers[0], f)
	k.powers[1].Set(t)
	for i := 2; i <= cols; i++ {
		k.mul(&k.powers[i], &k.powers[i/2], &k.powers[i-i/2], f)
	}

	// With d(i) = divisor(i), the sum is
	//
	//	p(0) ± (p(1) ± (p(2) ± ...) / d(2)) / d(1)
	//
	// Keep acc as a quotient acc/den for as long as den fits in a word. That
	// replaces most of the divisions by products with a word.
	acc := &k.step
	acc.SetUint64(0)
	den := uint64(1)
	for i := (n+cols-1)/cols*cols - 1; i >= 0; i-- {
		if i%cols == cols-1 {
			k.mul(acc, acc, &k.powers[cols], f)
		}
		hi, lo := bits.Mul64(den, kind.divisor(i+1))
		if hi != 0 {
			k.divWord(acc, den)
			lo = kind.divisor(i + 1)
		}
		den = lo
		k.prod.Mul(&k.powers[i%cols], k.word.SetUint64(den))
		if kind == expSeries {
			acc.Add(&k.prod, acc)
		} else {
			acc.Sub(&k.prod, acc)
		}
	}
	k.divWord(acc, den)
	z.Set(acc)
}

// exp sets z to e**x for 0 <= x < 4.
func (k *fixed) exp(z, x *big.Int, f uint) {
	// exp(x) = exp(x / 2**h) ** (2**h). Each squaring doubles the
	// relative error.
	h := uint(5 + math.Sqrt(float64(f))/4)
	g := f + h + 6
	k.y.Lsh(x, g-f)
	k.y.Rsh(&k.y, h)
	k.series(&k.v, &k.y, g, expSeries)
	for i := uint(0); i < h; i++ {
		k.mul(&k.v, &k.v, &k.v, g)
	}
	z.Rsh(&k.v, g-f)
}

// sinCos sets s = sin(x) and c = cos(x) for 0 <= x < 1. Either result may
// be nil.
func (k *fixed) sinCos(s, c, x *big.Int, f uint) {
	h := int(math.Sqrt(float64(f))/4) - 2
	if zeros := int(f) - x.BitLen(); h > 0 {
		h -= zeros
	}
	if h <= 0 {
		k.mul(&k.y, x, x, f)
		if s != nil {
			k.series(&k.v, &k.y, f, sinSeries)
			k.mul(&k.v, &k.v, x, f)
		}
		if c != nil {
			k.series(&k.w, &k.y, f, cosSeries)
			k.mul(&k.w, &k.w, &k.y, f+1)
			c.Sub(&k.powers[0], &k.w)
		}
		if s != nil {
			s.Set(&k.v)
		}
		return
	}

	// Let v = 1 - cos(x / 2**h). Then 1 - cos(2x) = 2v(2 - v) = 4v - 2v².
	// The absolute error of v grows fourfold with each step. The root
	// divides it by sin(x).
	g := f + 2*uint(h) + uint(int(f)-x.BitLen()) + 6
	k.w.Lsh(x, g-f)
	k.w.Rsh(&k.w, uint(h))
	k.mul(&k.y, &k.w, &k.w, g)
	k.series(&k.v, &k.y, g, cosSeries)
	k.mul(&k.v, &k.v, &k.y, g+1)
	for i := 0; i < h; i++ {
		k.mul(&k.w, &k.v, &k.v, g-1)
		k.v.Lsh(&k.v, 2)
		k.v.Sub(&k.v, &k.w)
	}
	one := &k.powers[0] // 2**g
	if s != nil {
		// sin²(x) = v(2 - v)
		k.w.Lsh(one, 1)
		k.w.Sub(&k.w, &k.v)
		k.prod.Mul(&k.w, &k.v)
		arith.SqrtRem(&k.w, &k.rem, &k.prod)
		s.Rsh(&k.w, g-f)
	}
	if c != nil {
		k.w.Sub(one, &k.v)
		c.Rsh(&k.w, g-f)
	}
}

// arc sets z to atanh(x) or atan(x) for a small |x|. The number of terms is
// inversely proportional to the number of leading zeros of x.
func (k *fixed) arc(z, x *big.Int, f uint, hyperbolic bool) {
	// x ± x³/3 + x⁵/5 ± ...
	k.mul(&k.y, x, x, f)
	if !hyperbolic {
		k.y.Neg(&k.y)
	}
	k.v.Set(x)
	z.Set(x)
	for d := uint64(3); ; d += 2 {
		k.mul(&k.v, &k.v, &k.y, f)
		if k.v.BitLen() <= 1 {
			return
		}
		k.w.Set(&k.v)
		k.divWord(&k.w, d)
		z.Add(z, &k.w)
	}
}

// arcOnly reports whether arc alone is the best choice for an argument
// below 2**-zeros.
func arcOnly(f uint, zeros int) bool {
	return zeros > 0 && float64(f)/float64(zeros) < 6+math.Sqrt(float64(f))/4
}

// setFloat sets z to y * 2**f for |y| < 4.
func (k *fixed) setFloat(z *big.Int, y float64, f uint) {
	z.SetInt64(int64(math.Ldexp(y, 60)))
	if f >= 60 {
		z.Lsh(z, f-60)
	} else {
		z.Rsh(z, 60-f)
	}
}

// float returns m / 2**f for m >= 0.
func (k *fixed) float(m *big.Int, f uint) float64 {
	shift := uint(max(m.BitLen()-64, 0))
	return math.Ldexp(float64(k.word.Rsh(m, shift).Uint64()), int(shift)-int(f))
}

// The logarithm and arctangent start from an estimate y with an absolute
// error of at most 2**-seedBits. The exact correction is the same function
// of an argument close to one or zero, where a short series suffices.
const seedBits = 48

// seedPrecision returns the precision for an estimate that leaves about
// three terms of the series.
func seedPrecision(f uint) uint { return f/5 + 8 }

// log sets z to log(x) for 1/4 < x < 4.
func (k *fixed) log(z, x *big.Int, f uint) {
	if g := seedPrecision(f); g <= seedBits+8 {
		k.setFloat(z, math.Log(k.float(x, f)), f)
	} else {
		k.log(z, new(big.Int).Rsh(x, f-g), g)
		z.Lsh(z, f-g)
	}

	// log(x) = y + log(x / e**y)
	neg := z.Sign() < 0
	k.exp(&k.e, k.s.Abs(z), f)
	if neg {
		k.mul(&k.num, x, &k.e, f)
		k.den.SetUint64(1)
		k.den.Lsh(&k.den, f)
	} else {
		k.num.Set(x)
		k.den.Set(&k.e)
	}
	k.logQuo(&k.s, f)
	z.Add(z, &k.s)
}

// logQuo sets z to log(k.num / k.den) for a quotient close to one.
func (k *fixed) logQuo(z *big.Int, f uint) {
	// log(q) = 2 atanh((q - 1) / (q + 1))
	k.c.Sub(&k.num, &k.den)
	k.den.Add(&k.num, &k.den)
	k.div(&k.c, &k.c, &k.den, f)
	k.arc(z, &k.c, f, true)
	z.Lsh(z, 1)
}

// atan2 sets z to atan(s / c) for 0 <= s <= c, 1/2 < c <= 1.
func (k *fixed) atan2(z, s, c *big.Int, f uint) {
	if arcOnly(f, int(f)-s.BitLen()) {
		k.div(&k.c, s, c, f)
		k.arc(z, &k.c, f, false)
		return
	}
	if g := seedPrecision(f); g <= seedBits+8 {
		k.setFloat(z, math.Atan(k.float(s, f)/k.float(c, f)), f) // s <= c
	} else {
		k.atan2(z, new(big.Int).Rsh(s, f-g), new(big.Int).Rsh(c, f-g), g)
		z.Lsh(z, f-g)
	}

	// Rotate the vector (c, s) by the angle -y.
	k.sinCos(&k.s, &k.c, z, f)
	k.mul(&k.num, s, &k.c, f)
	k.mul(&k.e, c, &k.s, f)
	k.num.Sub(&k.num, &k.e)
	k.mul(&k.den, c, &k.c, f)
	k.mul(&k.e, s, &k.s, f)
	k.den.Add(&k.den, &k.e)
	k.div(&k.c, &k.num, &k.den, f)
	k.arc(&k.s, &k.c, f, false)
	z.Add(z, &k.s)
}

// digitBits returns the number of bits in 10**digits, rounded up, or zero.
func digitBits(digits int) uint {
	if digits <= 0 {
		return 0
	}
	return uint(float64(digits)*(math.Ln10/math.Ln2)) + 1
}

// approxExp sets z to e**x with a relative error below 10**-digits. The
// integer part of x must not have more than 19 digits.
func approxExp(z, x *Big, digits int) *Big {
	k := fixedPool.Get().(*fixed)
	defer fixedPool.Put(k)

	// Write x = n*log(10) + r with 0 <= r < log(10).
	f := fixedBits(digits) + fixedGuard
	wide := digitBits(x.adjusted() + 1)
	g := f + wide
	k.setDecimal(&k.in, x, g)
	var n int64
	if neg := x.Signbit(); neg || wide > 0 {
		ln10 := splitLn10.bits(&k.konst, g)
		k.n.QuoRem(&k.in, ln10, &k.m)
		n = k.n.Int64()
		if neg {
			k.m.Sub(ln10, &k.m)
			n = -n - 1
		}
		k.in.Rsh(&k.m, wide)
	}
	k.exp(&k.out, &k.in, f)
	k.decimal(z, &k.out, f, digits+1)
	z.exp = addExp(z.exp, int(limit64(n)))
	return z
}

// limit64 bounds an exponent to a value just outside of the valid range.
func limit64(n int64) int64 {
	switch {
	case n > cst.MaxScaleInf:
		return cst.MaxScaleInf
	case n < -cst.MaxScaleInf:
		return -cst.MaxScaleInf
	}
	return n
}

// approxLog sets z to log(x), or log10(x) if ten, for a finite positive x
// whose logarithm is irrational. The relative error is below 10**-digits.
func approxLog(z, x *Big, digits int, ten bool) *Big {
	k := fixedPool.Get().(*fixed)
	defer fixedPool.Put(k)

	// Write x = m * 10**e with 0.4 <= m < 4.
	e := x.adjusted()
	if getmsd(x, 1) >= 4 {
		e++
	}
	var m Big
	m.setShared(x)
	m.exp -= e

	f := fixedBits(digits) + fixedGuard
	log := &k.out
	k.setDecimal(&k.in, &m, f)
	near := false
	if e == 0 {
		// Next to one, the logarithm is about as small as x - 1.
		k.den.SetUint64(1)
		k.den.Lsh(&k.den, f)
		if k.num.Sub(&k.in, &k.den).BitLen() < int(f)-3 {
			var d Big
			ContextUnlimited.Sub(&d, &m, one.get())
			f += digitBits(-d.adjusted())
			if near = arcOnly(f, int(digitBits(-d.adjusted()-2))); near {
				k.setDecimal(&k.num, &d, f)
				if d.Signbit() {
					k.num.Neg(&k.num)
				}
				k.den.SetUint64(1)
				k.den.Lsh(&k.den, f)
				k.num.Add(&k.num, &k.den)
				k.logQuo(log, f)
			} else {
				k.setDecimal(&k.in, &m, f)
			}
		}
	}
	if !near {
		k.log(log, &k.in, f)
	}
	if ten {
		k.mul(log, log, splitLog10.bits(&k.konst, f), f)
		if e != 0 {
			k.m.SetInt64(int64(e))
			log.Add(log, k.m.Lsh(&k.m, f))
		}
	} else if e != 0 {
		wide := uint(bits.Len64(arith.Abs(int64(e))))
		k.m.SetInt64(int64(e))
		k.mul(&k.m, &k.m, splitLn10.bits(&k.konst, f+wide), wide)
		log.Add(log, &k.m)
	}

	var sign form
	if log.Sign() < 0 {
		sign = signbit
		log.Neg(log)
	}
	k.decimal(z, log, f, digits+1).form |= sign
	return z
}

// approxTrig sets z to the sine, cosine or tangent of the finite nonzero x.
// The relative error is below 10**-digits. If the result is so close to ±1
// that they agree in all digits, tiny is true and the magnitude of the
// result is below one.
func approxTrig(z, x *Big, digits int, fn trigFunc) (tiny bool) {
	k := fixedPool.Get().(*fixed)
	defer fixedPool.Put(k)

	// Write |x| = q*pi/2 ± r with 0 <= r <= pi/4. The sine of a small
	// residual requires as many more bits as it has leading zeros.
	base := fixedBits(digits) + fixedGuard
	zeros := digitBits(-x.adjusted())
	wide := digitBits(x.adjusted() + 1)
	r := &k.in
	var f uint
	var q uint64
	var neg bool // the sign before r
	for {
		f = base + zeros
		k.setDecimal(r, x, f+wide)
		pi2 := splitPi2.bits(&k.konst, f+wide)
		q, neg = 0, false
		if k.n.Lsh(r, 1).Cmp(pi2) > 0 {
			k.n.QuoRem(r, pi2, r)
			q = k.n.Uint64()
			if k.n.Lsh(r, 1).Cmp(pi2) > 0 {
				r.Sub(pi2, r)
				neg = true
				q++
			}
		}
		if fn == trigCos {
			q++ // cos(x) = sin(x + pi/2)
		}
		r.Rsh(r, wide)
		lead := f - uint(r.BitLen())
		if fn != trigTan && q&1 != 0 {
			// 1 - cos(r) < r²
			tiny = lead > base/2
			break
		}
		if lead <= zeros {
			break
		}
		zeros = lead
		if r.BitLen() < 8 {
			zeros += base
		}
	}

	odd := q&1 != 0
	sin, cos := &k.out, &k.out2
	switch {
	case fn == trigTan:
		k.sinCos(sin, cos, r, f)
		if odd {
			// tan(pi/2 + r) = -1 / tan(r)
			sin, cos = cos, sin
			neg = !neg
		}
		k.div(sin, sin, cos, f)
	case odd:
		if tiny {
			sin.SetUint64(1)
			sin.Lsh(sin, f)
		} else {
			k.sinCos(nil, sin, r, f)
		}
		neg = q&2 != 0
	default:
		k.sinCos(sin, nil, r, f)
		neg = neg != (q&2 != 0)
	}
	// The sine and tangent are odd.
	if fn != trigCos && x.Signbit() {
		neg = !neg
	}
	k.decimal(z, sin, f, digits+1).SetSignbit(neg)
	return tiny
}

// approxAngle sets z to asin(x), acos(x) or atan(x) for a finite nonzero x
// in the domain of the function, except for acos(1) = 0. The relative error
// is below 10**-digits.
func approxAngle(z, x *Big, digits int, fn angleFunc) *Big {
	k := fixedPool.Get().(*fixed)
	defer fixedPool.Put(k)

	// Set s/c to the tangent of the angle for |x|, with s and c <= 1.
	f := fixedBits(digits) + fixedGuard
	s, c := &k.in, &k.out2
	switch fn {
	case angleAtan:
		one := c.SetUint64(1)
		if x.adjusted() < 0 {
			f += digitBits(-x.adjusted())
			k.setDecimal(s, x, f)
			one.Lsh(one, f)
			break
		}
		one.Lsh(one, f)
		// tan(pi/2 - angle) = 1/x
		k.setInverse(s, x, f, digits)
		s, c = c, s
	default:
		// cos(asin(x)) = sqrt((1 - x) * (1 + x)), about sqrt(2 * (1 - |x|))
		// next to ±1. A small root increases the absolute error.
		var zeros uint
		if x.adjusted() == -1 && getmsd(x, 1) == 9 {
			var d Big
			ContextUnlimited.Sub(&d, one.get(), d.CopyAbs(x))
			zeros = digitBits((1 - d.adjusted()) / 2)
		}
		if fn == angleAsin {
			f += digitBits(-x.adjusted())
		} else if !x.Signbit() {
			f += zeros // the angle is as small as the root
		}
		g := f + zeros + 2
		k.setDecimal(&k.m, x, g)
		k.n.SetUint64(1)
		k.n.Lsh(&k.n, g)
		k.num.Add(&k.n, &k.m)
		k.den.Sub(&k.n, &k.m)
		k.prod.Mul(&k.num, &k.den)
		arith.SqrtRem(&k.n, &k.rem, &k.prod)
		c.Rsh(&k.n, g-f)
		s.Rsh(&k.m, g-f)
		if fn == angleAcos {
			s, c = c, s
		}
	}

	out := &k.out
	if s.Cmp(c) <= 0 {
		k.atan2(out, s, c, f)
	} else {
		k.atan2(out, c, s, f)
		out.Sub(splitPi2.bits(&k.konst, f), out)
	}
	neg := x.Signbit()
	if fn == angleAcos && neg {
		k.konst.Lsh(splitPi2.bits(&k.konst, f), 1)
		out.Sub(&k.konst, out)
		neg = false
	}
	return k.decimal(z, out, f, digits+1).SetSignbit(neg)
}

// setInverse sets z to 2**f / |x| for |x| >= 1. Values below 10**-digits
// become zero.
func (k *fixed) setInverse(z *big.Int, x *Big, f uint, digits int) {
	if x.adjusted() > digits+2 {
		z.SetUint64(0)
		return
	}
	m := &x.unscaled
	if x.isCompact() {
		m = k.word.SetUint64(x.compact)
	}
	k.num.SetUint64(1)
	k.num.Lsh(&k.num, f)
	if x.exp > 0 {
		m = k.den.Mul(m, arith.BigPow10(uint64(x.exp)))
	} else {
		k.num.Mul(&k.num, arith.BigPow10(uint64(-x.exp)))
	}
	z.QuoRem(&k.num, m, &k.rem)
}

type angleFunc uint8

const (
	angleAsin angleFunc = iota
	angleAcos
	angleAtan
)
