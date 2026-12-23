package dectest

import (
	"strings"
	"testing"
)

func TestRemNearDispatch(t *testing.T) {
	const input = `precision: 3
rounding: down
maxexponent: 99
minexponent: -99
rmnx001 remaindernear 7 2.00 -> -1.00
rmnx002 remaindernear -5 -2 -> -1
rmnx003 remaindernear 999.5 1 -> NaN Division_impossible
rmnx004 remaindernear 0 0 -> NaN Division_undefined
`
	totals, err := run(strings.NewReader(input), false, func(c *Case, err error) {
		t.Errorf("%s: %v", c.ID, err)
	})
	if err != nil || totals.checked != 4 || totals.failed != 0 || totals.skipped != 0 {
		t.Fatalf("counts=%+v err=%v", totals, err)
	}
}
