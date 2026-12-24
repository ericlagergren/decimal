package decimal

import "testing"

func TestExponentOperations(t *testing.T) {
	c := Context{Precision: 3, MaxScale: 5, MinScale: -5}
	for _, tc := range []struct {
		x, y, want string
		flags      Condition
	}{
		{"0", "", "-Infinity", DivisionByZero}, {"-Infinity", "", "Infinity", 0}, {"-0.0090", "", "-3", 0}, {"1E-1234", "", "-1.23E+3", Rounded | Inexact},
		{"7.50", "2", "750", 0}, {"1", "1.0", "NaN", InvalidOperation}, {"1", "17", "NaN", InvalidOperation},
		{"0", "16", "0E+5", Clamped}, {"-1", "-16", "-0E-7", Inexact | Rounded | Underflow | Subnormal | Clamped},
		{"-1", "6", "-Infinity", Overflow | Inexact | Rounded}, {"1", "-sNaN123", "-NaN123", InvalidOperation},
	} {
		for dst := 0; dst < 3; dst++ {
			x, _ := new(Big).SetString(tc.x)
			y := new(Big)
			if tc.y != "" {
				y.SetString(tc.y)
			}
			z := []*Big{new(Big), x, y}[dst]
			z.Context.Conditions = DivisionImpossible
			if tc.y == "" {
				c.LogB(z, x)
			} else {
				c.ScaleB(z, x, y)
			}
			if z.String() != tc.want || z.Context.Conditions != DivisionImpossible|tc.flags {
				t.Errorf("x=%s y=%s dst=%d: got %s (%v), want %s (%v)", tc.x, tc.y, dst, z, z.Context.Conditions, tc.want, tc.flags)
			}
		}
	}
}
