package decimal

import (
	"math"
	"math/big"
	"sync/atomic"

	"github.com/ericlagergren/decimal/v4/internal/arith"
)

// constCacheMax bounds the digits of a cached constant. The cached
// forms of all constants then take well under a megabyte.
const constCacheMax = 1e5

// splitConst is a constant given as a quotient of integers computed by
// binary splitting. The longest value computed so far is cached.
type splitConst struct {
	// ratio returns integers whose quotient differs from the constant by
	// less than 10**-digits.
	ratio func(digits int) (num, den *big.Int)
	cache atomic.Value // *splitValue
	fixed atomic.Value // *splitBits
}

// splitValue is an immutable cache entry.
type splitValue struct {
	digits int // correct digits after the radix
	x      *Big
}

// splitBits is an immutable cache entry for the binary form.
type splitBits struct {
	f uint // bits after the radix
	x *big.Int
}

var (
	splitPi  = splitConst{ratio: piRatio}
	splitPi2 = splitConst{ratio: func(digits int) (num, den *big.Int) {
		num, den = piRatio(digits)
		return num, den.Lsh(den, 1)
	}}
	splitE     = splitConst{ratio: eRatio}
	splitLn10  = splitConst{ratio: ln10Ratio}
	splitLog10 = splitConst{ratio: log10Ratio} // log10(e) = 1/ln(10)
)

// get returns the constant with at least the given number of correct digits
// after the radix. The result must not be modified.
func (s *splitConst) get(digits int) *Big {
	if v, ok := s.cache.Load().(*splitValue); ok && v.digits >= digits {
		return v.x
	}
	if digits > constCacheMax {
		return s.compute(digits)
	}
	// Leave room for retries and for callers with a few more guard digits.
	// A race between writers only repeats some work.
	digits = min(digits+digits/8, constCacheMax)
	x := s.compute(digits)
	s.cache.Store(&splitValue{digits: digits, x: x})
	return x
}

// compute truncates the quotient to digits+2 places.
func (s *splitConst) compute(digits int) *Big {
	digits += 2
	num, den := s.ratio(digits)
	num.Mul(num, new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(digits)), nil))
	return new(Big).SetBigMantScale(num.Quo(num, den), digits)
}

// bitsFor returns a number of bits that covers the given decimal digits.
func bitsFor(digits int) uint {
	return uint(float64(digits)*(math.Ln10/math.Ln2)) + 8
}

// piRatio evaluates the series of the Chudnovsky brothers. For
//
//	a(n) = 13591409 + 545140134n
//	p(0) = 1, p(n) = (5 - 6n)(2n - 1)(6n - 1)
//	q(0) = 1, q(n) = n³ * 640320³/24
//
// it is 426880*sqrt(10005) / pi = Σ a(n) p(0)...p(n) / (q(0)...q(n)).
// Every term gains more than 14 digits.
func piRatio(digits int) (num, den *big.Int) {
	_, q, t := piSplit(0, int64(digits)/14+2)
	b := bitsFor(digits + 4)
	num = big.NewInt(10005)
	num = isqrt(num.Lsh(num, 2*b))
	num.Mul(num, q.Mul(q, big.NewInt(426880)))
	return num, t.Lsh(t, b)
}

func piSplit(lo, hi int64) (p, q, t *big.Int) {
	if hi-lo == 1 {
		p, q = big.NewInt(1), big.NewInt(1)
		if n := lo; n > 0 {
			p.Mul(big.NewInt((5-6*n)*(2*n-1)), big.NewInt(6*n-1))
			q.Mul(big.NewInt(n*n), big.NewInt(n))
			q.Mul(q, big.NewInt(10939058860032000))
		}
		t = new(big.Int).Mul(big.NewInt(13591409+545140134*lo), p)
		return p, q, t
	}
	mid := lo + (hi-lo)/2
	p, q, t = piSplit(lo, mid)
	p2, q2, t2 := piSplit(mid, hi)
	t.Add(t.Mul(t, q2), t2.Mul(t2, p))
	return p.Mul(p, p2), q.Mul(q, q2), t
}

// eRatio sums 1/n!.
func eRatio(digits int) (num, den *big.Int) {
	n, limit := 2.0, float64(digits+1)*math.Ln10
	for lgamma(n+1) < limit {
		n *= 1.25
	}
	p, q := eSplit(0, int64(n)+2)
	return p.Add(p, q), q
}

func lgamma(x float64) float64 {
	y, _ := math.Lgamma(x)
	return y
}

// eSplit returns p/q = Σ lo!/n! for lo < n <= hi with q = hi!/lo!.
func eSplit(lo, hi int64) (p, q *big.Int) {
	if hi-lo == 1 {
		return big.NewInt(1), big.NewInt(hi)
	}
	mid := lo + (hi-lo)/2
	p, q = eSplit(lo, mid)
	p2, q2 := eSplit(mid, hi)
	p.Add(p.Mul(p, q2), p2)
	return p, q.Mul(q, q2)
}

// ln10Ratio uses
//
//	ln 10 = 46 atanh(1/31) + 34 atanh(1/49) + 20 atanh(1/161)
func ln10Ratio(digits int) (num, den *big.Int) {
	num, den = new(big.Int), big.NewInt(1)
	for _, m := range [...]struct{ c, x int64 }{{46, 31}, {34, 49}, {20, 161}} {
		// atanh(1/x) = Σ 1 / ((2k + 1) x**(2k + 1))
		n := int64(float64(digits+2)/(2*math.Log10(float64(m.x)))) + 2
		b, q, t := atanhSplit(m.x*m.x, 0, n)
		// The first denominator is x instead of x².
		t.Mul(t, big.NewInt(m.c*m.x))
		b.Mul(b, q)
		num.Mul(num, b)
		num.Add(num, t.Mul(t, den))
		den.Mul(den, b)
	}
	return num, den
}

func log10Ratio(digits int) (num, den *big.Int) {
	den, num = ln10Ratio(digits + 1)
	return num, den
}

// atanhSplit returns t/(bq) = Σ 1 / ((2k + 1) x2**(k-lo+1)) for lo <= k < hi.
func atanhSplit(x2, lo, hi int64) (b, q, t *big.Int) {
	if hi-lo == 1 {
		return big.NewInt(2*lo + 1), big.NewInt(x2), big.NewInt(1)
	}
	mid := lo + (hi-lo)/2
	b, q, t = atanhSplit(x2, lo, mid)
	b2, q2, t2 := atanhSplit(x2, mid, hi)
	t.Mul(t, q2)
	t.Add(t.Mul(t, b2), t2.Mul(t2, b))
	return b.Mul(b, b2), q.Mul(q, q2), t
}

// bits returns the constant times 2**f, truncated by at most a few units.
// The result must not be modified. z may be used as storage.
func (s *splitConst) bits(z *big.Int, f uint) *big.Int {
	v, ok := s.fixed.Load().(*splitBits)
	if !ok || v.f < f {
		n := f
		if f <= constCacheMax*3 {
			// As in get. The minimum covers all short precisions.
			n = f + f/8 + 512
		}
		num, den := s.ratio(int(float64(n)*(math.Ln2/math.Ln10)) + 2)
		v = &splitBits{f: n, x: num.Quo(num.Lsh(num, n), den)}
		if f <= constCacheMax*3 {
			s.fixed.Store(v)
		}
	}
	if v.f == f {
		return v.x
	}
	return z.Rsh(v.x, v.f-f)
}

// isqrt returns the integer square root of the positive x.
func isqrt(x *big.Int) *big.Int {
	var s, r big.Int
	arith.SqrtRem(&s, &r, x)
	return &s
}
