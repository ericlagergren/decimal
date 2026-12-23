package decimal

import (
	"math"
	"strconv"
	"testing"
)

func TestComposePreservesSignAndPrecision(t *testing.T) {
	for _, s := range []string{"-0.00", "-NaN", "-Infinity", "-123456789012345.67", "123456789012345.67", "-12345678901234567890123456789.01"} {
		x, ok := new(Big).SetString(s)
		if !ok {
			t.Fatal(s)
		}
		f, neg, coef, exp := x.Decompose(nil)
		if neg != x.Signbit() {
			t.Errorf("Decompose(%s) sign = %t", s, neg)
		}
		z := WithContext(Context{Precision: 3})
		if err := z.Compose(f, neg, coef, exp); err != nil {
			t.Fatal(err)
		}
		if z.String() != s || z.Context.Conditions != 0 || z.Context.Precision != 3 {
			t.Errorf("Compose(%s) = %s, context %+v", s, z, z.Context)
		}
	}
}

func TestDecomposeExponentRange(t *testing.T) {
	for _, e := range []int32{math.MinInt32, math.MaxInt32} {
		z := new(Big)
		if err := z.Compose(0, false, []byte{1}, e); err != nil {
			t.Fatal(err)
		}
		if _, _, _, got := z.Decompose(nil); got != e {
			t.Errorf("got %d, want %d", got, e)
		}
	}
	if strconv.IntSize == 32 {
		return
	}
	for _, e := range []int64{math.MinInt32 - 1, math.MaxInt32 + 1} {
		t.Run(strconv.FormatInt(e, 10), func(t *testing.T) {
			x := New(1, -int(e))
			defer func() {
				if recover() == nil {
					t.Errorf("Decompose accepted exponent %d", e)
				}
			}()
			x.Decompose(nil)
		})
	}
}
