package dectest

import (
	"strings"
	"testing"
)

func TestClampCoverage(t *testing.T) {
	const input = `precision: 3
rounding: half_even
maxexponent: 5
minexponent: -5
clamp: 1
clp001 add 1.0 2 -> 3.0
clp002 add 1.23 0.004 -> 1.23 Inexact Rounded
clp003 add 1E-7 1E-7 -> 2E-7 Subnormal
clp004 add 1E+3 -999 -> 1
clp005 add 1E+3 1E+3 -> 2E+3
clp006 apply 1E+4 -> 1.0E+4 Clamped
clp007 apply -0E+9 -> -0E+3 Clamped
clp008 apply 1E+6 -> Infinity Overflow Inexact Rounded
clp009 squareroot 1E+10 -> 1.00E+5 Clamped
clp010 add NaN123 3 -> NaN23
clp011 toSci NaN123 -> NaN Conversion_syntax
clp012 quantize 1E+5 1E+5 -> 1.00E+5 Clamped
clp013 reduce 1.00E+5 -> 1.00E+5
clamp: 0
clp014 apply 1E+4 -> 1E+4
`
	totals, err := run(strings.NewReader(input), false, func(c *Case, err error) { t.Errorf("%s: %v", c.ID, err) })
	if err != nil || totals.checked != 14 || totals.failed != 0 || totals.skipped != 0 {
		t.Fatalf("counts=%+v err=%v", totals, err)
	}
}
