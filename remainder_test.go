package decimal

import "testing"

func TestRemZeroExponent(t *testing.T) {
	c := Context{Precision: 3, MinScale: -2, MaxScale: 2}
	for _, tc := range []struct {
		x, y, want string
		flags      Condition
	}{
		{"0", "1E-5", "0.0000", Clamped},
		{"-0.00", "1E-6", "-0.0000", Clamped},
		{"-0.00000", "-1", "-0.0000", Clamped},
		{"-0E+4", "1E+3", "-0E+2", Clamped},
		{"0.0000", "1", "0.0000", 0},
		{"0.00", "-1.000", "0.000", 0},
	} {
		x, ok := new(Big).SetString(tc.x)
		if !ok {
			t.Fatal(tc.x)
		}
		y, ok := new(Big).SetString(tc.y)
		if !ok {
			t.Fatal(tc.y)
		}
		z := c.Rem(y, x, y)
		if z.String() != tc.want || z.Context.Conditions != tc.flags {
			t.Errorf("%s %% %s = %s (%s), want %s (%s)", tc.x, tc.y, z, z.Context.Conditions, tc.want, tc.flags)
		}
	}
}
