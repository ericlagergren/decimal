package decimal

import (
	"math/big"
	"math/rand"
	"strings"
	"sync"
	"testing"
)

func randCoef(r *rand.Rand, digits int) *big.Int {
	b := make([]byte, digits)
	for i := range b {
		b[i] = byte('0' + r.Intn(10))
	}
	b[0] = byte('1' + r.Intn(9))
	x, _ := new(big.Int).SetString(string(b), 10)
	return x
}

func pow10(n int) *big.Int {
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
}

// Reduce must remove exactly the trailing zeros that the exponent limit allows.
func TestReduceTrailingZeros(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for _, zeros := range []int{0, 1, 18, 19, 20, 37, 38, 39, 76, 77, 128, 300, 1000} {
		for _, digits := range []int{1, 19, 20, 40, 200} {
			for _, twos := range []uint{0, 1, 70, 400} {
				// Extra factors of two do not make extra zeros.
				coef := randCoef(r, digits)
				coef.Lsh(coef, twos)
				if new(big.Int).Rem(coef, big.NewInt(5)).Sign() == 0 {
					coef.Add(coef, big.NewInt(2))
				}
				v := new(big.Int).Mul(coef, pow10(zeros))
				for _, limit := range []int{0, 1, zeros / 2, zeros, zeros + 5} {
					z := new(Big).SetBigMantScale(v, 0)
					ContextUnlimited.reduceTo(z, limit)
					// The coefficient itself can end in zeros only if it is
					// a multiple of ten, which the adjustment rules out.
					want := min(zeros, limit)
					rest := new(big.Int).Mul(coef, pow10(zeros-want))
					if z.exp != want || z.Precision() != len(rest.String()) || z.Int(nil).Cmp(v) != 0 {
						t.Fatalf("%d digits, 2^%d, %d zeros, limit %d: exp=%d precision=%d", digits, twos, zeros, limit, z.exp, z.Precision())
					}
				}
			}
		}
	}
}

// Rounding a coefficient of several words must agree with the integer quotient
// and remainder, also when only the lowest digits break a tie.
func TestRoundSeveralWords(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for i := 0; i < 20000; i++ {
		keep, drop := 1+r.Intn(100), 1+r.Intn(60)
		q := randCoef(r, keep)
		if r.Intn(4) == 0 {
			q.Sub(pow10(keep), big.NewInt(1)) // the increment carries
		}
		d := pow10(drop)
		half := new(big.Int).Rsh(d, 1)
		rem := new(big.Int)
		switch r.Intn(5) {
		case 0:
			rem.Rand(r, d)
		case 1:
			rem.Set(half)
		case 2:
			rem.Add(half, big.NewInt(1))
		case 3:
			rem.Sub(half, big.NewInt(1))
		}
		if rem.Cmp(d) >= 0 {
			rem.SetInt64(0)
		}
		neg := r.Intn(2) == 0
		mode := RoundingMode(r.Intn(int(unnecessary)))

		x := new(big.Int).Mul(q, d)
		z := new(Big).SetBigMantScale(x.Add(x, rem), 0).SetSignbit(neg)
		Context{Precision: keep, RoundingMode: mode}.Round(z)

		want, exp := new(big.Int).Set(q), drop
		cond := Rounded
		if rem.Sign() != 0 {
			cond |= Inexact
			if mode.needsIncBig(q, rem.Cmp(half), !neg) {
				want.Add(want, big.NewInt(1))
				if want.Cmp(pow10(keep)) == 0 {
					want.Quo(want, big.NewInt(10))
					exp++
				}
			}
		}
		got := new(Big).Copy(z)
		got.exp = 0
		if got.Int(nil).CmpAbs(want) != 0 || z.exp != exp || z.Precision() != keep || z.Signbit() != neg || z.Context.Conditions != cond {
			t.Fatalf("%dE%d rem=%d neg=%t %s: got %s (%s)", q, drop, rem, neg, mode, z, z.Context.Conditions)
		}
	}
}

// Sums whose shifted operand needs two words, including results next to the
// value that marks an inflated coefficient.
func TestAddTwoWords(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	check := func(x, y uint64, shift int, neg bool) {
		t.Helper()
		a := new(Big).SetUint64(x)
		a.exp = shift
		b := new(Big).SetUint64(y).SetSignbit(neg)
		z := ContextUnlimited.Add(new(Big), a, b)
		want := new(big.Int).Mul(new(big.Int).SetUint64(x), pow10(shift))
		if yb := new(big.Int).SetUint64(y); neg {
			want.Sub(want, yb)
		} else {
			want.Add(want, yb)
		}
		if z.Int(nil).Cmp(want) != 0 || z.Precision() != len(want.String()) || z.isCompact() != (want.IsUint64() && want.Uint64() != 1<<64-1) {
			t.Fatalf("%dE%d + %d (neg=%t): got %s, want %d", x, shift, y, neg, z, want)
		}
	}
	for y := uint64(4); y <= 6; y++ {
		check(1844674407370955162, y, 1, true) // 2^64-2 to 2^64
	}
	for i := 0; i < 20000; i++ {
		x := r.Uint64()>>uint(r.Intn(60)) | 1
		shift := 1 + r.Intn(19)
		if bits := new(big.Int).Mul(new(big.Int).SetUint64(x), pow10(shift)).BitLen(); bits <= 64 {
			continue
		}
		check(x, r.Uint64()>>uint(r.Intn(64)), shift, r.Intn(2) == 0)
	}
}

// Comparisons scale one operand in shared scratch space. They must neither
// modify the operands nor disturb each other.
func TestCmpScaledConcurrently(t *testing.T) {
	long := strings.Repeat("7", 60)
	x, _ := new(Big).SetString("0." + long)
	y, _ := new(Big).SetString("0." + long + "1")
	c, _ := new(Big).SetString("0.7")
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				if x.Cmp(y) != -1 || y.Cmp(x) != 1 || c.Cmp(x) != -1 || x.Cmp(c) != 1 {
					t.Error("wrong order")
					return
				}
			}
		}()
	}
	wg.Wait()
	if x.String() != "0."+long || c.String() != "0.7" {
		t.Errorf("operands changed to %s and %s", x, c)
	}
}

func BenchmarkArithmetic(b *testing.B) {
	num := func(s string) *Big {
		x, _ := new(Big).SetString(s)
		return x
	}
	m1, m2 := num("12345.67"), num("0.0825")
	w1 := num("0.7123456789012345678901234567890123")
	w2 := num("71234567890123.45678901234567890129")
	zeros := num("3" + strings.Repeat("0", 3000))
	c7 := num("0.7")
	for _, bm := range []struct {
		name string
		f    func(z *Big)
	}{
		{"Add/short", func(z *Big) { Context64.Add(z, m1, m2) }},
		{"Mul/short", func(z *Big) { Context64.Mul(z, m1, m2) }},
		{"Add/34", func(z *Big) { Context128.Add(z, w1, w2) }},
		{"Mul/34", func(z *Big) { Context128.Mul(z, w1, w2) }},
		{"Quo/34", func(z *Big) { Context128.Quo(z, w1, w2) }},
		{"Cmp/mixed", func(z *Big) { c7.Cmp(w1) }},
		{"Reduce/3000", func(z *Big) { ContextUnlimited.Reduce(z.Copy(zeros)) }},
	} {
		b.Run(bm.name, func(b *testing.B) {
			b.ReportAllocs()
			var z Big
			for i := 0; i < b.N; i++ {
				bm.f(&z)
			}
		})
	}
}
