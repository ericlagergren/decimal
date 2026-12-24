package decimal

import "testing"

func TestMultiplyInfinities(t *testing.T) {
	for _, xneg := range []bool{false, true} {
		for _, yneg := range []bool{false, true} {
			for _, coeff := range []int64{0, 17} {
				x := New(coeff, 0).SetInf(xneg)
				y := New(coeff, 0).SetInf(yneg)
				x.Context.Conditions = Rounded
				x.Mul(x, y)
				if !x.IsInf(0) || x.Signbit() != (xneg != yneg) || x.Context.Conditions != Rounded {
					t.Errorf("infinity product = %s (%v)", x, x.Context.Conditions)
				}
				y.Mul(y, y)
				if !y.IsInf(+1) || y.Context.Conditions != 0 {
					t.Errorf("infinity squared = %s (%v)", y, y.Context.Conditions)
				}
			}
		}
	}
	for _, swap := range []bool{false, true} {
		x, y := New(0, 0), new(Big).SetInf(false)
		if swap {
			x, y = y, x
		}
		z := new(Big).Mul(x, y)
		if !z.IsNaN(1) || z.Context.Conditions != InvalidOperation {
			t.Errorf("zero times infinity = %s (%v)", z, z.Context.Conditions)
		}
	}
}
