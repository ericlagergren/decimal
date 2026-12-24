package dectest

import (
	"os"
	"testing"
)

// TestGDASmoke exercises the scanner, dispatch and result checks without
// downloading the external corpus. Every local case must run.
func TestGDASmoke(t *testing.T) {
	f, err := os.Open("testdata/smoke.gda")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	totals, err := run(f, false, func(c *Case, err error) {
		t.Errorf("%s: %v", c.ID, err)
	})
	if err != nil {
		t.Fatal(err)
	}
	if totals.checked != 52 || totals.skipped != 0 || totals.failed != 0 {
		t.Errorf("expected all 52 local cases to pass, got %+v", totals)
	}
}
