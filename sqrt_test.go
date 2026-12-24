package decimal

import "testing"

func TestSqrtRounding(t *testing.T) {
	const rounded = Inexact | Rounded
	for _, tc := range []struct {
		prec    int
		x, want string
		flags   Condition
	}{
		{5, "9.9999E+99", "9.9999E+49", rounded},
		{3, "7", "2.65", rounded},
		{2, "1.5625", "1.2", rounded},
		{2, "1.56250000000000000000000001", "1.3", rounded},
		{2, "1.8225", "1.4", rounded},
		{2, "1.82249999999999999999999", "1.3", rounded},
		{3, "99.999", "10.0", rounded},
		{3, "1.00", "1.0", 0},
		{3, "4.0", "2.0", 0},
		{3, "1.000000", "1.00", Rounded},
		{3, "-0.000", "-0.00", 0},
		{3, "-1", "NaN", InvalidOperation},
	} {
		for _, mode := range []RoundingMode{ToNearestEven, ToZero, AwayFromZero} {
			c := Context{Precision: tc.prec, RoundingMode: mode}
			x, ok := new(Big).SetString(tc.x)
			if !ok {
				t.Fatal(tc.x)
			}
			x.Context.Conditions = Clamped
			z := c.Sqrt(x, x)
			if z.String() != tc.want || z.Context.Conditions != tc.flags|Clamped {
				t.Errorf("%s: sqrt(%s) = %s (%s), want %s (%s)", mode, tc.x, z, z.Context.Conditions, tc.want, tc.flags|Clamped)
			}
		}
	}
}

func TestSqrtExponentLimits(t *testing.T) {
	const tiny = Underflow | Subnormal | Rounded | Inexact
	c := Context{Precision: 3, MinScale: -2, MaxScale: 2, RoundingMode: ToZero}
	for _, tc := range []struct {
		x, want string
		flags   Condition
	}{
		{"1E-8", "0.0001", Subnormal},
		{"1.00E-8", "0.0001", Subnormal | Rounded},
		{"1E-9", "0.0000", tiny | Clamped},
		{"1E-10000", "0.0000", tiny | Clamped},
		{"9.99999E-5", "0.0100", tiny},
		{"0E-10", "0.0000", Clamped},
		{"0E+6", "0E+2", Clamped},
		{"9.99999E+5", "Infinity", Overflow | Inexact | Rounded},
	} {
		x, ok := new(Big).SetString(tc.x)
		if !ok {
			t.Fatal(tc.x)
		}
		z := c.Sqrt(new(Big), x)
		if z.String() != tc.want || z.Context.Conditions != tc.flags {
			t.Errorf("sqrt(%s) = %s (%s), want %s (%s)", tc.x, z, z.Context.Conditions, tc.want, tc.flags)
		}
	}
}

func TestSqrtUnlimited(t *testing.T) {
	z := ContextUnlimited.Sqrt(new(Big), New(400, 2))
	if z.String() != "2.0" || z.Context.Conditions != 0 {
		t.Errorf("sqrt(4.00) = %s (%s), want 2.0", z, z.Context.Conditions)
	}
	ContextUnlimited.Sqrt(z, New(2, 0))
	if !z.IsNaN(0) || z.Context.Conditions != InvalidOperation|InvalidContext|InsufficientStorage {
		t.Errorf("sqrt(2) = %s (%s), want non-terminating result error", z, z.Context.Conditions)
	}
}
