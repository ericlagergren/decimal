package decimal

import (
	"math/big"
	"strconv"
	"testing"

	"github.com/ericlagergren/decimal/internal/arith"
)

// The exponents of parsed operands may be as large as an int. Their sum or
// difference must not wrap around to the opposite end of the range.
func TestExponentWraparound(t *testing.T) {
	const under = Subnormal | Underflow | Inexact | Rounded | Clamped
	exps := []int{arith.MaxInt - 40, arith.MaxInt/2 + 3, 2 * (MaxScale / 2), 7, 0}
	for _, e := range exps[:len(exps):len(exps)] {
		exps = append(exps, -e)
	}
	for _, coef := range []string{"7", "123456789012345678901234567890"} {
		for _, xe := range exps {
			for _, ye := range exps {
				x, _ := new(Big).SetString("-" + coef + "e" + strconv.Itoa(xe))
				y, _ := new(Big).SetString("3e" + strconv.Itoa(ye))
				for _, op := range []struct {
					name string
					f    func(z, x, y *Big) *Big
					sign int64
				}{{"Mul", Context{}.Mul, 1}, {"Quo", Context{}.Quo, -1}} {
					z := op.f(new(Big), x, y)
					sum := new(big.Int).Mul(big.NewInt(int64(ye)), big.NewInt(op.sign))
					sum.Add(sum, big.NewInt(int64(xe)))
					if sum.CmpAbs(big.NewInt(MaxScale+100)) <= 0 {
						continue // near the limits or representable
					}
					if sum.Sign() > 0 {
						if !z.IsInf(-1) || z.Context.Conditions != Overflow|Inexact|Rounded {
							t.Errorf("%s(%s, %s) = %s (%v), want -Infinity", op.name, x, y, z, z.Context.Conditions)
						}
					} else if !z.IsFinite() || !z.isZero() || !z.Signbit() || z.Context.Conditions != under {
						t.Errorf("%s(%s, %s) = %s (%v), want an underflow to -0", op.name, x, y, z, z.Context.Conditions)
					}
				}
			}
		}
	}

	huge, tiny := New(7, -(arith.MaxInt-40)), New(3, arith.MaxInt-40)
	for _, op := range []func(z, x, y *Big) *Big{Context{}.Rem, Context{}.QuoInt, Context{}.RemNear} {
		if z := op(new(Big), huge, tiny); !z.IsNaN(+1) || z.Context.Conditions != DivisionImpossible {
			t.Errorf("division of %s by %s = %s (%v), want division impossible", huge, tiny, z, z.Context.Conditions)
		}
	}
	if z := (Context{Precision: 5}).Hypot(new(Big), New(7, 0), tiny); z.Cmp(New(7, 0)) != 0 {
		t.Errorf("Hypot(7, %s) = %s", tiny, z)
	}
}
