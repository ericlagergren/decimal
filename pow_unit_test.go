package decimal

import "testing"

func TestPowUnitInteger(t *testing.T) {
	for _, tc := range []struct {
		base, exponent, want string
		flags                Condition
	}{
		{"1", "1.1E+999999", "1", 0},
		{"-1", "-1.1E+999999", "1", 0},
		{"-1", "-3.00", "-1", 0},
		{"-1", "18446744073709551617", "-1", 0},
		{"-1", "18446744073709551618", "1", 0},
		{"1.0", "3", "1.000", 0},
		{"-1.0", "3", "-1.000", 0},
		{"1", "0.5", "1.000", Inexact | Rounded},
	} {
		for dst := 0; dst < 3; dst++ {
			x, _ := new(Big).SetString(tc.base)
			y, _ := new(Big).SetString(tc.exponent)
			z := []*Big{new(Big), x, y}[dst]
			z.Context.Conditions = Clamped
			Context{Precision: 4}.Pow(z, x, y)
			if z.String() != tc.want || z.Context.Conditions != tc.flags|Clamped {
				t.Errorf("%s ** %s (dst %d): got %s (%v), want %s (%v)", tc.base, tc.exponent, dst, z, z.Context.Conditions, tc.want, tc.flags|Clamped)
			}
		}
	}
}

func BenchmarkPowUnitInteger(b *testing.B) {
	x, y := New(-1, 0), New(11, -999998)
	var z Big
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		Context{Precision: 9}.Pow(&z, x, y)
	}
}
