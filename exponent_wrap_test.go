package decimal

import (
	"math/big"
	"strconv"
	"testing"

	"github.com/ericlagergren/decimal/v4/internal/arith"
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

func TestExponentEndpoints(t *testing.T) {
	high := strconv.Itoa(arith.MaxInt)
	low := strconv.Itoa(-arith.MaxInt - 1)
	parse := func(s string) *Big {
		t.Helper()
		x, ok := new(Big).SetString(s)
		if !ok || x.Context.Conditions != 0 {
			t.Fatalf("cannot parse %q", s)
		}
		return x
	}
	hi, lo := parse("9e"+high), parse("1e"+low)
	c := Context{Precision: 3, MaxScale: 2, MinScale: -2}
	const over = Overflow | Rounded | Inexact
	const under = Underflow | Subnormal | Rounded | Inexact | Clamped
	for _, tc := range []struct {
		name  string
		z     *Big
		want  string
		flags Condition
	}{
		{"add carry", c.Add(new(Big), hi, hi), "Infinity", over},
		{"mul carry", c.Mul(new(Big), hi, New(9, 0)), "Infinity", over},
		{"exp", c.Exp(new(Big), hi), "Infinity", over},
		{"tiny add", c.Add(new(Big), lo, lo), "0.0000", under},
		{"quotient", c.Quo(new(Big), lo, New(2, 0)), "0.0000", under},
		{"wide quotient", c.Quo(new(Big), lo, parse("2.00000000000000000000")), "0.0000", under},
		{"cancel", c.Sub(new(Big), hi, hi), "0E+2", Clamped},
		{"ratio", c.Quo(new(Big), lo, lo), "1", 0},
	} {
		if tc.z.String() != tc.want || tc.z.Context.Conditions != tc.flags {
			t.Errorf("%s = %s (%v), want %s (%v)", tc.name, tc.z, tc.z.Context.Conditions, tc.want, tc.flags)
		}
	}
	for _, x := range []*Big{lo, parse("-0e" + high), parse("0e" + low), hi} {
		s := x.EngineeringString()
		y := parse(s)
		if x.Cmp(y) != 0 || x.Signbit() != y.Signbit() || x.Sign() == 0 && x.Scale() != y.Scale() {
			t.Errorf("engineering round trip %s -> %q -> %s", x, s, y)
		}
	}
}

func TestIntTinyReusesOutput(t *testing.T) {
	out := big.NewInt(42)
	for _, x := range []*Big{New(0, MaxScale), New(-1, MaxScale), New(999, 3)} {
		out.SetInt64(42)
		if got := x.Int(out); got != out || got.Sign() != 0 {
			t.Errorf("Int(%s) = %s, want zero in the supplied output", x, got)
		}
	}
}
