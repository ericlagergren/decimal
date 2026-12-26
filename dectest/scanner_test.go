package dectest

import (
	"errors"
	"github.com/ericlagergren/decimal/v4"
	"io"
	"strings"
	"testing"
)

func TestQuotedOperands(t *testing.T) {
	for _, tc := range []struct{ field, want string }{
		{"'1..2'", "1..2"}, {"''", ""}, {"' 1 '", " 1 "}, {"'--1'", "--1"}, {"'1E''1'", "1E'1"}, {`"1E""1"`, `1E"1`}, {"'a -> b'", "a -> b"}, {"'->'", "->"},
	} {
		s := NewScanner(strings.NewReader("basx500 toSci " + tc.field + " -> NaN Conversion_syntax -- comment"))
		if !s.Scan() {
			t.Errorf("%s: case lost: %v", tc.field, s.Err())
			continue
		}
		c := s.Case()
		if c.ID != "basx500" || len(c.Inputs) != 1 || string(c.Inputs[0]) != tc.want || c.Output != "NaN" || c.Conditions != decimal.ConversionSyntax {
			t.Errorf("%s: got %#v", tc.field, c)
		}
	}
}
func TestScannerDirectives(t *testing.T) {
	s := NewScanner(strings.NewReader("-- header\r\nversion: 2.62\r\n  precision: 3\r\nMAXEXPONENT: 12\nminExponent: -9\nrounding: floor\nclamp: 1\naddx0001 add '1' 2 -> '3'\nclamp: 0\nprecision: 7\naddx0002 ADD 2 3 -> 5"))
	if !s.Scan() {
		t.Fatalf("first case: %v", s.Err())
	}
	a := s.Case()
	if !s.Scan() {
		t.Fatalf("second case: %v", s.Err())
	}
	b := s.Case()
	if a.Prec != 3 || b.Prec != 7 || !a.Clamp || b.Clamp || b.Mode != decimal.ToNegativeInf || b.MinScale != -9 || b.MaxScale != 12 || b.Op != OpAdd || a.Output != "3" {
		t.Fatalf("first=%#v, second=%#v", a, b)
	}
	if s.Scan() || s.Err() != nil {
		t.Fatalf("end: %v", s.Err())
	}
}
func TestScannerMalformed(t *testing.T) {
	for _, line := range []string{"precision: xyz", "clamp: 3", "precision: 1 extra", "basx500 toSci 'bad -> NaN", "addx999 add 1 2 ->", "addx999 add 1 2 3", "addx999 add 1 2 -> 3 typo", "addx999 invalid 1 -> 1"} {
		s := NewScanner(strings.NewReader("-- preamble\n" + line + "\naddx001 add 1 2 -> 3\n"))
		if s.Scan() || s.Err() == nil || !strings.Contains(s.Err().Error(), "line 2") || s.Scan() {
			t.Errorf("%q: expected permanent line 2 error, got %v", line, s.Err())
		}
	}
}

type scannerFailure struct{ err error }

func (r scannerFailure) Read([]byte) (int, error) { return 0, r.err }
func TestScannerReadError(t *testing.T) {
	fail := errors.New("reader failure")
	s := NewScanner(io.MultiReader(strings.NewReader("addx001 add 1 2 -> 3\n"), scannerFailure{fail}))
	if !s.Scan() || s.Scan() || !errors.Is(s.Err(), fail) {
		t.Fatalf("lost reader error: %v", s.Err())
	}
}
