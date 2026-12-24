package decimal

import (
	"math"
	"math/big"
	"testing"
)

func TestComposePreservesSignAndPrecision(t *testing.T) {
	for _, s := range []string{"-0.00", "-NaN", "-Infinity", "-123456789012345.67", "123456789012345.67", "-12345678901234567890123456789.01"} {
		x, ok := new(Big).SetString(s)
		if !ok {
			t.Fatal(s)
		}
		f, neg, coef, exp := composeParts(x)
		z := WithContext(Context{Precision: 3})
		if err := z.Compose(f, neg, coef, exp); err != nil {
			t.Fatal(err)
		}
		if z.String() != s || z.Context.Conditions != 0 || z.Context.Precision != 3 {
			t.Errorf("Compose(%s) = %s, context %+v", s, z, z.Context)
		}
	}
}

func TestComposeExponentRange(t *testing.T) {
	for _, e := range []int32{math.MinInt32, math.MaxInt32} {
		z := new(Big)
		if err := z.Compose(0, false, []byte{1}, e); err != nil {
			t.Fatal(err)
		}
		if z.exp != int(e) {
			t.Errorf("got %d, want %d", z.exp, e)
		}
	}
}

// composeParts returns the arguments that make Compose reproduce x.
func composeParts(x *Big) (form byte, neg bool, coef []byte, exp int32) {
	switch {
	case x.IsInf(0):
		return 1, x.Signbit(), nil, 0
	case x.IsNaN(0):
		return 2, x.Signbit(), nil, 0
	case x.isCompact():
		coef = new(big.Int).SetUint64(x.compact).Bytes()
	default:
		coef = x.unscaled.Bytes()
	}
	return 0, x.Signbit(), coef, int32(x.exp)
}
