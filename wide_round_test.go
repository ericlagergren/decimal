package decimal

import (
	"math"
	"math/big"
	"strconv"
	"testing"
)

// Round q*10^k+r at the precision of q. The expected increment depends
// only on the rounding mode, sign, last retained digit and position relative to halfway.
func TestRoundWideCoefficient(t *testing.T) {
	for _, tc := range []struct {
		q uint64
		k int
	}{
		{1234567890123456, 5}, {1234567890123457, 16}, {9999999999999999, 19},
		{math.MaxUint64 - 2, 19}, {math.MaxUint64 - 1, 19}, {math.MaxUint64, 19},
		{1234567890123456789, 20}, {9999999999999999999, 21},
	} {
		d := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(tc.k)), nil)
		p := len(strconv.FormatUint(tc.q, 10))
		for _, side := range []int64{-1, 0, 1} {
			v := new(big.Int).Mul(new(big.Int).SetUint64(tc.q), d)
			v.Add(v, new(big.Int).Rsh(d, 1))
			v.Add(v, big.NewInt(side))
			for _, neg := range []bool{false, true} {
				for mode := ToNearestEven; mode <= Round05Up; mode++ {
					inc := false
					switch mode {
					case Round05Up:
						inc = tc.q%10 == 0 || tc.q%10 == 5
					case ToNearestEven:
						inc = side > 0 || side == 0 && tc.q%2 == 1
					case ToNearestAway:
						inc = side >= 0
					case ToNearestTowardZero:
						inc = side > 0
					case AwayFromZero:
						inc = true
					case ToPositiveInf:
						inc = !neg
					case ToNegativeInf:
						inc = neg
					}
					want := new(big.Int).SetUint64(tc.q)
					if inc {
						want.Add(want, big.NewInt(1))
					}
					scale := 0
					if len(want.String()) > p {
						want.Quo(want, big.NewInt(10))
						scale--
					}
					z := new(Big).SetBigMantScale(v, tc.k).SetSignbit(neg)
					z.Context.Conditions = Clamped
					c := Context{Precision: p, RoundingMode: mode}
					c.Round(z)
					expected := new(Big).SetBigMantScale(want, scale).SetSignbit(neg)
					if z.Cmp(expected) != 0 || z.Scale() != scale || z.Precision() != p || z.Context.Conditions != Clamped|Rounded|Inexact {
						t.Fatalf("%+v neg=%t side=%d mode=%v: got %s (%v), want %s", tc, neg, side, mode, z, z.Context.Conditions, expected)
					}
				}
			}
		}
	}
}

func BenchmarkRoundProduct(b *testing.B) {
	for _, tc := range []struct {
		name string
		a, d int64
		prec int
	}{
		{"compact", 12345, 6789, 16},
		{"wide", 1234567890123456, 9876543210987654, 16},
		{"exact", 1000000000000000, 2000000000000000, 16},
		{"fallback", 1234567890123456789, 987654321098765432, 10},
	} {
		b.Run(tc.name, func(b *testing.B) {
			x, y := New(tc.a, 0), New(tc.d, 0)
			c := Context{Precision: tc.prec}
			var z Big
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				c.Mul(&z, x, y)
			}
		})
	}
}
