package decimal

import "testing"

func TestRemNear(t *testing.T) {
	for _, tc := range []struct {
		prec       int
		x, y, want string
		flags      Condition
	}{
		{3, "5", "2.00", "1.00", 0},
		{3, "7", "2.00", "-1.00", 0},
		{3, "-7", "-2.00", "1.00", 0},
		{3, "-6", "2.00", "-0.00", 0},
		{3, "-0", "2.00", "-0.00", 0},
		{3, "0.50001", "1", "-0.499", Inexact | Rounded},
		{3, "999.5", "1", "NaN", DivisionImpossible},
		{3, "999.4", "1", "0.4", 0},
		{3, "1000", "1", "NaN", DivisionImpossible},
		{3, "1E+9999999", "1", "NaN", DivisionImpossible},
		{3, "1", "1E+9999999", "1", 0},
		{3, "0", "0", "NaN", InvalidOperation | DivisionUndefined},
		{3, "0.01", "0", "NaN", InvalidOperation},
		{3, "-Inf", "2", "NaN", InvalidOperation},
		{3, "2", "-Inf", "2", 0},
		{3, "-NaN6", "sNaN7", "NaN7", InvalidOperation},
		{20, "199999999999999999999", "2", "NaN", DivisionImpossible},
		{20, "36893488147419103231", "2", "-1", 0},
		{20, "36893488147419103233", "2", "1", 0},
		{20, "36893488147419103235", "2", "-1", 0},
		{20, "18446744073709551617", "-36893488147419103233", "-18446744073709551616", 0},
	} {
		c := Context{Precision: tc.prec, RoundingMode: ToZero}
		for i := 0; i < 3; i++ {
			x, _ := new(Big).SetString(tc.x)
			y, _ := new(Big).SetString(tc.y)
			z := []*Big{WithContext(c), x, y}[i]
			z.Context.Conditions = DivisionByZero
			if i == 0 {
				z.RemNear(x, y)
			} else {
				c.RemNear(z, x, y)
			}
			if z.String() != tc.want || z.Context.Conditions != tc.flags|DivisionByZero {
				t.Errorf("%s remNear %s (dst %d): got %s (%v), want %s (%v)", tc.x, tc.y, i, z, z.Context.Conditions, tc.want, tc.flags|DivisionByZero)
			}
		}
	}
}

// A nearest remainder has magnitude at most half the divisor.
// At a midpoint, the quotient recovered from that remainder is even.
func TestRemNearIntegers(t *testing.T) {
	for x := int64(-100); x <= 100; x++ {
		for y := int64(-16); y <= 16; y++ {
			if y == 0 {
				continue
			}
			z := new(Big).RemNear(New(x, 0), New(y, 0))
			r, ok := z.Int64()
			if !ok || z.Context.Conditions != 0 || (x-r)%y != 0 || 4*r*r > y*y ||
				(4*r*r == y*y && (x-r)/y%2 != 0) || (r == 0 && z.Signbit() != (x < 0)) {
				t.Fatalf("%d remNear %d = %s (%v)", x, y, z, z.Context.Conditions)
			}
		}
	}
}
