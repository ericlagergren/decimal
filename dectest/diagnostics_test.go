package dectest

import (
	"strings"
	"testing"

	. "github.com/ericlagergren/decimal/v4"
)

func TestDivisionUndefinedConditions(t *testing.T) {
	ctx := Context{Precision: 3}
	for _, op := range []Op{OpDivide, OpDivideInt, OpRemainder, OpRemainderNear} {
		c := Case{Op: op, Conditions: DivisionUndefined}
		got := binary[op](ctx, WithContext(ctx), New(0, 2), New(0, 0))
		if !got.IsNaN(1) || got.Signbit() || got.Context.Conditions != DivisionUndefined|InvalidOperation {
			t.Fatalf("%v: got %s (%v)", op, got, got.Context.Conditions)
		}
		want := new(Big).Copy(got)
		want.Context.Conditions = resultConditions(&c)
		if !equal(got, want) || c.Conditions != DivisionUndefined {
			t.Errorf("%v: flags %v, mapped %v, fixture %v", op, got.Context.Conditions, want.Context.Conditions, c.Conditions)
		}
		for _, bad := range []Condition{DivisionUndefined, InvalidOperation, InvalidOperation | DivisionUndefined | Inexact} {
			got.Context.Conditions = bad
			if equal(got, want) {
				t.Errorf("%v: accepted %v", op, bad)
			}
		}
		c.Conditions = InvalidOperation
		if resultConditions(&c) != InvalidOperation {
			t.Errorf("%v: changed an ordinary invalid operation", op)
		}
	}
}

func TestStrictDiagnosticMismatches(t *testing.T) {
	// Wrong results must fail even if the payload is a known operation code.
	const input = `precision: 3
rounding: half_even
addx001 add -sNaN3 1 -> -NaN3 Invalid_operation
addx002 add sNaN3 1 -> NaN Invalid_operation
addx003 add Inf -Inf -> NaN4 Invalid_operation
mulx004 multiply 0 Inf -> NaN
divx005 divide 0 0 -> NaN Invalid_operation
mulx006 multiply NaN20 2 -> NaN
`
	var failed []string
	totals, err := run(strings.NewReader(input), false, func(c *Case, err error) {
		failed = append(failed, c.ID)
	})
	if err != nil || totals.checked != 6 || totals.failed != 5 || totals.skipped != 0 ||
		strings.Join(failed, ",") != "addx002,addx003,mulx004,divx005,mulx006" {
		t.Fatalf("totals=%+v failed=%v err=%v", totals, failed, err)
	}
}
