package dectest

import (
	"strings"
	"testing"
)

func TestExplicitZeroExponentBounds(t *testing.T) {
	// Omitted bounds use the default range. An explicit zero is a real
	// decTest bound and persists until that same directive is replaced.
	const input = `precision: 5
rounding: half_even
test001 toSci 100 -> 100
test002 toSci 0.1 -> 0.1
maxexponent: 0
test003 toSci 100 -> Infinity Overflow Inexact Rounded
test004 toSci 1 -> 1
minexponent: -0
test005 toSci 0.1 -> 0.1 Subnormal
maxexponent: 1
test006 toSci 0.1 -> 0.1 Subnormal
minexponent: -1
test007 toSci 0.1 -> 0.1
test008 toSci 100 -> Infinity Overflow Inexact Rounded
`
	totals, err := run(strings.NewReader(input), false, func(c *Case, err error) {
		t.Errorf("%s: %v", c.ID, err)
	})
	if err != nil || totals.checked != 4 || totals.failed != 0 || totals.skipped != 4 ||
		totals.reasons["explicit zero exponent bound"] != 4 {
		t.Fatalf("counts=%+v err=%v", totals, err)
	}
}
