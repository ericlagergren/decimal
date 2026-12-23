package decimal

import "testing"

func TestContextClamp(t *testing.T) {
	for _, tc := range []struct {
		prec     int
		in, want string
		flags    Condition
	}{
		{3, "1E+4", "1.0E+4", Clamped},
		{3, "1.00E+5", "1.00E+5", 0},
		{3, "-0E+9", "-0E+3", Clamped},
		{3, "-0E-9", "-0E-7", Clamped},
		{3, "1E+6", "Infinity", Overflow | Rounded | Inexact},
		{3, "-9.999E+5", "-Infinity", Overflow | Rounded | Inexact},
		{7, "1", "1.0", Clamped},
		{34, "1E+5", "100000.0000000000000000000000000000", Clamped},
	} {
		c := Context{Precision: tc.prec, MinScale: -5, MaxScale: 5, Clamp: true}
		x, _ := new(Big).SetString(tc.in)
		for _, z := range []*Big{new(Big), x} {
			z.Context.Conditions = DivisionByZero
			c.Set(z, x)
			if z.String() != tc.want || z.Context.Conditions != DivisionByZero|tc.flags || z.Context.Clamp {
				t.Errorf("p=%d %s -> %s (%v), want %s (%v)", tc.prec, tc.in, z, z.Context.Conditions, tc.want, tc.flags)
			}
		}
	}
}
