package decimal

import (
	"math"
	"math/big"
	"strconv"
	"testing"
)

func TestFloat64RoundedAndExact(t *testing.T) {
	for _, tc := range []struct {
		s     string
		exact bool
	}{
		{"0", true}, {"-0", true}, {"-0.125", true}, {"0.1", false},
		{"6190.000000000000", true}, {"9007199254740993", false}, {"9007199254740994", true},
		{"18014398509481986", false}, {"18446744073709551616", true},
		{"18446744073709551617", false}, {"90071992547409930e-1", false},
		{"1.00000000000000011102230246251565404236316680908203125", false},
		{"1.00000000000000011102230246251565404236316680908203126", false},
		{"1e-309", false}, {"-5e-324", false}, {"-1e-9999999", false},
		{"1e300", false}, {"1e309", false}, {"-1e9999999", false},
		{"Infinity", true}, {"-Infinity", true},
	} {
		x, ok := new(Big).SetString(tc.s)
		if !ok {
			t.Fatal(tc.s)
		}
		got, exact := x.Float64()
		want, _ := strconv.ParseFloat(tc.s, 64)
		if math.Float64bits(got) != math.Float64bits(want) || exact != tc.exact {
			t.Errorf("%s: got (%g, %t), want (%g, %t)", tc.s, got, exact, want, tc.exact)
		}
	}
}

func TestFloat64ExactRoundTrip(t *testing.T) {
	for _, f := range []float64{math.SmallestNonzeroFloat64, -math.SmallestNonzeroFloat64, math.MaxFloat64, 0.1, math.Pi} {
		x := new(Big).SetFloat64(f)
		if got, ok := x.Float64(); !ok || got != f {
			t.Errorf("round trip of %g: got (%g, %t)", f, got, ok)
		}
	}
}

func TestBigFloatSignedAndReused(t *testing.T) {
	z := New(-123, 2)
	for _, f := range []float64{math.Inf(1), 0, math.Inf(-1), math.Copysign(0, -1), 0} {
		z.SetFloat(big.NewFloat(f))
		if z.Signbit() != math.Signbit(f) || f == 0 && (!z.IsFinite() || z.Scale() != 0) {
			t.Errorf("SetFloat(%g) = %s", f, z)
		}
		got, _ := z.Float(nil).Float64()
		if math.Float64bits(got) != math.Float64bits(f) {
			t.Errorf("Float round trip of %g: got %g", f, got)
		}
	}
	// MaxUint64 is the sentinel for a coefficient stored in a big.Int.
	z.SetFloat(new(big.Float).SetUint64(math.MaxUint64))
	if got := z.Int(nil); got.Cmp(new(big.Int).SetUint64(math.MaxUint64)) != 0 {
		t.Errorf("SetFloat(MaxUint64) = %s", got)
	}
}
