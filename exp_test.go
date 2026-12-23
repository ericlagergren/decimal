package decimal

import "testing"

func TestExpDefaultPrecision(t *testing.T) {
	for _, s := range []string{"0.5", "-0.5", "2", "1E-20"} {
		x, _ := new(Big).SetString(s)
		want := (Context{Precision: DefaultPrecision}).Exp(new(Big), x)
		got := (Context{}).Exp(x, x)
		if !equal(got, want) {
			t.Errorf("Exp(%s) = %s (%s), want %s (%s)", s, got, got.Context.Conditions, want, want.Context.Conditions)
		}
	}
}

func TestEGuardDigits(t *testing.T) {
	c := Context{Precision: constPrec + 1}
	z := c.E(new(Big))
	if z.Precision() != c.Precision || z.Context.Conditions != Inexact|Rounded {
		t.Errorf("E returned %d digits (%s), want %d digits (inexact, rounded)", z.Precision(), z.Context.Conditions, c.Precision)
	}
}

func TestExpNearHalfway(t *testing.T) {
	// exp(0.001) = 1.0010005001667... . At ten working digits the
	// result appears to be exactly halfway when rounded to seven.
	c := Context{Precision: 7}
	got := c.Exp(new(Big), New(1, 3))
	if got.String() != "1.001001" || got.Context.Conditions != Rounded|Inexact {
		t.Errorf("Exp(0.001) = %s (%s), want 1.001001 (inexact, rounded)", got, got.Context.Conditions)
	}
}

func TestExpJustBelowOne(t *testing.T) {
	c := Context{Precision: 7}
	for _, tc := range []struct {
		n    int64
		want string
	}{{-9, "0.9999999"}, {-5, "1.000000"}, {9, "1.000000"}} {
		x := New(tc.n, 8)
		if got := c.Exp(x, x); got.String() != tc.want {
			t.Errorf("Exp(%dE-8) = %s, want %s", tc.n, got, tc.want)
		}
	}
}
