package decimal

import "testing"

func TestPlus(t *testing.T) {
	for _, tc := range []struct {
		in, want string
		mode     RoundingMode
		flags    Condition
	}{
		{"-0.00", "0.00", ToNearestEven, 0},
		{"-0E+2", "-0E+2", ToNegativeInf, 0},
		{"0.00", "0.00", ToNegativeInf, 0},
		{"-1E-7", "-0.00000", ToZero, Inexact | Rounded | Clamped | Underflow | Subnormal},
		{"-sNaN39", "-NaN39", ToNearestEven, InvalidOperation},
		{"-NaN23", "-NaN23", ToNearestEven, 0},
		{"-Infinity", "-Infinity", ToNearestEven, 0},
		{"-1.245", "-1.24", ToNearestEven, Inexact | Rounded},
		{"123456789012345678901", "Infinity", ToNearestEven, Overflow | Inexact | Rounded},
	} {
		c := Context{Precision: 3, MinScale: -3, MaxScale: 3, RoundingMode: tc.mode}
		x, _ := new(Big).SetString(tc.in)
		z := WithContext(Context{Precision: 7, Conditions: DivisionByZero})
		if got := c.Plus(z, x); got != z || z.String() != tc.want || z.Context.Conditions != tc.flags|DivisionByZero || z.Context.Precision != 7 || x.String() != tc.in {
			t.Errorf("Plus(%s) = %s (%+v), input now %s", tc.in, got, z.Context, x)
		}
		x.Context = c
		if got := x.Plus(x); got != x || x.String() != tc.want || x.Context.Conditions != tc.flags {
			t.Errorf("in-place Plus(%s) = %s (%v)", tc.in, got, x.Context.Conditions)
		}
	}
}
