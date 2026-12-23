package decimal

import "testing"

func TestRemByZeroConditions(t *testing.T) {
	// General Decimal Arithmetic remainder cases remx101-remx114.
	for _, x := range []string{"-1", "0.0001", "1", "123456789012345678901", "0", "-0.00"} {
		for _, y := range []string{"0", "-0.0"} {
			a, _ := new(Big).SetString(x)
			b, _ := new(Big).SetString(y)
			want := InvalidOperation
			if a.Sign() == 0 {
				want |= DivisionUndefined
			}
			z := new(Big).Rem(a, b)
			if !z.IsNaN(+1) || z.Context.Conditions != want {
				t.Errorf("%s %% %s = %s (%v), want quiet NaN (%v)", x, y, z, z.Context.Conditions, want)
			}
		}
	}
}
