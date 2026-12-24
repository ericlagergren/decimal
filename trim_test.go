package decimal

import "testing"

func TestTrim(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"-120.00", "-120"},
		{"1000", "1000"},
		{"1.1000E+3", "1100"},
		{"1.10E+3", "1.1E+3"},
		{"-0E+3", "-0"},
		{"0.0000", "0"},
		{"-sNaN123", "-sNaN123"},
		{"-Inf", "-Infinity"},
		{"1234567890123456789012.34000000000000", "1234567890123456789012.34"},
		{"-120.000000000000000000000000000000", "-120"},
	} {
		z, _ := new(Big).SetString(tc.in)
		z.Context.Precision = 1
		z.Context.Conditions = Inexact
		for i := 0; i < 2; i++ {
			if z.Trim() != z || z.String() != tc.want || z.Context.Conditions != Inexact {
				t.Fatalf("trim %s = %s (%v), want %s", tc.in, z, z.Context.Conditions, tc.want)
			}
		}
	}
	c := Context{Precision: 4, MaxScale: 5, Clamp: true}
	z := New(1000, -1)
	if c.Trim(z).String() != "1.00E+4" || z.Context.Conditions != 0 {
		t.Errorf("trim past clamp boundary: %s (%v)", z, z.Context.Conditions)
	}
}
