package decimal

import (
	"math"
	"math/big"
	"testing"
)

func TestUint64Truncation(t *testing.T) {
	for _, test := range []struct {
		s    string
		want uint64
		ok   bool
	}{
		{"-0", 0, true}, {"-0.00", 0, true}, {"-0.5", 0, true}, {"-0.999", 0, true}, {"-1E-999", 0, true},
		{"-1", 0, false}, {"-1.5", 0, false}, {"-1E+30", 0, false}, {"-12345678901234567890123.5", 0, false},
		{"-0.12345678901234567890123", 0, true},
		{"1.9", 1, true}, {"18446744073709551615.9", math.MaxUint64, true}, {"18446744073709551616", 0, false},
	} {
		x, _ := new(Big).SetString(test.s)
		if got, ok := x.Uint64(); ok != test.ok || ok && got != test.want {
			t.Errorf("Uint64(%s) = %d, %t, want %d, %t", test.s, got, ok, test.want, test.ok)
		}
	}
}

// Scales beyond the documented range used to wrap around when the length of
// the coefficient was added, or when the scale was negated.
func TestExtremeScales(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	one := New(1, 0)
	for _, v := range []int64{123, -123} {
		for _, f := range []func(scale int) *Big{
			func(scale int) *Big { return New(v, scale) },
			func(scale int) *Big { return new(Big).SetBigMantScale(big.NewInt(v), scale) },
			func(scale int) *Big { return New(v, 0).SetScale(scale) },
		} {
			for _, scale := range []int{maxInt, maxInt - 1, MaxScale + 1} {
				if x := f(scale); x.CmpAbs(one) >= 0 || x.IsInt() {
					t.Errorf("%d with scale %d = %s, want less than one", v, scale, x)
				}
			}
			for _, scale := range []int{-maxInt - 1, -maxInt, -MaxScale - 1} {
				if x := f(scale); x.CmpAbs(one) <= 0 || !x.IsInt() {
					t.Errorf("%d with scale %d = %s, want more than one", v, scale, x)
				}
			}
			// Scales inside the range are exact.
			for _, scale := range []int{MaxScale, MinScale, 0, 7} {
				if x := f(scale); x.Scale() != scale {
					t.Errorf("scale = %d, want %d", x.Scale(), scale)
				}
			}
		}
	}
}

func TestErrNaNMessage(t *testing.T) {
	defer func() {
		if err, ok := recover().(ErrNaN); !ok || err.Error() != "NaN operand" {
			t.Errorf("recovered %#v", err)
		}
	}()
	x, _ := new(Big).SetString("NaN")
	Context{OperatingMode: Go}.Add(new(Big), x, New(1, 0))
}
