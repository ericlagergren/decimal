package dectest

import (
	"strings"
	"testing"

	. "github.com/ericlagergren/decimal/v4"
)

func TestFixtureModes(t *testing.T) {
	s := NewScanner(strings.NewReader("rounding: up\naddx001 add 1 0.1 -> 2 Inexact Rounded\nrounding: 05up\naddx002 add 1 0.1 -> 1 Inexact Rounded\n"))
	if !s.Scan() || s.Case().Mode != AwayFromZero {
		t.Errorf("up: expected away from zero, scanner error %v", s.Err())
	}
	if !s.Scan() || s.Case().Mode != Round05Up || skipReason(s.Case()) != "" {
		t.Errorf("expected round-05up, scanner error %v", s.Err())
	}
	if skipReason(&Case{Op: OpLogB}) != "" {
		t.Error("logB must have its own dispatch")
	}
}

func TestFixtureContext(t *testing.T) {
	ctx := Context{Precision: 3, RoundingMode: ToZero, MinScale: -2, MaxScale: 2}
	x, y, _, err := parseInputs(ctx, &Case{Inputs: []Data{"1.2345", "-2"}})
	if err != nil {
		t.Fatal(err)
	}
	if x.String() != "1.2345" || x.Context != ctx || y.Context != ctx {
		t.Fatalf("input or context changed: %s (%+v), %s (%+v)", x, x.Context, y, y.Context)
	}
}

func TestFixtureOperations(t *testing.T) {
	for _, tc := range []struct {
		op     Op
		inputs []Data
		output Data
		flags  Condition
	}{
		{OpQuantize, []Data{"1.234", "1.00"}, "1.23", Inexact | Rounded},
		{OpToSci, []Data{"1.20"}, "1.20", 0},
		{OpToSci, []Data{"1.234"}, "1.23", Inexact | Rounded},
		{OpMax, []Data{"1234", "1"}, "1.23E+3", Inexact | Rounded},
		{OpMinMag, []Data{"-1234", "5000"}, "-1.23E+3", Inexact | Rounded},
	} {
		t.Run(tc.op.String(), func(t *testing.T) {
			if err := evaluate(&Case{ID: "fixture", Prec: 3, MaxScale: 99, MinScale: -99, Op: tc.op, Inputs: tc.inputs, Output: tc.output, Conditions: tc.flags}); err != nil {
				t.Fatal(err)
			}
		})
	}
}
