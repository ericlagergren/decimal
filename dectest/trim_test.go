package dectest

import (
	"strings"
	"testing"
)

func TestTrimDispatch(t *testing.T) {
	const input = `precision: 3
rounding: half_even
trmx001 trim 100.00 -> 100
trmx002 trim -sNaN60 -> -sNaN60
trmx003 trim -0.00 -> -0
trmx004 trim 10E+1 -> 1E+2
`
	totals, err := run(strings.NewReader(input), false, func(c *Case, err error) {
		t.Errorf("%s: %v", c.ID, err)
	})
	if err != nil || totals.checked != 4 || totals.failed != 0 || totals.skipped != 0 {
		t.Errorf("counts=%+v err=%v", totals, err)
	}
}
