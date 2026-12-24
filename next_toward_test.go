package decimal

import "testing"

func TestNextToward(t *testing.T) {
	const tiny = Underflow | Subnormal | Inexact | Rounded
	c := Context{Precision: 3, MinScale: -2, MaxScale: 2}
	for _, tc := range []struct {
		x, y, want string
		flags      Condition
	}{
		{"1.2399999", "1.23999999", "1.24", 0},
		{"1.2400001", "-Inf", "1.24", 0},
		{"1.2400000", "1.24", "1.2400000", 0},
		{"0.00", "-0", "-0.00", 0},
		{"-0", "0E+1", "0", 0},
		{"Infinity", "Infinity", "Infinity", 0},
		{"-Infinity", "0", "-999", 0},
		{"-999", "-Infinity", "-Infinity", Overflow | Inexact | Rounded},
		{"999", "1E+4", "Infinity", Overflow | Inexact | Rounded},
		{"0", "1", "0.0001", tiny},
		{"-0.0001", "1", "-0.0000", tiny | Clamped},
		{"0.0001", "-1", "0.0000", tiny | Clamped},
		{"0.0001", "0.00010", "0.0001", 0},
		{"0.0099", "1", "0.0100", 0},
		{"0.0100", "0", "0.0099", tiny},
		{"NaN7", "-sNaN8", "-NaN8", InvalidOperation},
		{"NaN7", "NaN8", "NaN7", 0},
	} {
		for i := 0; i < 3; i++ {
			x, _ := new(Big).SetString(tc.x)
			y, _ := new(Big).SetString(tc.y)
			z := []*Big{WithContext(c), x, y}[i]
			z.Context.Conditions = DivisionByZero
			if i == 0 {
				z.NextToward(x, y)
			} else {
				c.NextToward(z, x, y)
			}
			if z.String() != tc.want || z.Context.Conditions != tc.flags|DivisionByZero {
				t.Errorf("%s toward %s (dst %d): got %s (%v), want %s (%v)", tc.x, tc.y, i, z, z.Context.Conditions, tc.want, tc.flags|DivisionByZero)
			}
		}
	}
}

func TestNextTowardZeroPrecisionOne(t *testing.T) {
	// At precision one, Etiny equals Emin. The adjacent zero's
	// exponent is still in the normal range.
	c := Context{Precision: 1, MinScale: -2, MaxScale: 2}
	z := c.NextToward(new(Big), New(-1, 2), new(Big))
	if z.String() != "-0.00" || z.Context.Conditions != 0 {
		t.Fatalf("got %s (%v), want -0.00 with no flags", z, z.Context.Conditions)
	}
}
