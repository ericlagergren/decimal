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

func TestExpDirectedBoundaries(t *testing.T) {
	// The inputs are just below ln(2) and just above ln(10).
	for _, tc := range []struct {
		x, down, up string
	}{
		{"0.69314718", "1.9", "2.0"},
		{"2.302585093", "10", "11"},
	} {
		for mode, want := range map[RoundingMode]string{
			ToZero: tc.down, ToNegativeInf: tc.down,
			AwayFromZero: tc.up, ToPositiveInf: tc.up,
		} {
			c := Context{Precision: 2, RoundingMode: mode, OperatingMode: Go}
			for _, alias := range []bool{false, true} {
				x, _ := new(Big).SetString(tc.x)
				z := new(Big)
				if alias {
					z = x
				}
				z.Context.Conditions = Clamped
				c.Exp(z, x)
				if z.String() != want || z.Context.Conditions != Clamped|Inexact|Rounded {
					t.Errorf("Exp(%s) %v alias=%t = %s (%v), want %s", tc.x, mode, alias, z, z.Context.Conditions, want)
				}
			}
		}
	}
}

func TestExpRoundsToMinimumNormal(t *testing.T) {
	c := Context{Precision: 3, MinScaleSet: true, Traps: Underflow}
	z := WithContext(c)
	c.Exp(z, New(-1, 5))
	if z.String() != "1.00" || z.Context.Conditions != Subnormal|Underflow|Inexact|Rounded || z.Context.Err() != Underflow {
		t.Errorf("Exp(-0.00001) = %s (%v), want 1.00 with trapped underflow", z, z.Context.Conditions)
	}
}
