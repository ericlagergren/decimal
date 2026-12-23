package decimal

import (
	"testing"
)

func TestNextAlias(t *testing.T) {
	c := Context{Precision: 3, MinScale: -2, MaxScale: 2}
	for _, tc := range []struct{ input, minus, plus string }{
		{"1.234", "1.23", "1.24"}, {"-1.234", "-1.24", "-1.23"}, {"1.23", "1.22", "1.24"},
	} {
		for _, alias := range []bool{false, true} {
			for i, op := range []func(*Big, *Big) *Big{c.NextMinus, c.NextPlus} {
				x, _ := new(Big).SetString(tc.input)
				z := new(Big)
				if alias {
					z = x
				}
				z.Context.Conditions = DivisionByZero
				op(z, x)
				want := []string{tc.minus, tc.plus}[i]
				if z.String() != want || z.Context.Conditions != DivisionByZero {
					t.Errorf("input %s, alias %t: got %s (%s), want %s with original flags", tc.input, alias, z, z.Context.Conditions, want)
				}
			}
		}
	}
}
