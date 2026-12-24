package dectest

import (
	"strings"
	"testing"
)

func TestNextTowardDispatch(t *testing.T) {
	const input = `precision: 3
rounding: half_even
maxexponent: 2
minexponent: -2
nextt001 nexttoward 1.2399999 2 -> 1.24
nextt002 nexttoward 0 -0 -> -0
nextt003 nexttoward -0.0001 1 -> -0.0000 Underflow Subnormal Rounded Inexact Clamped
nextt004 nexttoward 999 Infinity -> Infinity Overflow Rounded Inexact
`
	totals, err := run(strings.NewReader(input), false, func(c *Case, err error) {
		t.Errorf("%s: %v", c.ID, err)
	})
	if err != nil || totals.checked != 4 || totals.failed != 0 || totals.skipped != 0 {
		t.Fatalf("counts=%+v err=%v", totals, err)
	}
}
