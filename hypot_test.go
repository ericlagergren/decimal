package decimal

import "testing"

func TestHypotRange(t *testing.T) {
	narrow := Context{Precision: 3, MinScale: -2, MaxScale: 2}
	for _, tt := range []struct {
		ctx        Context
		p, q, want string
		flags      Condition
	}{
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
