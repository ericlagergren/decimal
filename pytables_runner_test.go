package decimal

import (
	"bytes"
	"compress/gzip"
	"strings"
	"testing"
)

func TestPythonRoundingModes(t *testing.T) {
	table := pyTable{"addition", "+", 2}
	for _, row := range []string{
		"d2+ =0 1.2 0.05 -> 1.2 xr",
		"d2+ =^ 1.2 0.05 -> 1.3 xr",
		"d2+ =v 1.3 0.05 -> 1.3 xr",
		"d2+ 0 -1.2 -0.09 -> -1.2 xr",
		"d2+ ^ -1.2 -0.01 -> -1.3 xr",
		"d2+ < -1.2 -0.01 -> -1.3 xr",
		"d2+ > -1.2 -0.09 -> -1.2 xr",
	} {
		if outcome, err := table.check(row); outcome != pyChecked || err != nil {
			t.Errorf("%s: outcome=%d err=%v", row, outcome, err)
		}
	}
}

func TestPythonRejectsInvalidRows(t *testing.T) {
	table := pyTable{"addition", "+", 2}
	for _, row := range []string{
		"", "d2- =0 1 2 -> 3", "d2+ =0 1 -> 3", "d2+ =0 1 2 -> 3 i?",
		"d2+ =0 1 2 -> 3 rr", "d0+ =0 1 2 -> 3", "d2+ ! 1 2 -> 3",
		"d2+ =0 1e 2 -> 3", "d2+ =0 1 2 -> 3e", "d2+ =0 1 2 -> 3.0",
		"d2+ =0 1 2 -> 3 r", "d2+ =0 Inf 1 -> Inf i", "d2+ =0 0 0 -> -0",
	} {
		if _, err := table.check(row); err == nil {
			t.Errorf("accepted %q", row)
		}
	}
}

func TestPythonPowerTolerance(t *testing.T) {
	ctx := Context{Precision: 3}
	for _, tt := range []struct {
		got, want string
		close     bool
	}{
		{"1.24e20", "1.23e20", true},
		{"1.25e20", "1.23e20", false},
		{"1.24e-20", "1.23e-20", true},
		{"1.25e-20", "1.23e-20", false},
		{"-1.23", "1.23", false},
		{"1.20", "1.2", false},
		{"NaN", "1.23", false},
	} {
		got, _ := pyNumber(tt.got)
		want, _ := pyNumber(tt.want)
		if pyPowerClose(got, want, ctx) != tt.close {
			t.Errorf("%s and %s: want within one ulp = %t", tt.got, tt.want, tt.close)
		}
	}
	table := pyTable{"power", "pow", 2}
	if result, err := table.check("d3pow =0 2 0.5 -> 1.42 xr"); err != nil || result != pyTolerated {
		t.Errorf("expected a counted one-ulp difference, result=%v err=%v", result, err)
	}
	for _, row := range []string{"d3pow =0 2 3 -> 9", "d3pow =0 2 3 -> 8.01 xr",
		"d3pow =0 2 0.5 -> 1.43 xr", "d3pow =0 2 0.5 -> 1.42"} {
		if _, err := table.check(row); err == nil {
			t.Errorf("accepted %s", row)
		}
	}
}

func TestPythonSpecialResults(t *testing.T) {
	for _, tt := range []struct {
		got, want string
		match     bool
	}{
		{"NaN42", "NaN42", true},
		{"NaN42", "NaN41", false},
		{"NaN20", "NaN", false},
		{"-NaN42", "NaN42", false},
		{"sNaN42", "NaN42", false},
		{"Inf", "NaN", false},
		{"Inf", "-Inf", false},
	} {
		got, _ := pyNumber(tt.got)
		want, _ := pyNumber(tt.want)
		if pyValueEqual(got, want) != tt.match {
			t.Errorf("%s and %s: want match = %t", tt.got, tt.want, tt.match)
		}
	}
}

func TestPythonTableIntegrity(t *testing.T) {
	compress := func(s string) []byte {
		var b bytes.Buffer
		w := gzip.NewWriter(&b)
		if _, err := w.Write([]byte(s)); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	table := pyTable{"comparison", "qC", 2}
	const valid = "d2qC =0 3 2 -> 1\n"
	const undefined = "d2qC =0 NaN 2 -> NaN\n"
	corrupt := compress(valid)
	corrupt[len(corrupt)-1] ^= 1
	for _, data := range [][]byte{nil, compress(""), compress(undefined), corrupt, compress(strings.Repeat("X", 1<<20))} {
		if _, err := table.run(bytes.NewReader(data)); err == nil {
			t.Errorf("accepted invalid or empty table of %d bytes", len(data))
		}
	}
	data := compress(valid + undefined + strings.Repeat("d2qC =0 3 2 -> -1\n", 10))
	stats, err := table.run(bytes.NewReader(data))
	if err != nil || stats.checked != 11 || stats.failed != 10 || stats.failuresByMode[ToNearestEven.String()] != 10 || stats.skipped != 1 || len(stats.details) != pyDetailLimit {
		t.Fatalf("unexpected stats %+v, error %v", stats, err)
	}
}
