package dectest

import (
	"strings"
	"testing"
)

// The reference files mark these cases for exclusion by decNumber.
// Keep the fixture IDs here to detect accidental coverage regressions.
func TestPowerRoundingBoundaries(t *testing.T) {
	const input = `precision: 7
maxexponent: 96
minexponent: -95
rounding: ceiling
powx4302 power 1.000001 1e-101 -> 1.000001 Inexact Rounded
powx4303 power 1.000001 1e-95 -> 1.000001 Inexact Rounded
rounding: floor
powx4342 power 0.9999999 1e-101 -> 0.9999999 Inexact Rounded
powx4343 power 0.9999999 1e-95 -> 0.9999999 Inexact Rounded
precision: 11
maxexponent: 9
minexponent: -9
rounding: half_even
pwsx805 power 10E-19 0.5 -> 1.0000000000E-9 Inexact Rounded
`
	totals, err := run(strings.NewReader(input), false, func(c *Case, err error) {
		t.Errorf("%s: %v", c.ID, err)
	})
	if err != nil || totals.checked != 5 || totals.failed != 0 || totals.skipped != 0 {
		t.Fatalf("counts=%+v err=%v", totals, err)
	}
}
