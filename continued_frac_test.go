package decimal

import "testing"

func TestFractionZeroConvergents(t *testing.T) {
	c := Context{Precision: 7}
	for _, tc := range []struct {
		name  string
		terms []Term
		want  *Big
	}{
		{"tiny", []Term{{B: New(0, 0)}, {A: New(1, 80), B: New(1, 0)}}, New(1, 80)},
		{"tinyTail", []Term{{B: New(0, 0)}, {A: New(-1, 80), B: New(1, 0)}, {A: New(1, 0), B: New(1, 0)}}, New(-5, 81)},
		{"cancellation", []Term{{B: New(1, 0)}, {A: New(-1, 0), B: New(1, 0)}}, New(0, 0)},
		// 1 - 1/(1 + 1/1) = 1/2. The second convergent is zero.
		{"intermediate", []Term{{B: New(1, 0)}, {A: New(-1, 0), B: New(1, 0)}, {A: New(1, 0), B: New(1, 0)}}, New(5, 1)},
		// 2 - 4/(2 + 6/(1 + 4/1)) = 3/4.
		{"resume", []Term{{B: New(2, 0)}, {A: New(-4, 0), B: New(2, 0)}, {A: New(6, 0), B: New(1, 0)}, {A: New(4, 0), B: New(1, 0)}}, New(75, 2)},
	} {
		for name, eval := range map[string]func(*Big, Generator) *Big{"Wallis": c.Wallis, "Lentz": c.Lentz} {
			got := eval(WithContext(c), &finiteFraction{terms: tc.terms})
			if !got.IsFinite() || got.Cmp(tc.want) != 0 {
				t.Errorf("%s/%s: got %s, want %s", name, tc.name, got, tc.want)
			}
		}
	}
}

type reusedFraction struct {
	finiteFraction
	scratch [5]Big
}

func (g *reusedFraction) Wallis() (a, a1, b, b1, p, eps *Big) {
	s := &g.scratch
	return &s[0], &s[1], &s[2], &s[3], &s[4], New(1, 20)
}
func (g *reusedFraction) Lentz() (f, delta, C, D, eps *Big) {
	s := &g.scratch
	return &s[0], &s[1], &s[2], &s[3], New(1, 20)
}

func TestFractionFirstQuotient(t *testing.T) {
	c := Context{Precision: 7}
	for _, tc := range []struct {
		n     int64
		want  string
		flags Condition
	}{{1, "0.3333333", Rounded | Inexact}, {3, "1", 0}} {
		g := &finiteFraction{terms: []Term{{B: New(0, 0)}, {A: New(tc.n, 0), B: New(3, 0)}}}
		z := c.Lentz(new(Big), g)
		if z.String() != tc.want || z.Context.Conditions != tc.flags {
			t.Errorf("0 + %d/3: got %s (%s), want %s (%s)", tc.n, z, z.Context.Conditions, tc.want, tc.flags)
		}
	}
}

func TestFractionScratch(t *testing.T) {
	g := new(reusedFraction)
	for _, eval := range []func(*Big, Generator) *Big{Context64.Wallis, Context64.Lentz} {
		for i := range g.scratch {
			g.scratch[i].SetNaN(false)
			g.scratch[i].Context.Conditions = InvalidOperation
		}
		g.finiteFraction = finiteFraction{terms: []Term{{B: New(1, 0)}, {A: New(1, 0), B: New(2, 0)}}}
		got := eval(new(Big), g)
		if got.String() != "1.5" || got.Context.Conditions != 0 {
			t.Errorf("got %s (%s), want exact 1.5", got, got.Context.Conditions)
		}
	}
}

func BenchmarkFraction(b *testing.B) {
	for _, tc := range []struct {
		name string
		eval func(*Big, Generator) *Big
	}{{"Wallis", Context64.Wallis}, {"Lentz", Context64.Lentz}} {
		b.Run(tc.name, func(b *testing.B) {
			g := &finiteFraction{terms: []Term{{B: New(0, 0)}, {A: New(1, 0), B: New(3, 0)}}}
			z := WithContext(Context64)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				g.i = 0
				tc.eval(z, g)
			}
		})
	}
}
