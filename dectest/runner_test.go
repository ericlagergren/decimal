package dectest

import (
	"strings"
	"testing"

	. "github.com/ericlagergren/decimal"
)

func TestSpecialResultChecks(t *testing.T) {
	for _, tc := range []struct {
		got, want           string
		gotFlags, wantFlags Condition
		match               bool
	}{
		{"NaN1", "NaN2", 0, 0, false},
		{"sNaN4", "NaN4", 0, 0, false},
		{"NaN", "-NaN", 0, 0, false},
		{"NaN", "NaN", InvalidOperation, 0, false},
		{"Infinity", "Infinity", 0, DivisionByZero, false},
		{"-Infinity", "Infinity", 0, 0, false},
		{"-0", "0", 0, 0, false},
		{"1.00", "1.0", 0, 0, false},
		{"NaN23", "NaN23", InvalidOperation, InvalidOperation, true},
		{"Infinity", "Infinity", DivisionByZero, DivisionByZero, true},
	} {
		x, _ := new(Big).SetString(tc.got)
		y, _ := new(Big).SetString(tc.want)
		x.Context.Conditions, y.Context.Conditions = tc.gotFlags, tc.wantFlags
		if equal(x, y) != tc.match {
			t.Errorf("%+v", tc)
		}
	}
}

func TestCorpusAccounting(t *testing.T) {
	const input = `precision: 5
rounding: half_even
maxexponent: 99
minexponent: -99
addx001 add 1 2 -> 4
addx002 add 1 2 -> 3
divx003 divide 1 0 -> Infinity
divx004 divide 1 0 -> Infinity Division_by_zero
addx005 add 1 -> 2
addx006 add 1 2 -> 3
lgxx007 logb 100 -> 2
rounding: 05up
addx008 add 1 2 -> 3
`
	var ids []string
	totals, err := run(strings.NewReader(input), false, func(c *Case, err error) { ids = append(ids, c.ID) })
	if err != nil || totals.checked != 6 || totals.failed != 3 || totals.skipped != 2 || totals.reasons["05up"] != 1 || totals.reasons["OpLogB"] != 1 || strings.Join(ids, ",") != "addx001,divx003,addx005" {
		t.Fatalf("counts=%+v, ids=%v, err=%v", totals, ids, err)
	}
}

func TestFixtureValidation(t *testing.T) {
	for _, tc := range []struct {
		op     Op
		input  []Data
		output Data
		flags  Condition
		pass   bool
	}{
		{OpClass, []Data{"-0"}, "-Zero", 0, true},
		{OpClass, []Data{"1E-4"}, "+Subnormal", 0, true},
		{OpToSci, []Data{"1.234"}, "1.23", 0, false},
		{OpCompare, []Data{"1", "2"}, "-1", 0, true},
		{OpCompare, []Data{"1", "2"}, "NaN", 0, false},
		{OpSameQuantum, []Data{"1", "2"}, "1", 0, true},
		{OpAdd, []Data{"bad", "1"}, "NaN", 0, false},
		{OpAdd, []Data{"1", "2"}, "bad", 0, false},
		{OpFMA, []Data{"1", "2"}, "2", 0, false},
	} {
		c := &Case{ID: "check", Prec: 3, MaxScale: 2, MinScale: -2, Op: tc.op, Inputs: tc.input, Output: tc.output, Conditions: tc.flags}
		if err := evaluate(c); (err == nil) != tc.pass {
			t.Errorf("%s: %v", c, err)
		}
	}
}
