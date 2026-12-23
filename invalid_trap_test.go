package decimal

import "testing"

func TestInvalidOperationTrap(t *testing.T) {
	for _, tc := range []struct {
		name   string
		detail Condition
		op     func(*Big)
	}{
		{"syntax", ConversionSyntax, func(z *Big) { z.SetString("1..2") }},
		{"integer quotient", DivisionImpossible, func(z *Big) { z.QuoInt(New(100, 0), New(1, 0)) }},
		{"remainder", DivisionImpossible, func(z *Big) { z.Rem(New(100, 0), New(1, 0)) }},
		{"zero over zero", DivisionUndefined, func(z *Big) { z.Quo(New(0, 0), New(0, 0)) }},
		{"context", InvalidContext, func(z *Big) { (Context{Precision: -1}).Add(z, New(1, 0), New(2, 0)) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			z := WithContext(Context{Precision: 2, Traps: InvalidOperation, Conditions: Rounded})
			tc.op(z)
			before := z.Context
			if !z.IsNaN(1) || before.Conditions&tc.detail == 0 || z.Context.Err() != InvalidOperation || z.Context != before {
				t.Errorf("got %s, flags %v, err %v", z, z.Context.Conditions, z.Context.Err())
			}
			for _, trap := range []Condition{tc.detail, tc.detail | InvalidOperation, Rounded | InvalidOperation} {
				z.Context.Traps = trap
				if err := z.Context.Err(); err != trap {
					t.Errorf("traps %v: got %v", trap, err)
				}
			}
			z.Context.Traps = DivisionByZero
			if err := z.Context.Err(); err != nil {
				t.Errorf("unrelated trap: %v", err)
			}
			z.Context.OperatingMode, z.Context.Traps = Go, InvalidOperation
			if err := z.Context.Err(); err != nil {
				t.Errorf("Go mode: %v", err)
			}
		})
	}
	for _, flags := range []Condition{DivisionByZero, Overflow | Inexact, Rounded, Subnormal, Clamped} {
		if err := (Context{Conditions: flags, Traps: InvalidOperation}).Err(); err != nil {
			t.Errorf("%v triggered invalid operation: %v", flags, err)
		}
	}
}
