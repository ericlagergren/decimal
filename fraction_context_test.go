package decimal

import "testing"

type contextualFraction struct {
	*finiteFraction
	ctx Context
}

func (g contextualFraction) Context() Context { return g.ctx }

func TestFractionContext(t *testing.T) {
	for _, method := range []struct {
		name string
		eval func(Context, *Big, Generator) *Big
	}{{"Wallis", Context.Wallis}, {"Lentz", Context.Lentz}} {
		t.Run(method.name, func(t *testing.T) {
			// 1 + 1/8 = 1.125. Distinguish all three possible contexts.
			terms := []Term{{B: New(1, 0)}, {A: New(1, 0), B: New(8, 0)}}
			c := Context{Precision: 3, RoundingMode: ToPositiveInf}
			dst := Context{Precision: 7, Conditions: Clamped}
			for _, tc := range []struct {
				g    Generator
				want string
			}{
				{&finiteFraction{terms: terms}, "1.13"},
				{contextualFraction{&finiteFraction{terms: terms}, Context{Precision: 4}}, "1.125"},
				{&finiteFraction{terms: []Term{{B: New(1125, 3)}}}, "1.13"},
			} {
				z := WithContext(dst)
				want := dst
				if tc.want != "1.125" {
					want.Conditions |= Rounded | Inexact
				}
				if got := method.eval(c, z, tc.g); got != z || z.String() != tc.want || z.Context != want {
					t.Errorf("got %s (%+v), want %s (%+v)", z, z.Context, tc.want, want)
				}
			}
			z := WithContext(dst)
			method.eval(c, z, &finiteFraction{terms: []Term{{B: New(0, 2).SetSignbit(true)}}})
			if z.String() != "-0.00" || z.Context != dst {
				t.Errorf("one-term zero: %s (%+v)", z, z.Context)
			}
			g := &finiteFraction{terms: terms}
			method.eval(Context{Precision: -1}, z, g)
			if g.i != 0 || !z.IsNaN(1) || z.Context.Conditions != Clamped|InvalidContext {
				t.Errorf("invalid context: %s (%+v), Next called %d times", z, z.Context, g.i)
			}
		})
	}
}
