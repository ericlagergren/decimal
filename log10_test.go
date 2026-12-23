package decimal

import "testing"

func TestLog10LargeCoefficient(t *testing.T) {
	for _, tc := range []struct {
		x, want string
		flags   Condition
	}{
		// The low word of 2^64 + 10 alone looks like a power of ten.
		{"18446744073709551626", "19.26591972249480", Inexact | Rounded},
		{"1844674407370955162600", "21.26591972249480", Inexact | Rounded},
		{"18446744073709551626e-19", "0.2659197224947965", Inexact | Rounded},
		{"100000000000000000000", "20", 0},
	} {
		x, _ := new(Big).SetString(tc.x)
		z := Context64.Log10(new(Big), x)
		if z.String() != tc.want || z.Context.Conditions != tc.flags {
			t.Errorf("Log10(%s) = %s (%s), want %s (%s)", tc.x, z, z.Context.Conditions, tc.want, tc.flags)
		}
	}
}
