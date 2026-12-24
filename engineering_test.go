package decimal

import "testing"

func TestEngineeringString(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"-1.20", "-1.20"},
		{"1E-6", "0.000001"},
		{"7E-7", "700E-9"},
		{"123E-10", "12.3E-9"},
		{"-123E-12", "-123E-12"},
		{"7E+1", "70"},
		{"7E+2", "700"},
		{"7E+3", "7E+3"},
		{"0E+1", "0.00E+3"},
		{"0E+2", "0.0E+3"},
		{"-0E-7", "-0.0E-6"},
		{"0E-8", "0.00E-6"},
		{"-0E-9", "-0E-9"},
		{"1234567890123456789012E+2", "123.4567890123456789012E+21"},
		{"-sNaN42", "-sNaN42"},
		{"-Inf", "-Infinity"},
	} {
		x, _ := new(Big).SetString(tc.in)
		x.Context.Precision = 1
		x.Context.Conditions = Inexact
		before := x.String()
		got := x.EngineeringString()
		if got != tc.want || x.String() != before || x.Context.Conditions != Inexact {
			t.Errorf("%s: got %q, want %q, operand %s (%v)", tc.in, got, tc.want, x, x.Context.Conditions)
		}
		if x.IsFinite() {
			back, ok := new(Big).SetString(got)
			if !ok || x.Cmp(back) != 0 || x.Signbit() != back.Signbit() || x.Sign() == 0 && x.Scale() != back.Scale() {
				t.Errorf("round trip %s -> %q -> %s", x, got, back)
			}
		}
	}
	x := WithContext(Context{OperatingMode: Go}).SetMantScale(1, -4)
	if got := x.EngineeringString(); got != "10e+3" {
		t.Errorf("Go mode: got %q", got)
	}
}
