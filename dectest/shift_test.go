package dectest

import (
	"strings"
	"testing"
)

func TestShiftRotateDispatch(t *testing.T) {
	const input = `precision: 4
rounding: half_even
shix001 shift -1.23 -1 -> -0.12
shix002 shift -1.23 4 -> -0.00
rotx001 rotate -1.23 -1 -> -30.12
rotx002 rotate 14 5 -> NaN Invalid_operation
`
	totals, err := run(strings.NewReader(input), false, func(c *Case, err error) { t.Errorf("%s: %v", c.ID, err) })
	if err != nil || totals.checked != 4 || totals.failed != 0 || totals.skipped != 0 {
		t.Fatalf("counts=%+v err=%v", totals, err)
	}
}
