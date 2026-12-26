package decimal

import "testing"

func TestHypotRange(t *testing.T) {
	narrow := Context{Precision: 3, MinScale: -2, MaxScale: 2}
	up, ceiling, down := narrow, narrow, narrow
	up.RoundingMode = AwayFromZero
	ceiling.RoundingMode = ToPositiveInf
	down.RoundingMode = ToZero
	const rounded = Inexact | Rounded
	const tiny = Subnormal | Underflow | rounded
	for _, tt := range []struct {
		ctx        Context
		p, q, want string
		flags      Condition
	}{
		{narrow, "999", "32", "Infinity", Overflow | rounded},
		{narrow, "-999.5", "0", "Infinity", Overflow | rounded},
		{narrow, "999.5", "1e-50", "Infinity", Overflow | rounded},
		{down, "900", "900", "999", Overflow | rounded},
		{up, "3", "0.001", "3.01", rounded},
		{ceiling, "-0.001", "3", "3.01", rounded},
		{up, "3", "4", "5", 0},
		{Context{Precision: 3, MaxScale: 1, Clamp: true}, "3", "4", "5.0", Clamped},
		{narrow, "0.603", "0.804", "1.00", rounded},
		{narrow, "0.603", "0.80400000000000000000001", "1.01", rounded},
		{narrow, "1.005", "1e-50", "1.01", rounded},
		{narrow, "0.00003", "0.00004", "0.0000", tiny | Clamped},
		{up, "0.00003", "0.00004", "0.0001", tiny},
		{narrow, "0.00006", "0.00008", "0.0001", Subnormal | Rounded},
		{up, "1e-10000", "1e-10000", "0.0001", tiny},
		{narrow, "30", "40", "50", 0},
		{narrow, "0.03", "-0.04", "0.05", 0},
		{narrow, "900", "900", "Infinity", Overflow | Inexact | Rounded},
		{Context32, "3e60", "4e60", "5E+60", 0},
		{Context32, "-4e-60", "3e-60", "5E-60", 0},
		{Context32, "0", "-4e96", "4E+96", 0},
		{Context32, "1e-96", "-4e96", "4.000000E+96", Inexact | Rounded},
		{Context32, "-Infinity", "4e96", "Infinity", 0},
		{Context{Precision: 3, RoundingMode: AwayFromZero}, "-3", "1e-50", "3.01", Inexact | Rounded},
		{Context32, "1e96", "1e96", "1.414214E+96", Rounded | Inexact},
	} {
		for _, alias := range []string{"none", "p", "q"} {
			p, _ := new(Big).SetString(tt.p)
			q, _ := new(Big).SetString(tt.q)
			z := new(Big)
			switch alias {
			case "p":
				z = p
			case "q":
				z = q
			}
			tt.ctx.Hypot(z, p, q)
			if z.String() != tt.want || z.Context.Conditions != tt.flags {
				t.Errorf("Hypot(%s, %s) alias %s = %s (%s), want %s (%s)", tt.p, tt.q, alias, z, z.Context.Conditions, tt.want, tt.flags)
			}
		}
	}
}

func TestHypotScaleLimit(t *testing.T) {
	for _, scale := range []int{MaxScale, MinScale} {
		z := (Context{}).Hypot(new(Big), New(3, scale), New(4, scale))
		if z.Cmp(New(5, scale)) != 0 || z.Context.Conditions != 0 {
			t.Errorf("scale %d, got %s (%s), want 5e%d (exact)", scale, z, z.Context.Conditions, -scale)
		}
	}
}

func TestHypotInvalidContext(t *testing.T) {
	z := (Context{Precision: -1}).Hypot(new(Big), New(3, 0), New(4, 0))
	if !z.IsNaN(1) || z.Context.Conditions != InvalidContext {
		t.Errorf("got %s (%s), want quiet NaN (invalid context)", z, z.Context.Conditions)
	}
	z.Context = Context{Precision: -1, Conditions: Clamped}
	Context32.Hypot(z, New(3, 0), New(4, 0))
	if z.String() != "5" || z.Context.Conditions != Clamped || z.Context.Precision != -1 {
		t.Errorf("got %s (%+v), want 5 with destination context preserved", z, z.Context)
	}
}

func TestHypotUnlimited(t *testing.T) {
	z := ContextUnlimited.Hypot(new(Big), New(30, 1), New(40, 1))
	if z.String() != "5.0" || z.Context.Conditions != 0 {
		t.Errorf("got %s (%s), want 5.0 (exact)", z, z.Context.Conditions)
	}
	// The smaller operand has only one digit but the exact root
	// depends on the low digits of the larger operand.
	ContextUnlimited.Hypot(z, New(49999999995, 6), New(1, 0))
	if z.String() != "50000.000005" || z.Context.Conditions != 0 {
		t.Errorf("got %s (%s), want 50000.000005 (exact)", z, z.Context.Conditions)
	}
	for _, q := range []*Big{New(1, 0), New(1, MaxScale)} {
		ContextUnlimited.Hypot(z, New(1, 0), q)
		if !z.IsNaN(1) || z.Context.Conditions != InvalidOperation|InvalidContext|InsufficientStorage {
			t.Errorf("got %s (%s), want non-terminating result error", z, z.Context.Conditions)
		}
	}
}
