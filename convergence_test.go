package decimal

import (
	"math/big"
	"math/rand"
	"testing"
)

// repeating is the infinite fraction b0 + a1/(1 + 1/(1 + 1/(1 + ...))).
type repeating struct {
	t      testing.TB
	b0, a1 *Big
	n      int
}

func (g *repeating) Next() bool {
	if g.n++; g.n > 5000 {
		g.t.Fatal("no convergence after 5000 terms")
	}
	return true
}

func (g *repeating) Term() Term {
	switch g.n {
	case 1:
		return Term{A: New(0, 0), B: g.b0}
	case 2:
		return Term{A: g.a1, B: New(1, 0)}
	default:
		return Term{A: New(1, 0), B: New(1, 0)}
	}
}

// The golden ratio converges to within rounding errors that never vanish.
func TestFractionConvergence(t *testing.T) {
	work := Context{Precision: 150}
	phi := work.Sqrt(new(Big), New(5, 0))
	work.Quo(phi, work.Add(phi, phi, New(1, 0)), New(2, 0))
	small := work.Sub(new(Big), phi, New(1, 0)) // 1/phi
	small.SetScale(small.Scale() + 70)

	for name, eval := range map[string]func(Context, *Big, Generator) *Big{"Wallis": Context.Wallis, "Lentz": Context.Lentz} {
		for _, om := range []OperatingMode{GDA, Go} {
			for _, p := range []int{1, 3, 7, 16, 34, 100} {
				for mode := ToNearestEven; mode < unnecessary; mode++ {
					c := Context{Precision: p, RoundingMode: mode, OperatingMode: om}
					for _, tc := range []struct {
						b0, a1, want *Big
					}{{New(1, 0), New(1, 0), phi}, {New(0, 0), New(1, 70), small}} {
						z := eval(c, new(Big), &repeating{t: t, b0: tc.b0, a1: tc.a1})
						// Allow one unit in the last place.
						diff := work.Sub(new(Big), z, tc.want)
						if !z.IsFinite() || z.Precision() > p || diff.CmpAbs(New(1, p-1-tc.want.adjusted())) > 0 {
							t.Errorf("%s, precision %d, %s, %s = %s, want about %.*g", name, p, mode, om, z, p+3, tc.want)
						}
					}
				}
			}
		}
	}
}

// Finite fractions of small integers have infinite and zero convergents.
func TestFractionExact(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	c := Context{Precision: 34}
	tol := big.NewRat(1, 1)
	tol.SetFrac(big.NewInt(1), new(big.Int).Exp(big.NewInt(10), big.NewInt(28), nil))
	for i := 0; i < 20000; i++ {
		b0 := rng.Int63n(13) - 6
		terms := []Term{{A: New(0, 0), B: New(b0, 0)}}
		// A(n) = b(n)A(n-1) + a(n)A(n-2), and likewise for B.
		A, A1, B, B1 := b0, int64(1), int64(1), int64(0)
		for n := 1 + rng.Intn(6); n > 0; n-- {
			a, b := rng.Int63n(6)+1, rng.Int63n(13)-6
			if rng.Intn(2) == 0 {
				a = -a
			}
			terms = append(terms, Term{A: New(a, 0), B: New(b, 0)})
			A, A1 = b*A+a*A1, A
			B, B1 = b*B+a*B1, B
		}
		for name, eval := range map[string]func(*Big, Generator) *Big{"Wallis": c.Wallis, "Lentz": c.Lentz} {
			z := eval(new(Big), &finiteFraction{terms: terms})
			if B == 0 {
				if name == "Wallis" && !z.IsInf(0) {
					t.Errorf("Wallis%v = %s, want an infinity", terms, z)
				}
				continue
			}
			want := big.NewRat(A, B)
			if d := new(big.Rat).Sub(z.Rat(nil), want); !z.IsFinite() || d.Abs(d).Cmp(tol) > 0 {
				t.Fatalf("%s%v = %s, want %s", name, terms, z, want.FloatString(20))
			}
		}
	}
}

func TestBinarySplitDynamicRounding(t *testing.T) {
	// The sum of 0.9**n is 10. Its tail is ten times the last term.
	one := func(uint64) *Big { return New(1, 0) }
	for _, om := range []OperatingMode{GDA, Go} {
		for _, p := range []int{1, 3, 7, 16, 34, 100} {
			for mode := ToNearestEven; mode < unnecessary; mode++ {
				c := Context{Precision: p, RoundingMode: mode, OperatingMode: om}
				z := c.BinarySplitDynamic(new(Big), func(n uint64) *Big {
					if n > 100000 {
						t.Fatalf("precision %d, %s: no convergence", p, mode)
					}
					return New(1, 0)
				}, func(n uint64) *Big {
					if n == 0 {
						return New(1, 0)
					}
					return New(9, 1)
				}, one, one)
				if d := new(Big); !z.IsFinite() || z.Precision() > p || (Context{Precision: 200}).Sub(d, z, New(10, 0)).CmpAbs(New(1, p-2)) > 0 {
					t.Errorf("precision %d, %s, %s: got %s, want 10", p, mode, om, z)
				}
			}
		}
	}
}
