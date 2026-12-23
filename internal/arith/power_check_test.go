package arith

import (
	"math/big"
	"testing"
)

func TestPowerCheckDoesNotGrowTable(t *testing.T) {
	n := len(loadBigTable())
	x := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
	if !PowOfTenBig(x, n+1) {
		t.Fatal("missed an uncached power")
	}
	x.Mul(x, big.NewInt(3))
	if PowOfTenBig(x, n+1) {
		t.Fatal("accepted three times an uncached power")
	}
	if len(loadBigTable()) != n {
		t.Fatal("power check grew the dense table")
	}
}
