package decimal

import "testing"

func TestOverflowRounding(t *testing.T) {
	const flags = Overflow | Inexact | Rounded
	for _, tc := range []struct {
		mode               RoundingMode
		positive, negative string
	}{
		{ToNearestEven, "Infinity", "-Infinity"},
		{ToNearestAway, "Infinity", "-Infinity"},
		{ToNearestTowardZero, "Infinity", "-Infinity"},
		{AwayFromZero, "Infinity", "-Infinity"},
		{ToZero, "999", "-999"},
		{Round05Up, "999", "-999"},
		{ToPositiveInf, "Infinity", "-999"},
		{ToNegativeInf, "999", "-Infinity"},
	} {
		c := Context{Precision: 3, MaxScale: 2, MinScale: -2, RoundingMode: tc.mode}
		for _, x := range []int64{100, -100} {
			want := tc.positive
			if x < 0 {
				want = tc.negative
			}
			z := c.Mul(new(Big), New(x, 0), New(10, 0))
			if z.String() != want || z.Context.Conditions != flags {
				t.Errorf("%s: %d * 10 = %s (%s), want %s (%s)", tc.mode, x, z, z.Context.Conditions, want, flags)
			}
		}
	}
	c := Context{Precision: 3, MaxScale: 2, MinScale: -2}
	z := c.Add(new(Big), New(999, 0), New(5, 1))
	if !z.IsInf(1) || z.Context.Conditions != flags {
		t.Errorf("999 + 0.5 = %s (%s), want Infinity (%s)", z, z.Context.Conditions, flags)
	}
	c = Context128
	c.RoundingMode = ToZero
	z = c.Mul(new(Big), New(-1, -6144), New(10, 0))
	if got, want := z.String(), "-9.999999999999999999999999999999999E+6144"; got != want || z.Context.Conditions != flags {
		t.Errorf("Context128 overflow = %s (%s), want %s (%s)", got, z.Context.Conditions, want, flags)
	}
}

func TestSubnormalRounding(t *testing.T) {
	const tiny = Underflow | Subnormal | Inexact | Rounded
	for _, tc := range []struct {
		mode        RoundingMode
		input, want string
		flags       Condition
	}{
		{ToNearestEven, "0.00001", "0.0000", tiny | Clamped},
		{ToNearestEven, "-0.00005", "-0.0000", tiny | Clamped},
		{ToNearestAway, "-0.00005", "-0.0001", tiny},
		{ToNearestTowardZero, "0.00005", "0.0000", tiny | Clamped},
		{ToNearestEven, "0.00005000000000000000000001", "0.0001", tiny},
		{ToNegativeInf, "-1E-10000", "-0.0001", tiny},
		{ToPositiveInf, "-1E-10000", "-0.0000", tiny | Clamped},
		{ToZero, "0.00009", "0.0000", tiny | Clamped},
		{Round05Up, "-1E-10000", "-0.0001", tiny},
		{Round05Up, "0.00059", "0.0006", tiny},
		{AwayFromZero, "1E-10000", "0.0001", tiny},
		{ToNearestEven, "0.00995", "0.0100", tiny},
		{ToNearestEven, "0.000250001", "0.0003", tiny},
		{ToNearestEven, "0.00010", "0.0001", Subnormal | Rounded},
		{ToNearestEven, "0.0001", "0.0001", Subnormal},
		{ToNearestEven, "-0.00000", "-0.0000", Clamped},
	} {
		c := Context{Precision: 3, MaxScale: 2, MinScale: -2, RoundingMode: tc.mode}
		z, ok := new(Big).SetString(tc.input)
		if !ok || !z.IsFinite() {
			t.Fatal(tc.input)
		}
		c.Round(z)
		if z.String() != tc.want || z.Context.Conditions != tc.flags {
			t.Errorf("%s: %s rounded to %s (%s), want %s (%s)", tc.mode, tc.input, z, z.Context.Conditions, tc.want, tc.flags)
		}
	}
	// An earlier inexact result must not cause underflow on an exact shift.
	z := new(Big)
	z.Context.Conditions = Inexact
	Context32.Mul(z, New(10, 95), New(1, 7))
	if got, want := z.Context.Conditions, Inexact|Subnormal|Rounded; got != want {
		t.Errorf("exact subnormal with prior Inexact: got %s, want %s", got, want)
	}
}
