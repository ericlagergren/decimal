package decimal

import (
	"testing"
)

func TestFMAConditions(t *testing.T) {
	for _, alias := range []bool{false, true} {
		z := WithPrecision(2)
		z.Quo(New(0, 0), New(0, 0))
		old := z.Context.Conditions
		u := New(4, 0)
		if alias {
			u = z.SetUint64(4)
		}
		z.FMA(New(2, 0), New(3, 0), u)
		if z.String() != "10" || z.Context.Conditions != old {
			t.Errorf("alias=%t: got %s (%v), want 10 (%v)", alias, z, z.Context.Conditions, old)
		}
		z.SetUint64(1)
		z.FMA(New(2, 0), New(61, 1), z)
		if z.String() != "13" || z.Context.Conditions != old|Inexact|Rounded {
			t.Errorf("rounded FMA: %s (%v)", z, z.Context.Conditions)
		}
	}
	z := New(1, 0)
	z.FMA(New(0, 0), new(Big).SetInf(false), z)
	if !z.IsNaN(1) || z.Context.Conditions != InvalidOperation {
		t.Errorf("0 * Inf + 1 = %s (%v)", z, z.Context.Conditions)
	}
}
