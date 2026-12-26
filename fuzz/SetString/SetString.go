package fuzz

import (
	"fmt"

	"github.com/ericlagergren/decimal/v4"
)

// Fuzz checks the canonical text round trip of every successfully parsed
// value. SetString can signal syntax errors via either its bool or flags.
func Fuzz(data []byte) int {
	var x, y decimal.Big
	if _, ok := x.SetString(string(data)); !ok || x.Context.Conditions != 0 {
		return 0
	}
	s := x.String()
	if _, ok := y.SetString(s); !ok || y.Context.Conditions != 0 || !same(&x, &y) || y.String() != s {
		panic(fmt.Sprintf("SetString(%q) round trip via %q produced %s (%v)", data, s, &y, y.Context.Conditions))
	}
	return 1
}

func same(x, y *decimal.Big) bool {
	if x.Signbit() != y.Signbit() {
		return false
	}
	switch {
	case x.IsNaN(0):
		return y.IsNaN(0) && x.IsNaN(-1) == y.IsNaN(-1) && x.PayloadDigits() == y.PayloadDigits()
	case x.IsInf(0):
		return y.IsInf(0)
	default:
		return y.IsFinite() && x.Scale() == y.Scale() && x.Cmp(y) == 0
	}
}
