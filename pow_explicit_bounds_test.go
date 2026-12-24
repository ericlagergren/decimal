package decimal

import "testing"

func TestPowExplicitZeroBounds(t *testing.T) {
	for _, tc := range []struct {
		x, y, want string
		min, max   int
	}{
		{"1E+80", "0.01", "6.309573", -10, 0},
		{"1E-80", "0.01", "0.1584893", -10, 0},
		{"1.1", "1.5", "1.153690", 0, 10},
	} {
		c := Context{Precision: 7, MinScale: tc.min, MaxScale: tc.max, MinScaleSet: tc.min == 0, MaxScaleSet: tc.max == 0}
		for layout := 0; layout < 3; layout++ {
			x, _ := new(Big).SetString(tc.x)
			y, _ := new(Big).SetString(tc.y)
			z := []*Big{new(Big), x, y}[layout]
			z.Context.Conditions = Clamped
			if got := c.Pow(z, x, y); got != z || z.String() != tc.want || z.Context.Conditions != Clamped|Inexact|Rounded {
				t.Errorf("Pow(%s, %s), layout %d = %s (%s), want %s with clamped, inexact and rounded", tc.x, tc.y, layout, z, z.Context.Conditions, tc.want)
			}
		}
	}
}
