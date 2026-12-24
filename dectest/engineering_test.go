package dectest

import (
	"strings"
	"testing"
)

func TestEngineeringDispatch(t *testing.T) {
	const input = `precision: 3
rounding: half_even
maxexponent: 99
minexponent: -99
eng001 toEng 12345 -> 12.3E+3 Inexact Rounded
eng002 toEng -0E-8 -> -0.00E-6
eng003 toEng bad -> NaN Conversion_syntax
eng004 toEng 12345 -> 12.3E+3
eng005 toEng 7E-7 -> 7E-7
`
	var ids []string
	totals, err := run(strings.NewReader(input), false, func(c *Case, err error) {
		ids = append(ids, c.ID)
	})
	if err != nil || totals.checked != 5 || totals.failed != 2 || totals.skipped != 0 || strings.Join(ids, ",") != "eng004,eng005" {
		t.Fatalf("counts=%+v failures=%v err=%v", totals, ids, err)
	}
}
