package decimal

import "testing"

func TestConstantContext(t *testing.T) {
	for _, tc := range []struct {
		name string
		eval func(Context, *Big) *Big
		want string
	}{{"E", Context.E, "2.719"}, {"Pi", Context.Pi, "3.142"}} {
		t.Run(tc.name, func(t *testing.T) {
			for _, mode := range []OperatingMode{GDA, Go} {
				c := Context{OperatingMode: mode, Precision: 4, RoundingMode: ToPositiveInf}
				dst := Context{Precision: 9, Conditions: Clamped}
				z := WithContext(dst)
				want := dst
				want.Conditions |= Inexact | Rounded
				if got := tc.eval(c, z); got != z || z.String() != tc.want || z.Context != want {
					t.Errorf("%v: got %s (%+v), want %s (%+v)", mode, z, z.Context, tc.want, want)
				}
			}
			for _, c := range []Context{{Precision: -1}, {Precision: constPrec + 1, RoundingMode: unnecessary}} {
				z := tc.eval(c, new(Big))
				if !z.IsNaN(1) || z.Context.Conditions != InvalidContext {
					t.Errorf("invalid context: %s (%v)", z, z.Context.Conditions)
				}
			}
		})
	}
}

func TestConstantWorkingPrecision(t *testing.T) {
	for _, eval := range []func(Context, *Big) *Big{Context.E, Context.Pi} {
		c := Context{Precision: constPrec + 1}
		want := eval(c, new(Big))
		c.OperatingMode = Go
		c.MaxScale = 2
		c.MinScale = -2
		got := eval(c, new(Big))
		if got.CmpTotal(want) != 0 || got.Precision() != c.Precision || got.Context.Conditions != Inexact|Rounded {
			t.Errorf("bounded calculation: %s (%v), want %s", got, got.Context.Conditions, want)
		}
		for _, p := range []int{MaxPrecision, UnlimitedPrecision} {
			z := eval(Context{Precision: p}, new(Big))
			if !z.IsNaN(1) || z.Context.Conditions != InvalidOperation|InvalidContext|InsufficientStorage {
				t.Errorf("precision %d: %s (%v)", p, z, z.Context.Conditions)
			}
		}
	}
}

// Compare every precision around the length of the cached constants, and all
// rounding modes, with a longer evaluation.
func TestConstantRounding(t *testing.T) {
	for name, eval := range map[string]func(Context, *Big) *Big{"E": Context.E, "Pi": Context.Pi} {
		ref := eval(Context{Precision: 400}, new(Big))
		for _, p := range []int{1, 2, 16, 34, 100, 290, 295, 296, 297, 298, 299, 300, 301, 302, 303, 310, 340} {
			for mode := ToNearestEven; mode < unnecessary; mode++ {
				for _, om := range []OperatingMode{GDA, Go} {
					c := Context{Precision: p, RoundingMode: mode, OperatingMode: om}
					want := (Context{Precision: p, RoundingMode: mode}).Set(new(Big), ref)
					if z := eval(c, new(Big)); z.CmpTotal(want) != 0 || z.Context.Conditions != Inexact|Rounded {
						t.Errorf("%s, precision %d, %s, %s = %s (%v), want %s", name, p, mode, om, z, z.Context.Conditions, want)
					}
				}
			}
		}
	}
	// A zero precision selects the default.
	if z := (Context{}).Pi(new(Big)); z.String() != "3.141592653589793" {
		t.Errorf("Pi at the default precision = %s", z)
	}
}
