package arith

import (
	"math/big"
	"math/rand"
	"strings"
	"testing"
)

func TestSetDigits(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	lengths := []int{1, 2, 20, 100000}
	for i := 1; i <= 9; i++ {
		lengths = append(lengths, i*digitChunk-1, i*digitChunk, i*digitChunk+1)
	}
	for _, n := range lengths {
		random := make([]byte, n)
		for i := range random {
			random[i] = byte('0' + r.Intn(10))
		}
		for _, s := range []string{
			string(random),
			strings.Repeat("9", n),
			"1" + strings.Repeat("0", n-1),
			strings.Repeat("0", n-1) + "1",
			strings.Repeat("0", n),
		} {
			want, _ := new(big.Int).SetString(s, 10)
			// The previous value of z must not matter.
			if got := SetDigits(new(big.Int).Lsh(want, 70), []byte(s)); got.Cmp(want) != 0 {
				t.Fatalf("%d digits, %.10s…: wrong result", n, s)
			}
		}
	}
}

func BenchmarkSetDigits(b *testing.B) {
	digits := []byte(strings.Repeat("7", 100000))
	var z big.Int
	for i := 0; i < b.N; i++ {
		SetDigits(&z, digits)
	}
}
