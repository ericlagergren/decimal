package decimal_test

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/ericlagergren/decimal/v4/dectest"
)

// TestDecTests runs the external General Decimal Arithmetic corpus.
func TestDecTests(t *testing.T) {
	path := filepath.Join("testdata", "dectest")
	entries, err := os.ReadDir(path)
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, e := range entries {
		if filepath.Ext(e.Name()) == ".decTest" {
			files = append(files, e.Name())
		}
	}
	required := os.Getenv("DECIMAL_REQUIRE_FIXTURES") == "1"
	if len(files) == 0 && !required {
		t.Skip("external corpus absent, run bash testdata/dectest/generate.bash")
	}
	// The pinned archive includes four index files.
	if required && len(files) != 144 {
		t.Fatalf("found %d .decTest files, expected 144 from testdata/dectest/generate.bash", len(files))
	}
	var checked, skipped, visited int
	for _, name := range files {
		t.Run(name, func(t *testing.T) {
			n, skip := dectest.TestFile(t, filepath.Join(path, name))
			visited++
			checked += n
			skipped += skip
		})
	}
	t.Logf("GDA totals: %d files, %d checked, %d skipped", visited, checked, skipped)
	// Focused -run selections may visit only part of the corpus.
	// Some decTest exponent bounds exceed the 32-bit implementation.
	if required && visited == len(files) && strconv.IntSize == 64 && !completeGDA(checked, skipped) {
		t.Errorf("GDA 2.62 requires %d checked records and zero skips, got %d checked and %d skipped", gdaRecords, checked, skipped)
	}
}

const gdaRecords = 65127

func completeGDA(checked, skipped int) bool {
	return checked == gdaRecords && skipped == 0
}

func TestGDARecordCount(t *testing.T) {
	for _, tc := range []struct {
		checked, skipped int
		want             bool
	}{
		{65127, 0, true}, {65126, 0, false}, {65126, 1, false}, {65127, 1, false}, {65128, 0, false},
	} {
		if completeGDA(tc.checked, tc.skipped) != tc.want {
			t.Errorf("%d checked, %d skipped: expected complete=%t", tc.checked, tc.skipped, tc.want)
		}
	}
}
