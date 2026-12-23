package dectest

import (
	"strings"
	"testing"
)

func TestUnaryPlus(t *testing.T) {
	const input = `precision: 3
rounding: half_even
maxexponent: 3
minexponent: -3
plux001 plus -0.00 -> 0.00
plux002 plus -sNaN39 -> -NaN39 Invalid_operation
plux003 plus -1.245 -> -1.24 Inexact Rounded
plux004 plus -1E-7 -> -0.00000 Underflow Subnormal Inexact Rounded Clamped
rounding: floor
plux005 plus -0.00 -> -0.00
clamp: 1
plux006 plus 7.50 -> 7.50
plux007 plus 1E+2 -> 1.0E+2 Clamped
`
	totals, err := run(strings.NewReader(input), false, func(c *Case, err error) {
		t.Errorf("%s: %v", c.ID, err)
	})
	if err != nil || totals.checked != 6 || totals.failed != 0 || totals.skipped != 1 || totals.reasons["clamp"] != 1 {
		t.Errorf("counts=%+v err=%v", totals, err)
	}
}
