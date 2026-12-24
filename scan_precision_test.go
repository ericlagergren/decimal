package decimal

import (
	"math/big"
	"strings"
	"testing"
)

func TestScanLargePrecision(t *testing.T) {
	// Exercise both sides of the reserved compact value, leading and
	// trailing zeros, a decimal point, an exponent and a reused receiver.
	var z Big
	for _, tc := range []struct {
		input, coeff string
		scale        int
	}{
		{"00018446744073709551614", "18446744073709551614", 0},
		{"00018446744073709551615", "18446744073709551615", 0},
		{"00018446744073709551616", "18446744073709551616", 0},
		{"-000.0001844674407370955161500e+4", "-1844674407370955161500", 21},
		{"000123456789012345678901.000", "123456789012345678901000", 3},
		{"0." + strings.Repeat("0", 300) + strings.Repeat("7", 20000), strings.Repeat("7", 20000), 20300},
		{"000.000", "0", 3},
	} {
		if _, ok := z.SetString(tc.input); !ok || !z.IsFinite() {
			t.Fatalf("failed to parse %.32s", tc.input)
		}
		_, neg, raw, _ := composeParts(&z)
		got := new(big.Int).SetBytes(raw)
		if neg {
			got.Neg(got)
		}
		wantPrecision := len(strings.TrimPrefix(tc.coeff, "-"))
		if got.String() != tc.coeff || z.Precision() != wantPrecision || z.Scale() != tc.scale || z.Context.Conditions != 0 {
			t.Errorf("input %.32s: coefficient=%.32s precision=%d scale=%d flags=%v", tc.input, got.String(), z.Precision(), z.Scale(), z.Context.Conditions)
		}
	}
}

// Use -benchtime=1x -count=1 in a fresh process to include cold caches.
func BenchmarkScanLongCoefficient(b *testing.B) {
	s := strings.Repeat("7", 20000)
	var z Big
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		z.SetString(s)
	}
	if z.Precision() != len(s) {
		b.Fatal(z.Precision())
	}
}
