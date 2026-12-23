package decimal

import "testing"

func TestRoundToIntegralValue(t *testing.T) {
	c := Context{Precision: 2, RoundingMode: ToNearestEven, MinScale: -2, MaxScale: 2}
	for _, tc := range []struct {
		input, want string
		flags       Condition
	}{
		{"-0.5", "-0", 0},
		{"0.00", "0", 0},
		{"1.5", "2", 0},
		{"2.5", "2", 0},
		{"12345.00", "12345", 0},
		{"999999999999999999999.9", "1000000000000000000000", 0},
		{"-0E+8", "-0E+8", 0},
		{"1.2E+9", "1.2E+9", 0},
		{"-Inf", "-Infinity", 0},
		{"-NaN12", "-NaN12", 0},
		{"-sNaN12", "-NaN12", InvalidOperation},
	} {
		for _, old := range []Condition{0, Inexact, Rounded, Clamped | Inexact | Rounded} {
			dst := Context{Precision: 5, RoundingMode: ToZero, Conditions: old, Traps: Rounded | Inexact}
			z, _ := WithContext(dst).SetString(tc.input)
			got := c.RoundToIntegralValue(z)
			dst.Conditions |= tc.flags
			if got != z || z.String() != tc.want || z.Context != dst {
				t.Errorf("input %s old %v: got %v (%+v), want %s (%+v)", tc.input, old, got, z.Context, tc.want, dst)
			}
		}
	}
}

func TestRoundToIntegralValueMode(t *testing.T) {
	z, _ := new(Big).SetString("-0.0001")
	z.Context.RoundingMode = ToNegativeInf
	if z.RoundToIntegralValue() != z || z.String() != "-1" || z.Context.Conditions != 0 {
		t.Errorf("floor = %v (%v)", z, z.Context.Conditions)
	}

	z.SetMantScale(15, 1)
	z.Context.Precision = -1
	if z.RoundToIntegralValue() != z || !z.IsNaN(1) || z.Context.Conditions != InvalidContext {
		t.Errorf("invalid context: %v (%v)", z, z.Context.Conditions)
	}
}
