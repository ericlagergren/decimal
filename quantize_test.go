package decimal

import "testing"

func TestQuantizeFixedExponent(t *testing.T) {
	const inexact = Rounded | Inexact
	for _, tc := range []struct {
		input string
		scale int
		mode  RoundingMode
		want  string
		flags Condition
	}{
		{"9.99", 1, ToNearestEven, "10.0", inexact},
		{"-9.95", 1, ToNearestEven, "-10.0", inexact},
		{"9.95", 1, ToNearestTowardZero, "9.9", inexact},
		{"9.999999999999999999999999", 1, ToNearestEven, "10.0", inexact},
		{"0.00999", 4, ToNearestEven, "0.0100", inexact},
		{"0.00010", 4, ToNearestEven, "0.0001", Rounded | Subnormal},
		{"0.00005", 4, ToNearestEven, "0.0000", inexact},
		{"0.000051", 4, ToNearestEven, "0.0001", inexact | Subnormal},
		{"-1e-40", 4, ToNegativeInf, "-0.0001", inexact | Subnormal},
		{"0.001", 3, ToNearestEven, "0.001", Subnormal},
		{"0.001", 4, ToNearestEven, "0.0010", Subnormal},
		{"0", 4, ToNearestEven, "0.0000", 0},
		{"-0", 1, ToNearestEven, "-0.0", 0},
		{"1.2", 2, ToNearestEven, "1.20", 0},
		{"999", -1, ToZero, "9.9E+2", inexact},
	} {
		c := Context{Precision: 3, MinScale: -2, MaxScale: 2, RoundingMode: tc.mode}
		z, ok := new(Big).SetString(tc.input)
		if !ok || !z.IsFinite() {
			t.Fatal(tc.input)
		}
		c.Quantize(z, tc.scale)
		if z.String() != tc.want || z.Scale() != tc.scale || z.Context.Conditions != tc.flags {
			t.Errorf("Quantize(%s, %d) = %s (%s), want %s (%s)", tc.input, tc.scale, z, z.Context.Conditions, tc.want, tc.flags)
		}
	}
}

func TestQuantizeInvalidCarry(t *testing.T) {
	for _, tc := range []struct {
		input            string
		scale, precision int
	}{
		{"99.99", 1, 3}, // Carry exceeds precision.
		{"99.9999999999999999999999", 1, 3},
		{"999.9", 0, 5}, // Carry exceeds Emax.
		{"1E+3", 0, 5},  // Already exceeds Emax.
	} {
		c := Context{Precision: tc.precision, MinScale: -2, MaxScale: 2}
		z, ok := new(Big).SetString(tc.input)
		if !ok || !z.IsFinite() {
			t.Fatal(tc.input)
		}
		z.Context.Conditions = Clamped
		c.Quantize(z, tc.scale)
		if !z.IsNaN(1) || z.Context.Conditions != Clamped|InvalidOperation {
			t.Errorf("Quantize(%s, %d) = %s (%s), want quiet NaN (%s)", tc.input, tc.scale, z, z.Context.Conditions, Clamped|InvalidOperation)
		}
	}
}
