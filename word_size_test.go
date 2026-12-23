package decimal

import (
	"math/big"
	"testing"
)

func TestWordSizeContexts(t *testing.T) {
	for _, ctx := range []Context{Context32, Context64, Context128} {
		z := ctx.Add(new(Big), New(1, 0), New(2, 0))
		if z.String() != "3" || z.Context.Conditions != 0 {
			t.Errorf("precision %d: 1+2 = %s (%s)", ctx.Precision, z, z.Context.Conditions)
		}
	}
}

func TestMixedWideOperand(t *testing.T) {
	// The left coefficient is inflated. The compact right coefficient needs
	// two big.Words on 32-bit targets.
	x := new(big.Int).Lsh(big.NewInt(1), 64)
	for _, u := range []uint64{1<<32 - 1, 1 << 32, 1<<32 + 3, 1<<64 - 2} {
		y := new(big.Int).SetUint64(u)
		for _, tc := range []struct {
			name string
			op   func(z, x, y *Big) *Big
			ref  func(z, x, y *big.Int) *big.Int
		}{
			{"Add", ContextUnlimited.Add, (*big.Int).Add},
			{"Sub", ContextUnlimited.Sub, (*big.Int).Sub},
			{"Mul", ContextUnlimited.Mul, (*big.Int).Mul},
		} {
			z := new(Big).SetBigMantScale(x, 0)
			tc.op(z, z, new(Big).SetUint64(u))
			if want := tc.ref(new(big.Int), x, y).String(); z.String() != want {
				t.Errorf("%s(%s, %s) = %s, want %s", tc.name, x, y, z, want)
			}
		}
	}
}
