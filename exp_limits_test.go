package decimal

import "testing"

func TestExpDirectedLimits(t *testing.T) {
	const rounded = Inexact | Rounded
	const tiny = Subnormal | Underflow | rounded
	for _, tc := range []struct {
		input string
		mode  RoundingMode
		want  string
		flags Condition
	}{
		{"1e20", ToZero, "999", Overflow | rounded},
		{"1e20", ToNegativeInf, "999", Overflow | rounded},
		{"1e20", ToPositiveInf, "Infinity", Overflow | rounded},
		{"-1e20", ToPositiveInf, "0.0001", tiny},
		{"-1e20", AwayFromZero, "0.0001", tiny},
		{"-1e20", ToZero, "0.0000", tiny | Clamped},
		{"1e-30", ToPositiveInf, "1.01", rounded},
		{"1e-30", ToNegativeInf, "1.00", rounded},
		{"-1e-30", ToZero, "0.999", rounded},
		{"-1e-30", ToNegativeInf, "0.999", rounded},
		{"-1e-30", AwayFromZero, "1.00", rounded},
	} {
		c := Context{Precision: 3, MaxScale: 2, MinScale: -2, RoundingMode: tc.mode, OperatingMode: Go}
		for _, alias := range []bool{false, true} {
			x, _ := new(Big).SetString(tc.input)
			z := new(Big)
			if alias {
				z = x
			}
			z.Context.Conditions = DivisionByZero
			c.Exp(z, x)
			if z.String() != tc.want || z.Context.Conditions != tc.flags|DivisionByZero {
				t.Errorf("Exp(%s) %v in-place=%t: got %s (%v), want %s (%v)", tc.input, tc.mode, alias, z, z.Context.Conditions, tc.want, tc.flags|DivisionByZero)
			}
		}
	}
}
