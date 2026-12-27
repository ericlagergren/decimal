package decimal

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/ericlagergren/decimal/v4/internal/arith"
)

// within fails the test if f does not return in a reasonable time.
func within(t *testing.T, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { defer close(done); f() }()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("timed out")
	}
}

// Exp, Log, Log10 and Atan2 cannot return an exact irrational result, and
// near MaxPrecision there is no room for guard digits.
func TestHugePrecisionIrrational(t *testing.T) {
	two, one, zero, inf := New(2, 0), New(1, 0), New(0, 0), new(Big).SetInf(false)
	tiny := New(-1, MaxPrecision)
	tiny.exp = -2 * MaxPrecision
	for _, tc := range []struct {
		name string
		f    func(c Context, z *Big) *Big
	}{
		{"exp(1)", func(c Context, z *Big) *Big { return c.Exp(z, one) }},
		{"exp(2)", func(c Context, z *Big) *Big { return c.Exp(z, two) }},
		{"exp(-tiny)", func(c Context, z *Big) *Big { return c.Exp(z, tiny) }},
		{"log(2)", func(c Context, z *Big) *Big { return c.Log(z, two) }},
		{"log(10)", func(c Context, z *Big) *Big { return c.Log(z, New(10, 0)) }},
		{"log10(2)", func(c Context, z *Big) *Big { return c.Log10(z, two) }},
		{"atan2(1, 0)", func(c Context, z *Big) *Big { return c.Atan2(z, one, zero) }},
		{"atan2(0, -1)", func(c Context, z *Big) *Big { return c.Atan2(z, zero, New(-1, 0)) }},
		{"atan2(Inf, Inf)", func(c Context, z *Big) *Big { return c.Atan2(z, inf, inf) }},
	} {
		for _, p := range []int{MaxPrecision - 2, MaxPrecision, UnlimitedPrecision} {
			within(t, func() {
				z := New(42, 0)
				tc.f(Context{Precision: p}, z)
				if want := InvalidOperation | InsufficientStorage; !z.IsNaN(1) || z.Context.Conditions&want != want {
					t.Errorf("%s at precision %d = %s (%v), want NaN and %v", tc.name, p, z, z.Context.Conditions, want)
				}
			})
		}
	}
	// Results that do not depend on the precision remain available.
	for _, tc := range []struct{ got, want *Big }{
		{ContextUnlimited.Exp(new(Big), zero), one},
		{ContextUnlimited.Exp(new(Big), inf), inf},
		{ContextUnlimited.Atan2(new(Big), zero, one), zero},
		{ContextUnlimited.Atan2(new(Big), one, inf), zero},
	} {
		if tc.got.Cmp(tc.want) != 0 {
			t.Errorf("got %s, want %s", tc.got, tc.want)
		}
	}
}

// The multiples of pi must be rounded once, after applying the sign.
func TestAtan2SpecialRounding(t *testing.T) {
	inf, ninf := new(Big).SetInf(false), new(Big).SetInf(true)
	exact := Context{Precision: 150}
	for _, tc := range []struct {
		name     string
		y, x     *Big
		num, den uint64
	}{
		{"pi", New(0, 0), New(-1, 0), 1, 1},
		{"pi/2", New(1, 0), New(0, 0), 1, 2},
		{"pi/4", inf, inf, 1, 4},
		{"3pi/4", inf, ninf, 3, 4},
	} {
		ref := new(Big).SetUint64(tc.num)
		exact.Quo(ref, exact.Mul(ref, ref, _Pi.get()), new(Big).SetUint64(tc.den))
		for mode := ToNearestEven; mode < unnecessary; mode++ {
			for p := 1; p <= 120; p++ {
				for _, neg := range []bool{false, true} {
					c := Context{Precision: p, RoundingMode: mode}
					y := new(Big).Copy(tc.y).SetSignbit(neg)
					want := c.finishAngle(new(Big).Copy(ref).SetSignbit(neg))
					got := c.Atan2(new(Big), y, tc.x)
					if got.CmpTotal(want) != 0 || got.Context.Conditions != Inexact|Rounded {
						t.Errorf("%s, neg=%t, precision %d, %s: got %s (%v), want %s", tc.name, neg, p, mode, got, got.Context.Conditions, want)
					}
				}
			}
		}
	}
}

func TestAtanHalvings(t *testing.T) {
	for _, tc := range []struct {
		prec int
		x    float64
		want int
	}{
		{16, 0.5, 1},
		{16, 0.25, 0},
		{1000, 1, 29},
		{1000, 0.75, 29},
		{1000, 0.5, 28},
		{1000, math.Ldexp(1, -28), 1},
		{1000, math.Ldexp(1, -29), 0},
		{1000, 0, 0},
		// 2^-r or x/2^-r is not a float64.
		{230000, 0.5, 1014},
		{260000, 0.5, 1098},
		{260000, math.Ldexp(1, -1070), 29},
		{260000, 0, 0},
		{10000000, 0.5, 11959},
	} {
		if got := atanHalvings(tc.prec, tc.x); got != tc.want {
			t.Errorf("atanHalvings(%d, %g) = %d, want %d", tc.prec, tc.x, got, tc.want)
		}
	}
}

func TestTinyAddUnlimited(t *testing.T) {
	// The exact sum may be out of reach, but it must not be approximated.
	x, y := New(1, 0), New(3, 0)
	x.exp, y.exp = MaxPrecision, -5
	if _, ok := ContextUnlimited.tryTinyAdd(new(Big), x, finite, y, finite); ok {
		t.Error("replaced a digit of an exact sum")
	}
}

func TestBinarySplitDynamicSteps(t *testing.T) {
	id := func(uint64) *Big { return one.get() }
	half := func(n uint64) *Big {
		if n == 0 {
			return one.get()
		}
		return two.get()
	}

	// A finite sum is exact, whatever its length.
	for _, terms := range []uint64{1, 16, 17, 100, 333} {
		within(t, func() {
			a := func(n uint64) *Big {
				if n >= terms {
					return new(Big)
				}
				return one.get()
			}
			got := ContextUnlimited.BinarySplitDynamic(new(Big), a, id, id, half)
			// 2 - 2^(1-terms)
			want := ContextUnlimited.Quo(new(Big), one.get(), ContextUnlimited.Pow(new(Big), two.get(), New(int64(terms-1), 0)))
			ContextUnlimited.Sub(want, two.get(), want)
			if got.Cmp(want) != 0 {
				t.Errorf("sum of %d terms = %s, want %s", terms, got, want)
			}
		})
	}

	// The estimate must neither overshoot nor crawl. Quotients dominate a
	// crawl, but only the callbacks are visible here.
	for _, prec := range []int{10, 100, 1000, 5000} {
		var last uint64
		got := Context{Precision: prec}.BinarySplitDynamic(new(Big), func(n uint64) *Big {
			if n > last {
				last = n
			}
			return one.get()
		}, id, id, half)
		if got.Cmp(two.get()) != 0 {
			t.Errorf("precision %d: got %s, want 2", prec, got)
		}
		if limit := uint64(8*prec + 100); last > limit {
			t.Errorf("precision %d: used %d terms", prec, last)
		}
	}
}

func BenchmarkBinarySplitDynamic(b *testing.B) {
	id := func(uint64) *Big { return one.get() }
	for name, q := range map[string]SplitFunc{
		"geometric": func(n uint64) *Big { return New(2, 0) },
		"factorial": func(n uint64) *Big { return new(Big).SetUint64(n + 1) },
	} {
		for _, prec := range []int{50, 500, 5000} {
			b.Run(fmt.Sprintf("%s/%d", name, prec), func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					Context{Precision: prec}.BinarySplitDynamic(new(Big), id, id, id, q)
				}
			})
		}
	}
}

// scaledPhi is 1e20 times the golden ratio. It converges slowly while its
// numerators and denominators gain 20 digits a term.
type scaledPhi struct{}

func (scaledPhi) Next() bool { return true }
func (scaledPhi) Term() Term { return Term{A: New(1, -40), B: New(1, -20)} }

type wallisPhi struct{ scaledPhi }

func (wallisPhi) Wallis() (a, a1, b, b1, p, eps *Big) {
	return new(Big), new(Big), new(Big), new(Big), new(Big), New(1, -3)
}

type lentzPhi struct{ scaledPhi }

func (lentzPhi) Lentz() (f, Δ, C, D, eps *Big) {
	return new(Big), new(Big), new(Big), new(Big), nil
}

func TestContinuedFractionStorage(t *testing.T) {
	c := Context{Precision: 16, MaxScale: 50, MinScale: -50}
	want := New(1618033988749895, -5)
	if got := c.Wallis(new(Big), wallisPhi{}); got.Cmp(want) != 0 {
		t.Errorf("Wallis = %s (%v), want %s", got, got.Context.Conditions, want)
	}
	if got := c.Lentz(new(Big), lentzPhi{}); got.Cmp(want) != 0 {
		t.Errorf("Lentz = %s (%v), want %s", got, got.Context.Conditions, want)
	}
	// The limits still apply to the result.
	c.MaxScale = 10
	if got := c.Wallis(new(Big), wallisPhi{}); !got.IsInf(+1) || got.Context.Conditions&Overflow == 0 {
		t.Errorf("Wallis = %s (%v), want an overflow", got, got.Context.Conditions)
	}
}

func TestRoundToIntegralValueNil(t *testing.T) {
	if z := (Context{}).RoundToIntegralValue(nil); !z.IsNaN(1) || z.Context.Conditions != InvalidOperation {
		t.Errorf("got %s (%v)", z, z.Context.Conditions)
	}
}

// The remainder keeps the identity x = z*y + r, whatever the context.
func TestQuoRemExactRemainder(t *testing.T) {
	for _, tc := range []struct {
		c    Context
		x, y string
	}{
		{Context{Precision: 3}, "12345", "10000"},
		{Context{Precision: 3, MinScale: -2, MaxScale: 2}, "1e-6", "1e-5"},
	} {
		x, _ := new(Big).SetString(tc.x)
		y, _ := new(Big).SetString(tc.y)
		q, r := tc.c.QuoRem(new(Big), x, y, new(Big))
		if sum := ContextUnlimited.FMA(new(Big), q, y, r); sum.Cmp(x) != 0 || r.Context.Conditions != 0 {
			t.Errorf("%s / %s = %s, remainder %s (%v)", x, y, q, r, r.Context.Conditions)
		}
	}
}

// errState is a fmt.State whose writer fails after a number of bytes.
type errState struct {
	fmt.State
	b    strings.Builder
	left int
}

func (s *errState) Write(p []byte) (int, error) {
	if s.left -= len(p); s.left < 0 {
		return 0, errors.New("full")
	}
	return s.b.Write(p)
}
func (s *errState) Width() (int, bool)     { return 0, false }
func (s *errState) Precision() (int, bool) { return 2, true }
func (s *errState) Flag(int) bool          { return false }

func TestFormatExtremeExponent(t *testing.T) {
	dec := func(m int64, exp int) *Big {
		x := New(m, 0)
		x.exp = exp
		return x
	}
	num := func(e int) string { return fmt.Sprintf("%+d", e) }
	const minInt = -arith.MaxInt - 1
	for _, tc := range []struct {
		format string
		x      *Big
		want   string
	}{
		// The plain form does not fit in memory.
		{"%.2f", dec(1, arith.MaxInt), "1E" + num(arith.MaxInt)},
		{"%.2f", dec(-1, arith.MaxInt-1), "-1E" + num(arith.MaxInt-1)},
		{"%f", dec(1, arith.MaxInt), "1E" + num(arith.MaxInt)},
		{"%g", dec(1, arith.MaxInt), "1E" + num(arith.MaxInt)},
		{"%.3g", dec(1, arith.MaxInt), "1.00E" + num(arith.MaxInt)},
		{"%f", dec(1, minInt), "1E" + num(minInt)},
		{"%g", dec(12, -arith.MaxInt), "1.2E" + num(-arith.MaxInt+1)},
		// A fixed number of places hides a small number.
		{"%.2f", dec(1, minInt), "0.00"},
		{"%.2f", dec(0, arith.MaxInt), "0.00"},
		{"%.2f", dec(0, minInt), "0.00"},
		{"%.2f", dec(12, 2), "1200.00"},
		{"%f", dec(12, 2), "1200"},
		{"%g", dec(12, -5), "0.00012"},
	} {
		if got := fmt.Sprintf(tc.format, tc.x); got != tc.want {
			t.Errorf("%s of %s = %.40q, want %q", tc.format, tc.x, got, tc.want)
		}
	}

	within(t, func() {
		s := errState{left: 1000}
		dec(1, arith.MaxInt/2).Format(&s, 'f')
		if n := s.b.Len(); n > 1000 {
			t.Errorf("wrote %d bytes", n)
		}
	})
}

func TestFormatStreamedZeros(t *testing.T) {
	zeros := strings.Repeat("0", 5000)
	for _, tc := range []struct {
		format string
		x      *Big
		want   string
	}{
		{"%5010.2f", New(-12, -5000), "    -12" + zeros + ".00"},
		{"%-5010g", New(12, 5002), "0." + zeros + "12      "},
		{"%05010g", New(-12, 5002), "-000000." + zeros + "12"},
	} {
		if got := fmt.Sprintf(tc.format, tc.x); got != tc.want {
			t.Errorf("%s of %s = %.40q (length %d), want %.40q (length %d)", tc.format, tc.x, got, len(got), tc.want, len(tc.want))
		}
	}
}
