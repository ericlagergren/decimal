package dectest

import (
	"strings"
	"testing"
)

func TestWideDiagnosticComparison(t *testing.T) {
	const input = `precision: 34
rounding: half_even
clamp: 1
widenan001 add 1 -sNaN999999999999999999999999999999999 -> -NaN999999999999999999999999999999999 Invalid_operation
widenan002 copy NaN18446744073709551616 -> NaN18446744073709551617
widenan003 copy NaN18446744073709551616 -> NaN
`
	var failed []string
	totals, err := run(strings.NewReader(input), false, func(c *Case, err error) { failed = append(failed, c.ID) })
	if err != nil || totals.checked != 3 || totals.skipped != 0 || totals.failed != 2 || strings.Join(failed, ",") != "widenan002,widenan003" {
		t.Fatalf("counts=%+v failed=%v err=%v", totals, failed, err)
	}
}
