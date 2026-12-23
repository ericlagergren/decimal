package decimal

import (
	"math/big"
	"strconv"
	"testing"
)

func TestSetFloatBinaryScale(t *testing.T) {
	z := New(-12345, 2)
	for _, s := range []string{"1", "-3", "16", "18446744073709551615", "-18446744073709551617", "123456789012345678901234567890123456789012345678901234567890"} {
		v, _ := new(big.Int).SetString(s, 10)
		for _, exp := range []int{-4096, -1074, -65, -64, -53, -5, -4, -1, 0, 7, 128} {
			f := new(big.Float).SetPrec(256).SetInt(v)
			f.SetMantExp(f, exp)
			want, _ := f.Rat(nil)
			scale := want.Denom().BitLen() - 1
			z.SetFloat(f)
			if !z.IsFinite() || z.Scale() != scale || z.Rat(nil).Cmp(want) != 0 || z.Context.Conditions != 0 {
				t.Fatalf("SetFloat(%s * 2^%d) = %.32s with scale %d, want scale %d", s, exp, z.String(), z.Scale(), scale)
			}
			if after, _ := f.Rat(nil); after.Cmp(want) != 0 || f.Prec() != 256 {
				t.Fatal("SetFloat changed the source")
			}
		}
	}
}

func TestSetFloatUnrepresentableScale(t *testing.T) {
	if strconv.IntSize != 32 {
		t.Skip("all big.Float scales fit in a 64-bit int")
	}
	x := new(big.Float).SetMantExp(big.NewFloat(1), big.MinExp)
	z := new(Big).SetFloat(x)
	if !z.IsNaN(1) || z.Context.Conditions != InsufficientStorage {
		t.Fatalf("expected insufficient storage, got %s (%v)", z, z.Context.Conditions)
	}
}

func BenchmarkSetFloatBinaryScale(b *testing.B) {
	for _, k := range []int{0, 1, 53, 256, 1074, 4096} {
		b.Run(strconv.Itoa(k), func(b *testing.B) {
			x := new(big.Float).SetMantExp(big.NewFloat(3), -k)
			var z Big
			z.SetFloat(x)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				z.SetFloat(x)
			}
		})
	}
}
