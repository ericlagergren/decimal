package decimal

import "testing"

func TestDivisionAliases(t *testing.T) {
	for _, tc := range []struct {
		ctx        Context
		op         func(Context, *Big, *Big, *Big) *Big
		x, y, want string
	}{
		{Context64, Context.Quo, "1", "30000000000000000001", "3.333333333333333E-20"},
		{Context32, Context.Quo, "30000000000000000001", "1", "3.000000E+19"},
		{Context64, Context.Rem, "5.5", "2", "1.5"},
		{Context64, Context.Rem, "1", "0.40", "0.20"},
		{Context64, Context.Rem, "-123.456", "7.50", "-3.456"},
	} {
		var flags Condition
		for i := 0; i < 3; i++ {
			x, _ := new(Big).SetString(tc.x)
			y, _ := new(Big).SetString(tc.y)
			z := []*Big{new(Big), x, y}[i]
			tc.op(tc.ctx, z, x, y)
			if i == 0 {
				flags = z.Context.Conditions
			}
			if z.String() != tc.want || z.Context.Conditions != flags {
				t.Errorf("x=%s y=%s destination=%s: got %s (%v), want %s (%v)", tc.x, tc.y, []string{"fresh", "x", "y"}[i], z, z.Context.Conditions, tc.want, flags)
			}
		}
	}
}
