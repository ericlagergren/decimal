package dectest

import (
	"testing"

	. "github.com/ericlagergren/decimal"
)

func TestClampCoverage(t *testing.T) {
	// With precision 3 and Emax 5, Etop is 3. Etiny is -7.
	for _, tc := range []struct {
		x, y, want string
		flags      Condition
		check      bool
	}{
		{"1.0", "2", "3.0", 0, true},
		{"1.23", "0.004", "1.23", Inexact | Rounded, true},
		{"1E-7", "1E-7", "2E-7", Subnormal, true},
		{"1E+3", "-999", "1", 0, true},
		{"1E+3", "1E+3", "2E+3", 0, false},
		{"1E+4", "1", "1", 0, false},
		{"1E-8", "1", "1", 0, false},
		{"1.234", "1", "2.23", Inexact | Rounded, false},
		{"NaN", "1", "NaN", 0, false},
		{"1", "1", "Infinity", Overflow, false},
		{"1", "1", "2", Clamped, false},
	} {
		c := &Case{Op: OpAdd, Clamp: true, MaxScale: 5, MinScale: -5, Prec: 3,
			Inputs: []Data{Data(tc.x), Data(tc.y)}, Output: Data(tc.want), Conditions: tc.flags}
		if reason := skipReason(c, false); (reason == "") != tc.check {
			t.Errorf("%v: skip reason %q", c, reason)
		} else if tc.check {
			if err := evaluate(c); err != nil {
				t.Errorf("%v: %v", c, err)
			}
		}
	}
}
