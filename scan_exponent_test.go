package decimal

import (
	"strings"
	"testing"
)

// These exponents do not fit in an int, some of them not even in a uint64.
var hugeExponents = []string{
	"9223372036854775809", "83657148576972036718", "18446744073709551616",
	"99999999999999999999999999", "0001" + strings.Repeat("0", 400),
}

func TestContextSetStringHugeExponent(t *testing.T) {
	const (
		over  = Overflow | Inexact | Rounded
		under = Underflow | Subnormal | Inexact | Rounded
	)
	for _, e := range hugeExponents {
		for _, tc := range []struct {
			in    string
			mode  RoundingMode
			want  string
			flags Condition
		}{
			{"7e+" + e, ToNearestEven, "Infinity", over},
			{"-7.25e" + e, ToNearestEven, "-Infinity", over},
			{"7e" + e, ToZero, "9.99E+96", over},
			{"-7e" + e, ToPositiveInf, "-9.99E+96", over},
			{"-7e" + e, ToNegativeInf, "-Infinity", over},
			{"7e-" + e, ToNearestEven, "0E-97", under | Clamped},
			{"7e-" + e, ToPositiveInf, "1E-97", under},
			{"-7e-" + e, AwayFromZero, "-1E-97", under},
			{"0e" + e, ToNearestEven, "0E+96", Clamped},
			{"-0.00e" + e, ToPositiveInf, "-0E+96", Clamped},
			{"0e-" + e, ToPositiveInf, "0E-97", Clamped},
			{"-000.0e-" + e, ToNegativeInf, "-0E-97", Clamped},
			{"1e" + e + "x", ToNearestEven, "NaN", ConversionSyntax},
			{"1e-" + e + ".", ToNearestEven, "NaN", ConversionSyntax},
			{"0e" + e + "-1", ToNearestEven, "NaN", ConversionSyntax},
		} {
			c := Context{Precision: 3, MinScale: -95, MaxScale: 96, RoundingMode: tc.mode}
			z := new(Big)
			z.Context.Conditions = DivisionByZero // sticky
			if _, ok := c.SetString(z, tc.in); !ok || z.String() != tc.want || z.Context.Conditions != tc.flags|DivisionByZero {
				t.Errorf("SetString(%.40q), %s = %s (%v), want %s (%v)", tc.in, tc.mode, z, z.Context.Conditions, tc.want, tc.flags)
			}
		}
	}
}

func TestBigSetStringHugeExponent(t *testing.T) {
	for _, e := range hugeExponents {
		for _, tc := range []struct {
			in    string
			ok    func(x *Big) bool
			flags Condition
		}{
			{"7e" + e, func(x *Big) bool { return x.IsInf(+1) }, Overflow | Inexact | Rounded},
			{"-7e-" + e, func(x *Big) bool { return x.Sign() == 0 && x.Signbit() }, Underflow | Subnormal | Inexact | Rounded},
			{"-0e" + e, func(x *Big) bool { return x.Sign() == 0 && x.Signbit() && x.Scale() == -MaxScale }, Clamped},
			{"0e-" + e, func(x *Big) bool { return x.Sign() == 0 && !x.Signbit() && x.Scale() == MaxScale }, Clamped},
			{"7e" + e + "?", func(x *Big) bool { return x.IsNaN(+1) }, ConversionSyntax},
		} {
			if x, ok := new(Big).SetString(tc.in); !ok || !tc.ok(x) || x.Context.Conditions != tc.flags {
				t.Errorf("SetString(%.40q) = %s (%v), want conditions %v", tc.in, x, x.Context.Conditions, tc.flags)
			}
		}
	}
	// An infinity in the input is exact.
	if z, _ := Context64.SetString(new(Big), "-Inf"); !z.IsInf(-1) || z.Context.Conditions != 0 {
		t.Errorf("-Inf = %s (%v)", z, z.Context.Conditions)
	}
}
