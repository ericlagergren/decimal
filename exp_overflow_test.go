package decimal

import (
	"fmt"
	"testing"
	"time"
)

// With a rounding mode that does not overflow to infinity, a result beyond
// the exponent range saturates at every working precision. Exp must not wait
// for more digits to settle it.
func TestExpOverflowReturns(t *testing.T) {
	full := Context{Precision: 16}
	limited := Context{Precision: 5, MaxScale: 100, MinScale: -100}
	for _, tc := range []struct {
		c    Context
		x    string
		want bool // whether the result overflows
	}{
		{full, "2.302585092994045684E18", false},
		{full, "2.302585092994045685E18", true},
		{full, "3E18", true},
		{full, "9.999E18", true},
		{full, "1E19", true},
		{limited, "232.561", false}, // ln(10^101) = 232.56109...
		{limited, "232.562", true},
		{limited, "1000", true},
	} {
		if tc.c.MaxScale == 0 && MaxScale < 1e10 {
			continue // the arguments are for 64-bit exponents
		}
		for mode := ToNearestEven; mode < unnecessary; mode++ {
			for _, op := range []OperatingMode{GDA, Go} {
				c := tc.c
				c.RoundingMode, c.OperatingMode = mode, op
				name := fmt.Sprintf("exp(%s), %s, operating mode %d", tc.x, mode, op)
				x, _ := new(Big).SetString(tc.x)
				z := new(Big)
				z.Context.Conditions = Overflow | Clamped // sticky, not a result
				done := make(chan struct{})
				go func() { defer close(done); c.Exp(z, x) }()
				select {
				case <-done:
				case <-time.After(20 * time.Second):
					t.Fatalf("%s: timed out", name)
				}
				if z.Context.Conditions&(Overflow|Clamped) != Overflow|Clamped {
					t.Errorf("%s: lost earlier conditions, got %s", name, z.Context.Conditions)
				}
				fresh := c.Exp(new(Big), x)
				if z.CmpTotal(fresh) != 0 {
					t.Errorf("%s: got %s and %s", name, z, fresh)
				}
				if got := fresh.Context.Conditions&Overflow != 0; got != tc.want {
					t.Errorf("%s = %s, %s", name, fresh, fresh.Context.Conditions)
				}
				if !tc.want {
					continue
				}
				if inf := c.halfEven().RoundingMode.overflowToInf(true); fresh.IsInf(+1) != inf {
					t.Errorf("%s = %s", name, fresh)
				} else if !inf && (fresh.adjusted() != c.emax() || fresh.Precision() != c.Precision) {
					t.Errorf("%s = %s, want the largest number", name, fresh)
				}
			}
		}
	}
}
