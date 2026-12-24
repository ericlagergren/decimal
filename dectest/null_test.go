package dectest

import (
	"strings"
	"testing"
)

func TestNullReference(t *testing.T) {
	const input = `precision: 4
rounding: half_even
absx900 abs # -> NaN Invalid_operation
addx9990 add 10 # -> NaN Invalid_operation
addx9991 add # 10 -> NaN Invalid_operation
fmax001 fma 1 # 0 -> NaN Invalid_operation
cotx9990 comparetotal 10 # -> NaN Invalid_operation
redx900 reduce # -> NaN Invalid_operation
trmx900 trim # -> NaN Invalid_operation
bad001 comparetotal # 0 -> 0
bad002 add # 10 -> NaN
`
	var failures []string
	totals, err := run(strings.NewReader(input), false, func(c *Case, err error) { failures = append(failures, c.ID) })
	if err != nil || totals.checked != 9 || totals.failed != 2 || totals.skipped != 0 || strings.Join(failures, ",") != "bad001,bad002" {
		t.Errorf("%+v failures=%v err=%v", totals, failures, err)
	}
}
