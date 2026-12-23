package arith

import (
	"math/big"
	"testing"
)

func TestDivisibleByUncachedPower(t *testing.T) {
	n := len(loadBigTable())
	x := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
	if !DivisibleByPowerOfTen(x, uint64(n)) {
		t.Fatal("missed an exact multiple")
	}
	x.Add(x, new(big.Int).Lsh(big.NewInt(1), uint(n)))
	if DivisibleByPowerOfTen(x, uint64(n)) {
		t.Fatal("accepted a coefficient with too few factors of five")
	}
	if len(loadBigTable()) != n {
		t.Fatal("divisibility check grew the dense table")
	}
}
