package decimal

import (
	"math"
	"math/big"
	"math/rand"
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
		{"-12345e6", true}, {"1e19", true}, {"1e20", true},
		{"1844674407370955161e1", false}, {"1844674407370955162e1", false},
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

func TestFloat64CompactAndWide(t *testing.T) {
	rng := rand.New(rand.NewSource(30))
	var z Big
	for i := 0; i < 1000; i++ {
		// Check the fast path and overflows against a single exact rational conversion.
		m := rng.Uint64() >> uint(rng.Intn(64))
		n := rng.Intn(22)
		z.SetUint64(m).SetScale(-n).SetSignbit(i%2 == 0 && m != 0)
		f, exact := z.Float64()
		want, ok := z.Rat(nil).Float64()
		if math.Float64bits(f) != math.Float64bits(want) || exact != ok {
			t.Fatalf("%v gave %g (%t), want %g (%t)", &z, f, exact, want, ok)
		}

		// Reuse the destination across both compact and inflated inputs.
		v := math.Ldexp(float64(rng.Int63n(1<<40)-(1<<39)), rng.Intn(85)-45)
		if i%2 == 0 {
			v = math.Float64frombits(rng.Uint64())
		}
		if math.IsInf(v, 0) || math.IsNaN(v) {
			continue
		}
		z.SetFloat64(v)
		if z.Signbit() != math.Signbit(v) || z.Rat(nil).Cmp(new(big.Rat).SetFloat64(v)) != 0 {
			t.Fatalf("SetFloat64(%g) = %v", v, &z)
		}
	}
}

func BenchmarkFloat64(b *testing.B) {
	for _, s := range []string{"12345", "12345e6", "123.45", "12345e30"} {
		x, _ := new(Big).SetString(s)
		b.Run(s, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				x.Float64()
			}
		})
	}
}

func BenchmarkSetFloat64(b *testing.B) {
	for _, v := range []float64{123.125, 123, 0.1} {
		b.Run(strconv.FormatFloat(v, 'g', -1, 64), func(b *testing.B) {
			var z Big
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				z.SetFloat64(v)
			}
		})
	}
}
