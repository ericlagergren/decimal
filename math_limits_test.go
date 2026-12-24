package decimal

import "testing"

func TestDecNumberMathLimits(t *testing.T) {
	if MaxScale < 999999999 {
		t.Skip("the exponent limits do not fit a 32-bit int")
	}
	c := Context{Precision: 9, MaxScale: 999999999, MinScale: -999999999, DecNumberLimits: true}
	// The restriction on powers is asymmetric for historical reasons.
	// A caller that did not request that restriction retains the wider range.
	for _, tc := range []struct {
		y     int64
		want  string
		flags Condition
	}{
		{999999999, "1.47624619E+845098039", Inexact | Rounded},
		{1000000000, "NaN", InvalidContext},
		{-1000000000, "9.67705411E-845098041", Inexact | Rounded},
	} {
		z := c.Pow(new(Big), New(7, 0), New(tc.y, 0))
		if z.String() != tc.want || z.Context.Conditions != tc.flags {
			t.Errorf("7**%d = %s (%v)", tc.y, z, z.Context.Conditions)
		}
	}
	wide := c
	wide.DecNumberLimits = false
	z := wide.Pow(new(Big), New(7, 0), New(1000000000, 0))
	if z.String() != "1.03337234E+845098040" || z.Context.Conditions != Inexact|Rounded {
		t.Errorf("unrestricted power = %s (%v)", z, z.Context.Conditions)
	}
	for _, op := range []func(*Big, *Big) *Big{c.Log, c.Log10, c.Exp} {
		z := op(new(Big), New(1, 0))
		if !z.IsNaN(1) || z.Context.Conditions != InvalidContext {
			t.Errorf("out-of-range context: %s (%v)", z, z.Context.Conditions)
		}
	}
	c.MaxScale, c.MinScale = 999999, -999999
	for _, x := range []*Big{New(1, -1000000), New(1, 1999998)} {
		z := c.Log(new(Big), x)
		if !z.IsNaN(1) || z.Context.Conditions != InvalidOperation {
			t.Errorf("out-of-range operand %s: %s (%v)", x, z, z.Context.Conditions)
		}
	}
	z = c.Exp(new(Big), New(0, 0))
	if z.String() != "1" || z.Context.Conditions != 0 {
		t.Errorf("valid exp: %s (%v)", z, z.Context.Conditions)
	}
}
