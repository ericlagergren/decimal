package decimal

import "testing"

func TestQuotientExponent(t *testing.T) {
	const tiny = Subnormal | Underflow | Inexact | Rounded
	c := Context{Precision: 3, MaxScale: 2, MinScale: -2}
	for _, tc := range []struct {
		ctx        Context
		x, y, want string
		flags      Condition
	}{
		{Context32, "1E+96", "0.1", "Infinity", Overflow | Inexact | Rounded},
		{Context32, "2.40", "1", "2.40", 0},
		{Context32, "2.40", "1.0", "2.4", 0},
		{Context128, "120000000000000000000.00", "1", "120000000000000000000.00", 0},
		{Context128, "120000000000000000000.00", "30000000000000000000", "4.00", 0},
		{Context{Precision: 3}, "1000", "1", "1.00E+3", Rounded},
		{c, "2.400", "1", "2.40", Rounded},
		{c, "999.9", "1", "Infinity", Overflow | Inexact | Rounded},
		{c, "0.000100", "1", "0.0001", Subnormal | Rounded},
		{c, "0.000100", "1.00", "0.0001", Subnormal},
		{c, "0.00025001", "1", "0.0003", tiny},
		{c, "0.000500000000000000000001", "2", "0.0003", tiny},
		{c, "0.001", "1.01", "0.0010", tiny},
		{c, "0.00995001", "1", "0.0100", tiny},
		{c, "-0.0001", "2", "-0.0000", tiny | Clamped},
		{c, "1E-10000", "3", "0.0000", tiny | Clamped},
		{Context{Precision: 3, MinScale: -2, RoundingMode: ToNegativeInf}, "-1E-10000", "3", "-0.0001", tiny},
	} {
		for i := 0; i < 3; i++ {
			x, ok := new(Big).SetString(tc.x)
			if !ok {
				t.Fatal(tc.x)
			}
			y, ok := new(Big).SetString(tc.y)
			if !ok {
				t.Fatal(tc.y)
			}
			z := []*Big{new(Big), x, y}[i]
			tc.ctx.Quo(z, x, y)
			if z.String() != tc.want || z.Context.Conditions != tc.flags {
				t.Errorf("%s / %s (dest %d) = %s (%s), want %s (%s)", tc.x, tc.y, i, z, z.Context.Conditions, tc.want, tc.flags)
			}
		}
	}
}

func TestQuoIntOverflow(t *testing.T) {
	c := Context{Precision: 4, MaxScale: 2}
	z := c.QuoInt(new(Big), New(-1000, 0), New(1, 0))
	if !z.IsInf(-1) || z.Context.Conditions != Overflow|Rounded|Inexact {
		t.Errorf("QuoInt(-1000, 1) = %s (%s), want -Infinity with overflow", z, z.Context.Conditions)
	}
}

// Unlimited precision requires an exact quotient, even when a bounded
// context could round the result to zero without performing the division.
func TestQuoUnlimitedTiny(t *testing.T) {
	c := Context{Precision: UnlimitedPrecision, MinScale: -2}
	const flags = InvalidOperation | InvalidContext | InsufficientStorage | Inexact | Rounded
	for _, mode := range []OperatingMode{GDA, GDAWithDiagnostics} {
		ctx := c
		ctx.OperatingMode = mode
		var want Payload
		if mode == GDAWithDiagnostics {
			want = quotermexp
		}
		for _, scale := range []int{-2, -3, -MaxScale} {
			for i := 0; i < 3; i++ {
				x, y := New(1, MaxScale), New(3, scale)
				z := []*Big{new(Big), x, y}[i]
				ctx.Quo(z, x, y)
				if !z.IsNaN(+1) || z.Signbit() || z.Payload() != want || z.Context.Conditions != flags {
					t.Errorf("scale %d, dest %d: got %s (%s), want NaN (%s)", scale, i, z, z.Context.Conditions, flags)
				}
			}
		}
	}

	// At Etiny, an exact result is still representable.
	z := c.Quo(new(Big), New(3, MaxScale), New(3, -2))
	if z.Cmp(New(1, MaxScale+2)) != 0 || z.Context.Conditions != Subnormal {
		t.Errorf("exact quotient at Etiny = %s (%s)", z, z.Context.Conditions)
	}
}
