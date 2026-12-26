package fuzz

import (
	"github.com/ericlagergren/decimal/v4"
	"testing"
)

var seeds = []string{"0", "-0.000", "1.000", "-0E+99", "1e-100", "3.141592653589793238462643383279", "18446744073709551615", "Inf", "-Infinity", "NaN42", "-sNaN17"}

func TestRoundTripSeeds(t *testing.T) {
	for _, s := range seeds {
		if Fuzz([]byte(s)) != 1 {
			t.Errorf("unexpected rejection of %q", s)
		}
	}
	for _, s := range []string{"", "-", "bad", "1..2", "1.23e+?", "NaN12X", "1\x002"} {
		if Fuzz([]byte(s)) != 0 {
			t.Errorf("unexpected acceptance of %q", s)
		}
	}
}
func TestRoundTripRepresentation(t *testing.T) {
	for _, pair := range [][2]string{{"NaN1", "NaN2"}, {"NaN3", "sNaN3"}, {"NaN", "1"}, {"0", "-0"}, {"1.0", "1.00"}, {"-Inf", "Inf"}} {
		x, _ := new(decimal.Big).SetString(pair[0])
		y, _ := new(decimal.Big).SetString(pair[1])
		if same(x, y) || same(y, x) {
			t.Errorf("matched %s and %s", x, y)
		}
	}
}
