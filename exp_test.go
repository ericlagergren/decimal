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
