package decimal

import "testing"

func TestPowAliasing(t *testing.T) {
	for _, tc := range []struct{ x, y, want string }{
		{"-2", "3", "-8"}, {"-2", "4", "16"},
		{"2", "-3", "0.125"}, {"-2", "-3", "-0.125"},
		{"-1", "18446744073709551617", "-1"},
	} {
		for _, alias := range []string{"none", "base", "exponent"} {
			x, _ := new(Big).SetString(tc.x)
			y, _ := new(Big).SetString(tc.y)
			z := new(Big)
			switch alias {
			case "base":
				z = x
			case "exponent":
				z = y
			}
			Context64.Pow(z, x, y)
			if z.String() != tc.want || z.Context.Conditions != 0 {
				t.Errorf("Pow(%s, %s) alias %s = %s (%s), want %s", tc.x, tc.y, alias, z, z.Context.Conditions, tc.want)
			}
		}
	}
}

func TestPowSpecialSigns(t *testing.T) {
	for _, tc := range []struct{ x, y, want string }{
		{"0", "-1", "Infinity"}, {"-0", "-2", "Infinity"},
		{"-0", "-3.00", "-Infinity"}, {"-0", "3", "-0"},
		{"-0", "3E+1", "0"}, {"-0", "0.5", "0"},
		{"-0", "-Infinity", "Infinity"}, {"-Infinity", "0", "1"},
		{"-Infinity", "3", "-Infinity"}, {"-Infinity", "-3", "-0"},
		{"-Infinity", "2", "Infinity"}, {"-Infinity", "-2", "0"},
		{"-Infinity", "18446744073709551617", "-Infinity"},
	} {
		x, _ := new(Big).SetString(tc.x)
		y, _ := new(Big).SetString(tc.y)
		z := Context64.Pow(x, x, y)
		if z.String() != tc.want || z.Context.Conditions != 0 {
			t.Errorf("Pow(%s, %s) = %s (%s), want %s", tc.x, tc.y, z, z.Context.Conditions, tc.want)
		}
	}
}

func TestPowConditions(t *testing.T) {
	for _, tc := range []struct {
		power int64
		want  string
	}{{3, "8"}, {-3, "0.125"}} {
		z := new(Big)
		z.Context.Conditions = Clamped
		Context64.Pow(z, New(2, 0), New(tc.power, 0))
		if z.String() != tc.want || z.Context.Conditions != Clamped {
			t.Errorf("Pow(2, %d) = %s (%s), want %s (clamped)", tc.power, z, z.Context.Conditions, tc.want)
		}
	}
	c := Context{Precision: -1}
	z := c.Pow(new(Big), New(2, 0), New(0, 0))
	if !z.IsNaN(+1) || z.Context.Conditions != InvalidContext {
		t.Errorf("Pow with invalid context = %s (%s), want NaN (invalid context)", z, z.Context.Conditions)
	}
}
