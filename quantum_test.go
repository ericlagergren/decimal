package decimal

import "testing"

func TestDecimalQuantum(t *testing.T) {
	c := Context{Precision: 4, MaxScale: 9, MinScale: -9}
	for _, tc := range []struct {
		rescale    bool
		x, y, want string
		flags      Condition
	}{
		{false, "123.45", "1E+1", "1.2E+2", Inexact | Rounded},
		{false, "Infinity", "-Inf", "Infinity", 0},
		{false, "0", "-Inf", "NaN", InvalidOperation},
		{false, "NaN15", "-sNaN23", "-NaN23", InvalidOperation},
		{true, "1.25", "-1.0", "1.2", Inexact | Rounded},
		{true, "-7", "2", "-0E+2", Inexact | Rounded},
		{true, "Infinity", "4", "NaN", InvalidOperation},
		{true, "1", "0.5", "NaN", InvalidOperation},
		{true, "1", "1E+99", "NaN", InvalidOperation},
		{true, "-0", "-12", "-0E-12", 0},
	} {
		for dst := 0; dst < 3; dst++ {
			x, _ := new(Big).SetString(tc.x)
			y, _ := new(Big).SetString(tc.y)
			z := []*Big{new(Big), x, y}[dst]
			z.Context.Conditions = DivisionByZero
			if tc.rescale {
				c.Rescale(z, x, y)
			} else {
				c.QuantizeLike(z, x, y)
			}
			if z.String() != tc.want || z.Context.Conditions != DivisionByZero|tc.flags {
				t.Errorf("rescale=%v x=%s y=%s alias=%d: got %s (%v), want %s (%v)", tc.rescale, tc.x, tc.y, dst, z, z.Context.Conditions, tc.want, tc.flags)
			}
		}
	}
}
