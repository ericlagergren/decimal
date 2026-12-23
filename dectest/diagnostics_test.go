package dectest

import (
	"strings"
	"testing"

	. "github.com/ericlagergren/decimal"
)

func TestGeneratedDiagnostics(t *testing.T) {
	const input = `precision: 3
rounding: half_even
maxexponent: 99
minexponent: -99
addx001 add Inf -Inf -> NaN Invalid_operation
divx002 divide -0 0.0 -> NaN Division_undefined
dvix003 divideint 1000 1 -> NaN Division_impossible
remx004 remainder 2 0 -> NaN Invalid_operation
fmax005 fma -Inf 0 NaN -> NaN Invalid_operation
addx006 add -sNaN3 1 -> -NaN3 Invalid_operation
addx007 add sNaN3 1 -> NaN Invalid_operation
addx008 add Inf -Inf -> NaN4 Invalid_operation
mulx009 multiply 0 Inf -> NaN
divx010 divide 0 0 -> NaN Invalid_operation
`
	for _, allow := range []bool{false, true} {
		var failed []string
		totals, err := runCases(strings.NewReader(input), false, allow, func(c *Case, err error) {
			failed = append(failed, c.ID)
		})
		want := "addx007,addx008,mulx009,divx010"
		if !allow {
			want = "addx001,divx002,dvix003,remx004,fmax005," + want
		}
		if err != nil || totals.checked != 10 || totals.skipped != 0 || totals.diagnostics != 5 ||
			totals.failed != len(failed) || strings.Join(failed, ",") != want {
			t.Fatalf("allow=%t: totals=%+v failed=%v err=%v", allow, totals, failed, err)
		}
	}
}

func TestDiagnosticBoundaries(t *testing.T) {
	for _, tc := range []struct {
		op              Op
		inputs          []Data
		got, want       string
		flags, expected Condition
		match           bool
	}{
		{OpAdd, []Data{"Inf", "-Inf"}, "NaN3", "NaN", InvalidOperation, InvalidOperation, true},
		{OpAdd, []Data{"Inf", "-Inf"}, "NaN20", "NaN", InvalidOperation, InvalidOperation, false},
		{OpAdd, []Data{"Inf", "-Inf"}, "-NaN3", "NaN", InvalidOperation, InvalidOperation, false},
		{OpAdd, []Data{"Inf", "-Inf"}, "sNaN3", "NaN", InvalidOperation, InvalidOperation, false},
		{OpAdd, []Data{"Inf", "-Inf"}, "NaN3", "-NaN", InvalidOperation, InvalidOperation, false},
		{OpAdd, []Data{"Inf", "-Inf"}, "NaN3", "sNaN", InvalidOperation, InvalidOperation, false},
		{OpFMA, []Data{"2", "3", "sNaN20"}, "NaN20", "NaN", InvalidOperation, InvalidOperation, false},
		{OpDivide, []Data{"0", "0"}, "NaN29", "NaN", DivisionUndefined, DivisionUndefined, false},
		{OpDivide, []Data{"0", "0"}, "NaN29", "NaN", DivisionUndefined | InvalidOperation | Inexact, DivisionUndefined, false},
		{OpToSci, []Data{"1..2"}, "NaN1", "NaN", ConversionSyntax, ConversionSyntax, false},
	} {
		got, _ := new(Big).SetString(tc.got)
		want, _ := new(Big).SetString(tc.want)
		got.Context.Conditions, want.Context.Conditions = tc.flags, tc.expected
		c := &Case{Op: tc.op, Inputs: tc.inputs, Output: Data(tc.want), Conditions: tc.expected}
		if generatedDiagnostic(c, got, want) != tc.match {
			t.Errorf("%+v", tc)
		}
	}
}
