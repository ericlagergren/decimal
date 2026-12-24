package dectest

import (
	"strings"
	"testing"
)

func TestLogicalDispatch(t *testing.T) {
	const input = `precision: 4
rounding: half_even
andx001 and 1100 1010 -> 1000
orx001 or 1010 100 -> 1110
xorx001 xor 1100 1010 -> 110
invx001 invert 1 -> 1110
invx002 invert -NaN23 -> NaN Invalid_operation
`
	totals, err := run(strings.NewReader(input), false, func(c *Case, err error) { t.Errorf("%s: %v", c.ID, err) })
	if err != nil || totals.checked != 5 || totals.failed != 0 || totals.skipped != 0 {
		t.Fatalf("counts=%+v err=%v", totals, err)
	}
}
