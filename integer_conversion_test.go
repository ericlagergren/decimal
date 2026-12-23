package decimal

import (
	"math"
	"testing"
)

func TestTruncateSmallDecimals(t *testing.T) {
	for _, s := range []string{"1e-20", "18446744073709551614e-20", "18446744073709551615e-20", "100000000000000000000e-21", "0e999999"} {
		x, ok := new(Big).SetString(s)
		if !ok {
			t.Fatal(s)
		}
		if n, ok := x.Int64(); n != 0 || !ok {
			t.Errorf("Int64(%s) = (%d, %t)", s, n, ok)
		}
		if n, ok := x.Uint64(); n != 0 || !ok {
			t.Errorf("Uint64(%s) = (%d, %t)", s, n, ok)
		}
		x.SetSignbit(true)
		if n, ok := x.Int64(); n != 0 || !ok {
			t.Errorf("Int64(-%s) = (%d, %t)", s, n, ok)
		}
	}
}

func TestMantissaBoundary(t *testing.T) {
	for _, s := range []string{"18446744073709551615", "-184467440737095516.15"} {
		x, _ := new(Big).SetString(s)
		if n, ok := x.Mantissa(); !ok || n != math.MaxUint64 {
			t.Errorf("Mantissa(%s) = (%d, %t)", s, n, ok)
		}
	}
	for _, s := range []string{"18446744073709551616", "NaN", "Infinity"} {
		x, _ := new(Big).SetString(s)
		if _, ok := x.Mantissa(); ok {
			t.Errorf("Mantissa(%s) succeeded", s)
		}
	}
}

func TestIntegerRangeAfterScaling(t *testing.T) {
	for _, tc := range []struct {
		s                string
		signed, unsigned bool
	}{
		{"9223372036854775807.9", true, true},
		{"9223372036854775808", false, true},
		{"-9223372036854775808.9", true, false},
		{"18446744073709551615.9", false, true},
		{"18446744073709551616", false, false},
		{"18446744073709551616e100", false, false},
	} {
		x, _ := new(Big).SetString(tc.s)
		if _, ok := x.Int64(); ok != tc.signed {
			t.Errorf("Int64(%s) ok = %t", tc.s, ok)
		}
		if _, ok := x.Uint64(); ok != tc.unsigned {
			t.Errorf("Uint64(%s) ok = %t", tc.s, ok)
		}
	}
}
