package decimal_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ericlagergren/decimal/dectest"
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
	for _, name := range files {
		t.Run(name, func(t *testing.T) {
			dectest.Test(t, filepath.Join(path, name))
		})
	}
}
