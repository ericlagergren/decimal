package decimal

import (
	"math/big"
	"math/rand"
	"strconv"
	"testing"
)

func TestScaledRemainder(t *testing.T) {
	rng := rand.New(rand.NewSource(77))
	for i := 0; i < 1000; i++ {
		a, d := rng.Uint64(), rng.Uint64()|1
		switch i % 5 {
		case 0:
			d = 10 // negative zero
		case 1:
			d = 1
		case 2:
			d = ^uint64(0) - 1
		}
		shift := 20 + rng.Intn(256)
		x := new(Big).SetUint64(a).SetScale(2 - shift).SetSignbit(true)
		y := new(Big).SetUint64(d).SetScale(2).SetSignbit(i%2 == 0)
		w := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(shift)), nil)
		w.Mul(w, new(big.Int).SetUint64(a)).Rem(w, new(big.Int).SetUint64(d))
		want := new(Big).SetBigMantScale(w, 2).SetSignbit(true)
		z := []*Big{x, y, new(Big)}[i%3]
		ContextUnlimited.Rem(z, x, y)
		if z.CmpTotal(want) != 0 || z.Context.Conditions != 0 {
			t.Fatalf("a=%d d=%d shift=%d got %s want %s", a, d, shift, z, want)
		}
	}
}

// If the adjusted exponents differ by the precision, the quotient can
// have either p or p+1 digits.
func TestScaledRemainderPrecision(t *testing.T) {
	for _, tc := range []struct {
		x     int64
		want  string
		flags Condition
	}{
		{1, "4", 0},
		{7, "NaN", DivisionImpossible},
	} {
		var z Big
		Context128.Rem(&z, New(tc.x, -34), New(7, 0))
		if z.String() != tc.want || z.Context.Conditions != tc.flags {
			t.Fatalf("%dE+34 %% 7: got %v (%v), want %s (%v)", tc.x, &z, z.Context.Conditions, tc.want, tc.flags)
		}
	}
}

func BenchmarkScaledRemainder(b *testing.B) {
	for _, shift := range []int{2, 34, 1000, 100000} {
		x, y := New(-1, -shift), New(7, 0)
		b.Run(strconv.Itoa(shift), func(b *testing.B) {
			var z Big
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				ContextUnlimited.Rem(&z, x, y)
			}
		})
	}
}
