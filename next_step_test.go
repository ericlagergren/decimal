package decimal

import "testing"

func TestNextAcrossPrecisionBoundary(t *testing.T) {
	for _, tc := range []struct{ x, minus, plus string }{
		{"1.2399999", "1.23", "1.24"},
		{"1.2400001", "1.24", "1.25"},
		{"-1.2399999", "-1.24", "-1.23"},
		{"-1.2400001", "-1.25", "-1.24"},
		{"1.2400000", "1.23", "1.25"},
		{"0.00019999", "0.0001", "0.0002"},
		{"0.00020000", "0.0001", "0.0003"},
		{"-0.00020001", "-0.0003", "-0.0002"},
		{"999.000001", "999", "Infinity"},
		{"999.99999999999999999999", "999", "Infinity"},
		{"-0E+999", "-0.0001", "0.0001"},
	} {
		for _, mode := range []OperatingMode{GDA, Go} {
			c := Context{Precision: 3, MinScale: -2, MaxScale: 2, OperatingMode: mode}
			for i, op := range []func(*Big, *Big) *Big{c.NextMinus, c.NextPlus} {
				for _, alias := range []bool{false, true} {
					x, _ := new(Big).SetString(tc.x)
					z := new(Big)
					if alias {
						z = x
					}
					z.Context.Conditions = Inexact | DivisionByZero
					op(z, x)
					if want := []string{tc.minus, tc.plus}[i]; z.String() != want || z.Context.Conditions != Inexact|DivisionByZero {
						t.Errorf("%v %s, alias %t: got %s (%v), want %s and original flags", mode, tc.x, alias, z, z.Context.Conditions, want)
					}
				}
			}
		}
	}
}

func TestNextUnlimitedPrecision(t *testing.T) {
	c := Context{Precision: UnlimitedPrecision}
	for _, op := range []func(*Big, *Big) *Big{c.NextMinus, c.NextPlus} {
		z := op(new(Big), New(1, 0))
		if !z.IsNaN(1) || z.Context.Conditions != InvalidOperation|InvalidContext {
			t.Errorf("got %s (%v)", z, z.Context.Conditions)
		}
	}
}
