package dectest

import (
	"strings"
	"testing"
)

func TestIntegralDispatch(t *testing.T) {
	const input = `precision: 3
rounding: half_even
maxexponent: 5
minexponent: -5
intx001 tointegral -0.5 -> -0
intx002 tointegralx -0.5 -> -0 Inexact Rounded
intx003 tointegral 12345.0 -> 12345
intx004 tointegral -sNaN12 -> -NaN12 Invalid_operation
clamp: 1
intx005 tointegral 2.5 -> 2
intx006 tointegralx 2.5 -> 2 Inexact Rounded
intx007 tointegral 1E+4 -> 1.0E+4 Clamped
`
	totals, err := run(strings.NewReader(input), false, func(c *Case, err error) {
		t.Errorf("%s: %v", c.ID, err)
	})
	if err != nil || totals.checked != 6 || totals.skipped != 1 || totals.reasons["clamp"] != 1 {
		t.Fatalf("counts=%+v err=%v", totals, err)
	}
}
