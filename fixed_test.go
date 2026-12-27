package decimal

import (
	"math/rand"
	"strconv"
	"sync"
	"testing"
)

var approximations = []struct {
	name     string
	min, max int // exponents of the argument
	neg      bool
	f        func(z, x *Big, digits int)
}{
	{"exp", -30, 17, true, func(z, x *Big, digits int) { approxExp(z, x, digits) }},
	{"log", -300, 300, false, func(z, x *Big, digits int) { approxLog(z, x, digits, false) }},
	{"log10", -300, 300, false, func(z, x *Big, digits int) { approxLog(z, x, digits, true) }},
	{"sin", -30, 40, true, func(z, x *Big, digits int) { approxTrig(z, x, digits, trigSin) }},
	{"cos", -10, 40, true, func(z, x *Big, digits int) { approxTrig(z, x, digits, trigCos) }},
	{"tan", -30, 40, true, func(z, x *Big, digits int) { approxTrig(z, x, digits, trigTan) }},
	{"asin", -30, -1, true, func(z, x *Big, digits int) { approxAngle(z, x, digits, angleAsin) }},
	{"acos", -30, -1, true, func(z, x *Big, digits int) { approxAngle(z, x, digits, angleAcos) }},
	{"atan", -30, 60, true, func(z, x *Big, digits int) { approxAngle(z, x, digits, angleAtan) }},
}

// randomArg returns a number with the adjusted exponent e. Some lie next to
// one or a multiple of pi/2, where the functions vanish.
func randomArg(r *rand.Rand, e int, neg bool) *Big {
	digits := make([]byte, 1+r.Intn(40))
	for i := range digits {
		digits[i] = byte('0' + r.Intn(10))
	}
	digits[0] = byte('1' + r.Intn(9))
	x := new(Big)
	switch r.Intn(8) {
	case 0:
		if e == -1 || e == 0 {
			// 1 ± 10**-k
			ContextUnlimited.Add(x, one.get(), New(int64(2*e+1), 1+r.Intn(60)))
			break
		}
		fallthrough
	case 1:
		if e >= 0 {
			// A truncated multiple of pi/2.
			ctx := Context{Precision: e + 2 + r.Intn(50), RoundingMode: ToZero}
			ctx.Mul(x, New(int64(1+r.Intn(9)), -e), splitPi2.get(150))
			break
		}
		fallthrough
	default:
		x.SetString(string(digits) + "e" + strconv.Itoa(e+1-len(digits)))
	}
	if neg && r.Intn(2) == 0 {
		x.CopyNeg(x)
	}
	return x
}

func TestApproximationError(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for _, tc := range approximations {
		for i := 0; i < 3000; i++ {
			x := randomArg(r, tc.min+r.Intn(tc.max-tc.min+1), tc.neg)
			if x.CmpAbs(one.get()) == 0 {
				continue
			}
			digits := 1 + r.Intn(60)
			if i%30 == 0 {
				digits = 1 + r.Intn(900)
			}
			var lo, hi, diff Big
			tc.f(&lo, x, digits)
			tc.f(&hi, x, digits+30+r.Intn(200))
			ContextUnlimited.Sub(&diff, &lo, &hi)
			// One unit in the last of the digits is the bound for roundApprox.
			if !diff.isZero() && diff.adjusted() > hi.adjusted()-digits || lo.Precision() < digits {
				t.Fatalf("%s(%s) to %d digits = %s, want %s", tc.name, x, digits, &lo, &hi)
			}
		}
	}
}

// The scratch space and the constants are shared between goroutines.
func TestApproximationRace(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(seed int64) {
			defer wg.Done()
			r := rand.New(rand.NewSource(seed))
			for i := 0; i < 200; i++ {
				digits := 10 + 10*i
				for _, tc := range approximations {
					x := randomArg(r, -2, false)
					var a, b Big
					tc.f(&a, x, digits)
					tc.f(&b, x, digits)
					if a.Cmp(&b) != 0 {
						t.Errorf("%s(%s) to %d digits = %s and %s", tc.name, x, digits, &a, &b)
					}
				}
			}
		}(int64(i))
	}
	wg.Wait()
}

func TestApproximationRange(t *testing.T) {
	// Far overflow must not look like an unsettled rounding decision.
	c := Context{Precision: 16, RoundingMode: ToZero, OperatingMode: Go}
	z := c.Exp(new(Big), New(3, -18))
	if z.Context.Conditions&Overflow == 0 || z.Precision() != 16 {
		t.Errorf("exp(3E18) = %s, %s", z, z.Context.Conditions)
	}
	// A distant exponent must not be expanded to a power of ten.
	for _, fn := range []func(z, x *Big) *Big{c.Acos, c.Cos} {
		if z := fn(new(Big), New(1, MaxScale)); z.Precision() != 16 {
			t.Errorf("got %s", z)
		}
	}
}
