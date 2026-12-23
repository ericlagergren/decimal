package dectest

import (
	"strings"
	"testing"
)

func TestLargeExponentCoverage(t *testing.T) {
	const input = `precision: 9
rounding: half_even
maxexponent: 999999999
minexponent: -999999999
dvix270 divideint 1 1e999999999 -> 0
remx992 remainder +0.100 9E+999999999 -> 0.100
xdvi004 divideint 3.93591888E-236595626 7242375.00 -> 0
precision: 7
maxexponent: 99
minexponent: -99
rounding: up
powx4100 power 0.7 3.3 -> 0.3081936 Inexact Rounded
`
	totals, err := run(strings.NewReader(input), false, func(c *Case, err error) {
		t.Errorf("%s: %v", c.ID, err)
	})
	if err != nil || totals.checked != 4 || totals.failed != 0 || totals.skipped != 0 {
		t.Fatalf("counts=%+v err=%v", totals, err)
	}
}
