package decimal

import "testing"

func TestPowerRounding(t *testing.T) {
	const rounded = Inexact | Rounded
	for _, tc := range []struct {
		x, y, want string
		p          int
		mode       RoundingMode
		flags      Condition
	}{
		{"0.5", "Inf", "0", 9, ToNearestEven, 0},
		{"0.5", "-Inf", "Infinity", 9, ToNearestEven, 0},
		{"1000", "-Inf", "0", 9, ToNearestEven, 0},
		{"1000", "Inf", "Infinity", 9, ToNearestEven, 0},
		{"1.00", "Inf", "1.00", 3, ToNearestEven, rounded},
		{"1", "12.3", "1.00", 3, ToNearestEven, rounded},
		{"4", "0.5", "2.00", 3, ToNearestEven, rounded},
		{"2", "0.5", "1.42", 3, ToPositiveInf, rounded},
		{"1.5625", "0.5", "1.3", 2, ToNearestAway, rounded},
		// 35^33 starts with 900006. The nonzero tail matters even
		// when the first several discarded digits are zero.
		{"35", "33", "1E+51", 1, AwayFromZero, rounded},
		{"35", "33", "9E+50", 1, ToZero, rounded},
		{"1123.32456", "8", "2.53537401E+24", 9, ToNearestAway, rounded},
		{"-18861647", "99794587", "-4.28957459E+726063462", 9, ToNearestAway, rounded},
	} {
		c := Context{Precision: tc.p, RoundingMode: tc.mode}
		// xpow159 exceeds the exponent range on 32-bit builds.
		if tc.x == "-18861647" && MaxScale < 726063462 {
			tc.want, tc.flags = "-Infinity", rounded|Overflow
		}
		for dest := 0; dest < 3; dest++ {
			x, _ := new(Big).SetString(tc.x)
			y, _ := new(Big).SetString(tc.y)
			z := []*Big{new(Big), x, y}[dest]
			z.Context.Conditions = Clamped
			c.Pow(z, x, y)
			if z.String() != tc.want || z.Context.Conditions != tc.flags|Clamped {
				t.Errorf("%s ** %s dest %d = %s (%v), want %s (%v)", tc.x, tc.y, dest, z, z.Context.Conditions, tc.want, tc.flags|Clamped)
			}
		}
	}
}

func TestPowerExponentRange(t *testing.T) {
	const rounded = Inexact | Rounded
	c := Context{Precision: 7, MinScale: -95, MaxScale: 96, RoundingMode: ToNegativeInf}
	for _, tc := range []struct {
		x, y, want string
		flags      Condition
	}{
		{"1.000001", "1e-101", "1.000000", rounded},
		{"1E-198", "0.5", "1.00E-99", rounded | Subnormal | Underflow},
	} {
		x, _ := new(Big).SetString(tc.x)
		y, _ := new(Big).SetString(tc.y)
		z := c.Pow(x, x, y)
		if z.String() != tc.want || z.Context.Conditions != tc.flags {
			t.Errorf("%s ** %s = %s (%v), want %s (%v)", tc.x, tc.y, z, z.Context.Conditions, tc.want, tc.flags)
		}
	}
}

func TestPowerUnlimitedInteger(t *testing.T) {
	for _, tc := range []struct {
		base, exp int64
		want      string
	}{{2, 3, "8"}, {2, -3, "0.125"}, {-3, 5, "-243"}} {
		z := ContextUnlimited.Pow(new(Big), New(tc.base, 0), New(tc.exp, 0))
		if z.String() != tc.want || z.Context.Conditions != 0 {
			t.Errorf("%d ** %d = %s (%v), want %s", tc.base, tc.exp, z, z.Context.Conditions, tc.want)
		}
	}
}

func TestIntegerPowerDirectedRange(t *testing.T) {
	// A finite nonzero base raised to a finite integer power can reach
	// infinity or zero only through the working context's range limits.
	for _, tc := range []struct {
		x, y  string
		mode  RoundingMode
		coeff int64
		scale int
		flags Condition
	}{
		{"100", "1000000000000000001", ToZero, 999, 2 - MaxScale, Overflow},
		{"-100", "1000000000000000001", ToPositiveInf, -999, 2 - MaxScale, Overflow},
		{"0.01", "1000000000000000001", AwayFromZero, 1, MaxScale + 2, Subnormal | Underflow},
		{"-0.01", "1000000000000000001", ToNegativeInf, -1, MaxScale + 2, Subnormal | Underflow},
	} {
		c := Context{Precision: 3, RoundingMode: tc.mode}
		x, _ := new(Big).SetString(tc.x)
		y, _ := new(Big).SetString(tc.y)
		z := c.Pow(y, x, y)
		if z.Cmp(New(tc.coeff, tc.scale)) != 0 || z.Scale() != tc.scale || z.Context.Conditions != tc.flags|Inexact|Rounded {
			t.Errorf("%s ** %s = %s (%v), want %s (%v)", tc.x, tc.y, z, z.Context.Conditions, New(tc.coeff, tc.scale), tc.flags|Inexact|Rounded)
		}
	}
}
