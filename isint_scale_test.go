package decimal

import (
	"math/big"
	"strconv"
	"testing"
)

func TestIsIntScaledCoefficient(t *testing.T) {
	for _, k := range []int{1, 2, 8, 9, 10, 18, 19, 20, 21, 63, 64, 65, 128, 1024} {
		ten := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(k)), nil)
		for _, delta := range []*big.Int{
			big.NewInt(0), big.NewInt(1), big.NewInt(-2),
			new(big.Int).Lsh(big.NewInt(1), uint(k)), // enough twos, too few fives
			new(big.Int).Exp(big.NewInt(5), big.NewInt(int64(k)), nil),
		} {
			v := new(big.Int).Add(ten, delta)
			for _, scale := range []int{1, k, k + 1} {
				for _, neg := range []bool{false, true} {
					if neg {
						v.Neg(v)
					}
					x := new(Big).SetBigMantScale(v, scale)
					before := x.String()
					want := new(big.Rat).SetFrac(v, new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)).IsInt()
					if x.IsInt() != want || x.String() != before || x.Context.Conditions != 0 {
						t.Fatalf("IsInt mutated input or disagreed with big.Rat for %s", before)
					}
					if neg {
						v.Neg(v)
					}
				}
			}
		}
	}
}

var isIntResult bool

func BenchmarkIsIntScale(b *testing.B) {
	for _, k := range []int{2, 16, 128, 1024, 4096} {
		v := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(k)), nil)
		for _, tc := range []struct {
			name  string
			coeff *big.Int
			scale int
		}{
			{"full", v, k},
			{"short", v, 1},
			{"fraction", new(big.Int).Add(v, big.NewInt(2)), k},
		} {
			b.Run(tc.name+"/"+strconv.Itoa(k), func(b *testing.B) {
				x := new(Big).SetBigMantScale(tc.coeff, tc.scale)
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					isIntResult = x.IsInt()
				}
			})
		}
	}
}
