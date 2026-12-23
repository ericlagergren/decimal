package decimal

import (
	"testing"
)

func TestNaNPropagation(t *testing.T) {
	for _, tc := range []struct {
		x, y, want string
		flags      Condition
	}{
		{"NaN42", "1", "NaN42", 0}, {"1", "-NaN7", "-NaN7", 0}, {"NaN4", "-sNaN2", "-NaN2", InvalidOperation},
		{"-sNaN11", "sNaN12", "-NaN11", InvalidOperation}, {"NaN", "NaN99", "NaN", 0},
	} {
		x, _ := new(Big).SetString(tc.x)
		y, _ := new(Big).SetString(tc.y)
		y.Add(x, y)
		if y.String() != tc.want || y.Context.Conditions != tc.flags {
			t.Errorf("%s + %s = %s (%s), want %s (%s)", tc.x, tc.y, y, y.Context.Conditions, tc.want, tc.flags)
		}
	}
}
