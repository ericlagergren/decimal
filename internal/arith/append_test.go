package arith

import (
	"math/big"
	"math/rand"
	"testing"
)

func TestAppendBig(t *testing.T) {
	check := func(x *big.Int) {
		t.Helper()
		if got, want := string(AppendBig([]byte("ab"), x)), "ab"+x.String(); got != want {
			t.Fatalf("got %s, want %s", got, want)
		}
	}
	// Powers of ten and of two, and their neighbors, past both ends of the
	// range that AppendBig handles itself.
	for _, base := range []int64{2, 10} {
		x := big.NewInt(1)
		for x.BitLen() <= (maxAppendWords+2)*64 {
			for d := int64(-1); d <= 1; d++ {
				check(new(big.Int).Add(x, big.NewInt(d)))
			}
			x.Mul(x, big.NewInt(base))
		}
	}
	r := rand.New(rand.NewSource(1))
	for i := 0; i < 2000; i++ {
		limit := new(big.Int).Lsh(big.NewInt(1), uint(r.Intn(2500)))
		check(limit.Rand(r, limit))
	}
}

func BenchmarkAppendBig(b *testing.B) {
	x := new(big.Int).Exp(big.NewInt(7), big.NewInt(40), nil) // 34 digits
	buf := make([]byte, 0, 64)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		AppendBig(buf, x)
	}
}
