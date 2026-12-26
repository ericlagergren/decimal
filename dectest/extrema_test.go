package dectest

import (
	"testing"

	. "github.com/ericlagergren/decimal/v4"
)

func TestExtremaResults(t *testing.T) {
	ctx := Context{Precision: 3}
	for _, op := range []Op{OpMin, OpMinMag, OpMax, OpMaxMag} {
		t.Run(op.String(), func(t *testing.T) {
			for _, tc := range []struct {
				x, y, want string
				flags      Condition
			}{
				{"-sNaN17", "1", "-NaN17", InvalidOperation},
				{"NaN8", "sNaN9", "NaN9", InvalidOperation},
				{"sNaN8", "-sNaN9", "NaN8", InvalidOperation},
				{"-NaN8", "NaN9", "-NaN8", 0},
				{"NaN8", "1234", "1.23E+3", Inexact | Rounded},
				{"1234", "NaN8", "1.23E+3", Inexact | Rounded},
			} {
				x, _ := new(Big).SetString(tc.x)
				y, _ := new(Big).SetString(tc.y)
				z := WithContext(ctx)
				z.Context.Conditions = Clamped
				got := binary[op](ctx, z, x, y)
				if got != z || z.String() != tc.want || z.Context.Conditions != Clamped|tc.flags {
					t.Errorf("(%s, %s) = %s (%v), want %s (%v)", tc.x, tc.y, got, got.Context.Conditions, tc.want, Clamped|tc.flags)
				}
				if x.String() != tc.x || y.String() != tc.y || x.Context.Conditions != 0 || y.Context.Conditions != 0 {
					t.Errorf("modified operands (%s, %s)", tc.x, tc.y)
				}
			}
		})
	}
}
