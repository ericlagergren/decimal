package decimal

import (
	"math/big"
	"testing"
)

func TestQuoRemWideDividend(t *testing.T) {
	c := Context{Precision: 40}
	for _, tc := range []struct {
		a, b  uint64
		shift int
	}{
		{1234567890123456, 9876543210987654, 16},
		{18446744073709551614, 18446744073709551613, 19},
		{3689348814741910323, 2, 1},  // quotient equals the compact sentinel
		{3689348814741910324, 2, 1},  // high word equals divisor
		{9876543210123456789, 7, 19}, // quotient exceeds uint64
		{3, 1234567890123456789, 20}, // 10^shift exceeds uint64
		{2000000000000000000, 10, 1}, // exact, including negative zero
	} {
		num := new(big.Int).SetUint64(tc.a)
		num.Mul(num, new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(tc.shift)), nil))
		q, r := new(big.Int), new(big.Int)
		q.QuoRem(num, new(big.Int).SetUint64(tc.b), r)
		for signs := 0; signs < 4; signs++ {
			xneg, yneg := signs&1 != 0, signs&2 != 0
			wantQ := new(Big).SetBigMantScale(q, 0).SetSignbit(xneg != yneg)
			wantR := new(Big).SetBigMantScale(r, 0).SetSignbit(xneg)
			x := new(Big).SetUint64(tc.a).SetScale(-tc.shift).SetSignbit(xneg)
			y := new(Big).SetUint64(tc.b).SetSignbit(yneg)
			z, w := c.QuoRem(new(Big), x, y, new(Big))
			if z.String() != wantQ.String() || w.String() != wantR.String() || z.Context.Conditions != 0 || w.Context.Conditions != 0 {
				t.Fatalf("%+v signs=%d: got (%s, %s), want (%s, %s)", tc, signs, z, w, wantQ, wantR)
			}
			if qi, rem := c.QuoInt(new(Big), x, y), c.Rem(new(Big), x, y); qi.String() != wantQ.String() || rem.String() != wantR.String() {
				t.Fatalf("%+v signs=%d: QuoInt=%s Rem=%s", tc, signs, qi, rem)
			}
		}
	}
}

func TestQuoRemWideAliases(t *testing.T) {
	// The scaled dividend is -2*10^19. Keep the scale and sign of the
	// remainder even when the quotient overwrites the divisor.
	for _, swap := range []bool{false, true} {
		x, y := New(-2000000000000000000, 1), New(-3, 2)
		q, r := x, y
		if swap {
			q, r = y, x
		}
		Context128.QuoRem(q, x, y, r)
		if q.String() != "6666666666666666666" || r.String() != "-0.02" {
			t.Fatalf("swap=%t: got %s remainder %s", swap, q, r)
		}
	}
}

func BenchmarkQuoRemWideDividend(b *testing.B) {
	c := Context{Precision: 40}
	for _, tc := range []struct {
		name  string
		a, d  int64
		shift int
	}{
		{"compact", 12345, 6789, 3},
		{"wide", 1234567890123456, 9876543210987654, 16},
		{"sentinel", 3689348814741910323, 2, 1},
		{"fallback", 1234567890123456, 7, 16},
	} {
		x, y := New(tc.a, -tc.shift), New(tc.d, 0)
		for _, op := range []string{"QuoInt", "QuoRem", "Rem"} {
			b.Run(tc.name+"/"+op, func(b *testing.B) {
				var q, r Big
				b.ReportAllocs()
				switch op {
				case "QuoInt":
					for i := 0; i < b.N; i++ {
						c.QuoInt(&q, x, y)
					}
				case "QuoRem":
					for i := 0; i < b.N; i++ {
						c.QuoRem(&q, x, y, &r)
					}
				case "Rem":
					for i := 0; i < b.N; i++ {
						c.Rem(&r, x, y)
					}
				}
			})
		}
	}
}
