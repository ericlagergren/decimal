package arith

import (
	"fmt"
	"math/big"
	"math/rand"
	"testing"
)

func TestSqrtRem(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	check := func(n *big.Int) {
		if n.Sign() <= 0 {
			return
		}
		var s, rem, want, sq big.Int
		SqrtRem(&s, &rem, n)
		want.Sqrt(n)
		sq.Sub(n, sq.Mul(&want, &want))
		if s.Cmp(&want) != 0 || rem.Cmp(&sq) != 0 {
			t.Fatalf("SqrtRem(%s) = %s, %s; want %s, %s", n, &s, &rem, &want, &sq)
		}
		if sq.Sign() == 0 && NotSquare(n) {
			t.Fatalf("NotSquare(%s) = true", n)
		}
	}
	one := big.NewInt(1)
	for nbits := uint(1); nbits < 1200; nbits++ {
		pow := new(big.Int).Lsh(one, nbits)
		for i := 0; i < 20; i++ {
			// Values next to squares and powers of two reach the corrections.
			n := new(big.Int).Rand(r, pow)
			check(n)
			n.Mul(n, n)
			for d := int64(-1); d <= 1; d++ {
				check(new(big.Int).Add(n, big.NewInt(d)))
				check(new(big.Int).Add(pow, big.NewInt(d)))
			}
		}
	}
	for x := int64(0); x < 100000; x++ {
		n := big.NewInt(x * x)
		if NotSquare(n) {
			t.Fatalf("NotSquare(%d) = true", x*x)
		}
		check(n)
		check(n.Add(n, one))
	}
}

func BenchmarkSqrtRem(b *testing.B) {
	for _, nbits := range []uint{100, 200, 1000, 10000} {
		n := new(big.Int).Rand(rand.New(rand.NewSource(1)), new(big.Int).Lsh(big.NewInt(1), nbits))
		b.Run(fmt.Sprint(nbits), func(b *testing.B) {
			b.ReportAllocs()
			var s, r big.Int
			for i := 0; i < b.N; i++ {
				SqrtRem(&s, &r, n)
			}
		})
		b.Run(fmt.Sprint("std", nbits), func(b *testing.B) {
			b.ReportAllocs()
			var s big.Int
			for i := 0; i < b.N; i++ {
				s.Sqrt(n)
			}
		})
	}
}
