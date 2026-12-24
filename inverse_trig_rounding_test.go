package decimal

import "testing"

// The angles lie next to a representable value or a midpoint, or need far
// more exponent range than the context allows for the result.
func TestInverseTrigRounding(t *testing.T) {
	const (
		inexact = Inexact | Rounded
		under   = inexact | Subnormal | Underflow
	)
	for _, tc := range []struct {
		name, y, x string
		prec, e    int
		mode       RoundingMode
		want       string
		flags      Condition
	}{
		// asin(x) is just above x and atan(x) just below it.
		{"Asin", "1E-56", "", 3, 0, ToNearestEven, "1.00E-56", inexact},
		{"Asin", "1E-56", "", 3, 0, ToPositiveInf, "1.01E-56", inexact},
		{"Asin", "-1E-56", "", 3, 0, ToPositiveInf, "-1.00E-56", inexact},
		{"Asin", "8.55E-47", "", 2, 0, ToNearestTowardZero, "8.6E-47", inexact},
		{"Atan", "5E-52", "", 2, 0, ToZero, "4.9E-52", inexact},
		{"Atan", "-5E-52", "", 2, 0, ToNegativeInf, "-5.0E-52", inexact},
		{"Atan", "1.55E-34", "", 2, 0, ToNearestEven, "1.5E-34", inexact},
		{"Atan", "8E-7", "", 3, 0, ToZero, "7.99E-7", inexact},
		{"Atan", "1E-999999999", "", 3, 0, ToNearestEven, "1.00E-999999999", inexact},

		{"Asin", "1", "", 7, 0, ToZero, "1.570796", inexact},
		{"Acos", "-1", "", 7, 0, ToPositiveInf, "3.141593", inexact},
		{"Atan", "-Infinity", "", 7, 0, ToNegativeInf, "-1.570797", inexact},

		// The exponent limits apply only to the final angle.
		{"Atan", "-6E+2", "", 7, 20, ToNearestEven, "-1.569130", inexact},
		{"Atan", "58", "", 7, 20, ToNearestEven, "1.553557", inexact},
		{"Asin", "2E-23", "", 7, 20, ToNearestEven, "2.000E-23", under},
		{"Atan", "4E-25", "", 3, 20, ToNearestEven, "0E-22", under | Clamped},
		{"Atan2", "5E+2", "54", 3, 20, ToNearestEven, "1.46", inexact},
		{"Atan2", "8E-23", "8", 7, 20, ToNearestEven, "1.000E-23", under},
		{"Atan2", "3E-29", "9.99E+9", 7, 20, ToZero, "0E-26", under | Clamped},
		{"Atan2", "-45E-21", "75E+6", 7, 20, ToNegativeInf, "-1E-26", under},

		{"Atan2", "2E-8", "1", 7, 0, ToZero, "1.999999E-8", inexact},
		{"Atan2", "2.75E-53", "1", 2, 0, ToNearestAway, "2.7E-53", inexact},
		{"Atan2", "0.109", "1E+5", 7, 0, ToNegativeInf, "0.000001089999", inexact},
		{"Atan2", "1", "3E+60", 5, 0, ToPositiveInf, "3.3334E-61", inexact},
		{"Atan2", "1", "3E+60", 5, 0, ToZero, "3.3333E-61", inexact},
		// The gap between the exponents exceeds the precision, but not
		// the number of digits in the operands.
		{"Atan2", "579951773079236484366E-39", "2765133155265289357018240856282E-4", 34, 0, ToNearestEven,
			"2.097373762905082922370869407955785E-45", inexact},
		{"Atan2", "1E-60", "-1", 5, 0, ToPositiveInf, "3.1416", inexact},
		{"Atan2", "-1E-60", "-1", 5, 0, ToPositiveInf, "-3.1415", inexact},
		{"Atan2", "1E+300000000", "-1E-300000000", 5, 0, ToNearestEven, "1.5708", inexact},
	} {
		c := Context{Precision: tc.prec, RoundingMode: tc.mode, MinScale: -tc.e, MaxScale: tc.e}
		if tc.e == 0 && MaxScale < 999999999 && tc.y == "1E-999999999" {
			continue
		}
		for alias := 0; alias < 3; alias++ {
			y, _ := new(Big).SetString(tc.y)
			x, _ := new(Big).SetString(tc.x)
			if tc.x == "" && alias == 2 {
				continue
			}
			z := []*Big{new(Big), y, x}[alias]
			switch tc.name {
			case "Asin":
				c.Asin(z, y)
			case "Acos":
				c.Acos(z, y)
			case "Atan":
				c.Atan(z, y)
			case "Atan2":
				c.Atan2(z, y, x)
			}
			if z.String() != tc.want || z.Context.Conditions != tc.flags {
				t.Errorf("%s(%s, %s), precision %d %s, alias %d = %s (%v), want %s (%v)",
					tc.name, tc.y, tc.x, tc.prec, tc.mode, alias, z, z.Context.Conditions, tc.want, tc.flags)
			}
		}
	}

	for _, op := range []func(z, x *Big) *Big{ContextUnlimited.Asin, ContextUnlimited.Acos, ContextUnlimited.Atan} {
		if z := op(new(Big), New(5, 1)); !z.IsNaN(+1) || z.Context.Conditions&InsufficientStorage == 0 {
			t.Errorf("unlimited angle = %s (%v), want NaN", z, z.Context.Conditions)
		}
	}
}
