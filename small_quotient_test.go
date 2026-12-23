package decimal

import "testing"

func TestQuoRemSmallDividend(t *testing.T) {
	// Use a bounded exponent gap beyond the power cache. The quotient is
	// zero and the dividend already has the preferred remainder exponent.
	c := Context{Precision: 34}
	for _, tc := range []struct{ x, y, q string }{
		{"-1.250", "3E+100000", "-0"},
		{"-123456789012345678901234.00", "-1E+100000", "0"},
		{"0.25", "-123456789012345678901E+100000", "-0"},
	} {
		for i := 0; i < 3; i++ {
			x, _ := new(Big).SetString(tc.x)
			y, _ := new(Big).SetString(tc.y)
			q, r := New(1, 5), New(2, 3)
			switch i {
			case 1:
				q, r = x, y
			case 2:
				q, r = y, x
			}
			c.QuoRem(q, x, y, r)
			if q.String() != tc.q || r.String() != tc.x || q.Context.Conditions != 0 || r.Context.Conditions != 0 {
				t.Errorf("QuoRem(%s, %s) alias %d = %s (%v), %s (%v)", tc.x, tc.y, i, q, q.Context.Conditions, r, r.Context.Conditions)
			}
		}
	}
}

func TestQuoIntSmallDividend(t *testing.T) {
	x, y := New(-125, 2), New(3, -100000)
	q := new(Big).QuoInt(x, y)
	if q.String() != "-0" || q.Context.Conditions != 0 {
		t.Fatalf("QuoInt = %s (%v)", q, q.Context.Conditions)
	}
	if cap(q.unscaled.Bits()) != 0 {
		t.Error("QuoInt expanded the divisor for a zero quotient")
	}
	if r := new(Big).Rem(x, y); r.String() != "-1.25" || r.Context.Conditions != 0 {
		t.Errorf("Rem = %s (%v)", r, r.Context.Conditions)
	}
}
