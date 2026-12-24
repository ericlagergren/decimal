package decimal

import (
	"testing"
	"time"
)

type approxCase struct {
	name string
	x, y string
	prec int
	mode RoundingMode
	want string
}

func checkApprox(t *testing.T, cases []approxCase) {
	t.Helper()
	const flags = Inexact | Rounded
	for _, tc := range cases {
		c := Context{Precision: tc.prec, RoundingMode: tc.mode}
		if tc.name != "Pow" {
			c.OperatingMode = Go // honors directed modes for logarithms
		}
		for alias := 0; alias < 3; alias++ {
			x, _ := new(Big).SetString(tc.x)
			y, _ := new(Big).SetString(tc.y)
			z := []*Big{new(Big), x, y}[alias]
			switch tc.name {
			case "Log":
				c.Log(z, x)
			case "Log10":
				c.Log10(z, x)
			case "Pow":
				c.Pow(z, x, y)
			}
			if z.String() != tc.want || z.Context.Conditions != flags {
				t.Errorf("%s(%s, %s), precision %d %s = %s (%v), want %s (%v)",
					tc.name, tc.x, tc.y, tc.prec, tc.mode, z, z.Context.Conditions, tc.want, flags)
			}
		}
	}
}

// Every result lies within a tiny distance of a representable value or of
// a midpoint. The expected values follow from the leading series terms.
func TestLogPowNearBoundary(t *testing.T) {
	checkApprox(t, []approxCase{
		// ln(1+x) = x - x**2/2 + ...
		{"Log", "1.0000001", "0", 7, ToNearestEven, "1.000000E-7"},
		{"Log", "1.0000001", "0", 7, ToZero, "9.999999E-8"},
		{"Log", "1.000000000001", "0", 16, ToPositiveInf, "9.999999999995001E-13"},
		{"Log", "1.000000000000001", "0", 3, ToPositiveInf, "1.00E-15"},
		{"Log", "1.000000000000001", "0", 3, ToNegativeInf, "9.99E-16"},
		{"Log", "0.9999999999", "0", 3, ToPositiveInf, "-1.00E-10"},
		{"Log", "0.9999999999", "0", 3, ToNegativeInf, "-1.01E-10"},

		{"Log10", "1000000000000000001", "0", 3, ToNearestEven, "18.0"},
		{"Log10", "1000000000000000001", "0", 3, ToPositiveInf, "18.1"},
		{"Log10", "999999999999999999", "0", 3, ToNegativeInf, "17.9"},
		{"Log10", "0.001000000000000001", "0", 2, ToPositiveInf, "-2.9"},
		{"Log10", "0.001000000000000001", "0", 2, ToNegativeInf, "-3.0"},

		{"Pow", "1.000000000001", "3", 3, ToPositiveInf, "1.01"},
		{"Pow", "1.000000000001", "-3", 3, ToZero, "0.999"},
		{"Pow", "-0.999999999999", "5", 3, ToNegativeInf, "-1.00"},
		{"Pow", "-0.999999999999", "5", 3, ToPositiveInf, "-0.999"},
		{"Pow", "1.0500000000000000000000000000001", "1", 2, ToNearestEven, "1.1"},
		{"Pow", "7", "1e-999999999", 5, ToPositiveInf, "1.0001"},
		{"Pow", "7", "1e-999999999", 5, ToNearestEven, "1.0000"},
		{"Pow", "0.7", "1e-999999999", 5, ToZero, "0.99999"},
		{"Pow", "0.7", "-1e-999999999", 5, ToZero, "1.0000"},

		// Rational results of a nonintegral power still signal Inexact.
		{"Pow", "4", "1.5", 5, ToPositiveInf, "8.0000"},
		{"Pow", "32", "0.4", 5, ToZero, "4.0000"},
		{"Pow", "0.0081", "0.25", 5, ToPositiveInf, "0.30000"},
		{"Pow", "0.0081", "-0.75", 5, ToPositiveInf, "37.038"},
		{"Pow", "15.0625", "0.5", 5, ToPositiveInf, "3.8811"},
		{"Pow", "1E+100000000", "1E-8", 5, ToPositiveInf, "10.000"},
	})
}

func TestPowHugeInteger(t *testing.T) {
	const (
		over  = Overflow | Inexact | Rounded
		under = Underflow | Subnormal | Inexact | Rounded
	)
	done := make(chan bool)
	go func() {
		defer close(done)
		for _, tc := range []struct {
			x, y  string
			mode  RoundingMode
			want  string
			flags Condition
		}{
			{"2", "1E+200000000", ToNearestEven, "Infinity", over},
			{"-3", "1E+30", ToZero, "9.9999E+99", over},
			{"2", "-1E+200000000", ToNearestEven, "0E-103", under | Clamped},
			{"0.5", "1E+200000000", ToPositiveInf, "1E-103", under},
			{"0.9999999999", "1E+40", ToZero, "0E-103", under | Clamped},
			{"1.00", "1E+200000000", ToNearestEven, "1.0000", Rounded},
			{"-1.00", "-1E+200000000", ToNearestEven, "1", 0},
			{"-1.0", "100000000000000000001", ToNearestEven, "-1.0000", Rounded},
			// (1 + 1/n)**n approaches e.
			{"1.000000000000000000000000000001", "1E+30", ToNearestEven, "2.7183", Inexact | Rounded},
		} {
			c := Context{Precision: 5, MinScale: -99, MaxScale: 99, RoundingMode: tc.mode}
			x, _ := new(Big).SetString(tc.x)
			y, _ := new(Big).SetString(tc.y)
			if z := c.Pow(new(Big), x, y); z.String() != tc.want || z.Context.Conditions != tc.flags {
				t.Errorf("%s ** %s, %s = %s (%v), want %s (%v)", tc.x, tc.y, tc.mode, z, z.Context.Conditions, tc.want, tc.flags)
			}
		}
	}()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("a power with a huge exponent did not finish")
	}
}

func TestPowSubnormalInexact(t *testing.T) {
	// The digits retained at Etiny are all zeros. The power is inexact.
	c := Context{Precision: 20, MinScale: -20, MaxScale: 20}
	x, _ := new(Big).SetString("-999999999999999999999999999999999")
	z := c.Pow(new(Big), x, New(-1, 0))
	if want := Inexact | Rounded | Subnormal | Underflow; z.String() != "-1.000000E-33" || z.Context.Conditions != want {
		t.Errorf("got %s (%v), want -1.000000E-33 (%v)", z, z.Context.Conditions, want)
	}
}

func TestLogUnlimited(t *testing.T) {
	for _, op := range []func(z, x *Big) *Big{ContextUnlimited.Log, ContextUnlimited.Log10} {
		if z := op(new(Big), New(2, 0)); !z.IsNaN(+1) || z.Context.Conditions&InsufficientStorage == 0 {
			t.Errorf("unlimited logarithm of 2 = %s (%v)", z, z.Context.Conditions)
		}
		if z := op(new(Big), New(100, 2)); !z.IsFinite() || !z.isZero() || z.Context.Conditions != 0 {
			t.Errorf("unlimited logarithm of 1.00 = %s (%v)", z, z.Context.Conditions)
		}
	}
}

func TestExpClampFlag(t *testing.T) {
	c := Context{Precision: 34, MinScale: -34, MaxScale: 34, Clamp: true}
	if z := c.Exp(new(Big), New(-50, 0)); z.String() != "1.928749847963917783017342816527013E-22" || z.Context.Conditions != Inexact|Rounded {
		t.Errorf("exp(-50) = %s (%v), want no Clamped condition", z, z.Context.Conditions)
	}
}
