package decimal

import (
	"testing"
)

func TestExplicitUnaryContext(t *testing.T) {
	invalid := Context{Precision: -1}
	valid := Context{Precision: 2}
	for _, tc := range []struct {
		name, want string
		op         func(Context, *Big, *Big) *Big
	}{{"Abs", "1.2", Context.Abs}, {"Floor", "-2", Context.Floor}} {
		x := New(-123, 2)
		z := WithContext(invalid)
		tc.op(valid, z, x)
		if z.String() != tc.want || z.Context.Precision != invalid.Precision || z.Context.Conditions != Rounded|Inexact {
			t.Errorf("%s with valid context: got %s, %+v", tc.name, z, z.Context)
		}
		z = WithContext(valid)
		tc.op(invalid, z, x)
		if !z.IsNaN(0) || z.Context.Conditions&InvalidContext == 0 || z.Context.Precision != 2 {
			t.Errorf("%s with invalid context: got %s, %+v", tc.name, z, z.Context)
		}
	}
}
func TestGoModeTraps(t *testing.T) {
	for _, mode := range []OperatingMode{GDA, Go} {
		z := WithContext(Context{OperatingMode: mode, Traps: DivisionByZero})
		z.Quo(New(1, 0), New(0, 0))
		if !z.IsInf(1) || (z.Context.Err() != nil) != (mode == GDA) {
			t.Errorf("%v: got %s, err=%v", mode, z, z.Context.Err())
		}
	}
}

func TestInvalidExponentBounds(t *testing.T) {
	one := New(1, 0)
	for _, c := range []Context{{MaxScale: -1}, {MinScale: 2}, {MinScale: 3, MaxScale: 1}} {
		z := WithContext(Context{Traps: InvalidContext, Conditions: Rounded})
		c.Add(z, one, one)
		if !z.IsNaN(1) || z.Context.Conditions != Rounded|InvalidContext || z.Context.Err() != InvalidContext {
			t.Errorf("context %+v gave %s (%v), want invalid context", c, z, z.Context.Conditions)
		}
	}
}
