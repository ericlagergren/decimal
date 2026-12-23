package decimal

import (
	"math/big"
	"strconv"
	"testing"
)

func TestLog10PowerCoefficient(t *testing.T) {
	for _, n := range []int{19, 20, 21, 63, 64, 65, 256, 2048} {
		pow := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
		for _, scale := range []int{-3, 0, n, n + 2} {
			x := new(Big).SetBigMantScale(pow, scale)
			Context64.Log10(x, x)
			if x.String() != strconv.Itoa(n-scale) || x.Context.Conditions != 0 {
				t.Errorf("Log10(10^%d with scale %d) = %s (%v)", n, scale, x, x.Context.Conditions)
			}
		}
		// 3*10^n has the same number of digits and factors of two.
		x := new(Big).SetBigMantScale(new(big.Int).Mul(pow, big.NewInt(3)), n)
		z := Context64.Log10(new(Big), x)
		if z.String() != "0.4771212547196624" || z.Context.Conditions != Inexact|Rounded {
			t.Errorf("Log10(3 with scale %d) = %s (%v)", n, z, z.Context.Conditions)
		}
	}
}

func BenchmarkLog10PowerCoefficient(b *testing.B) {
	for _, n := range []int{32, 256, 1024, 4096} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			pow := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
			x := new(Big).SetBigMantScale(pow, 0)
			var z Big
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				Context64.Log10(&z, x)
			}
		})
	}
}
