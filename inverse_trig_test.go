package decimal

import (
	"strings"
	"testing"
)

func TestInverseTrigDomain(t *testing.T) {
	for _, s := range []string{"1.1", "-1.5", "1.000000000000000000001", "-1.000000000000000000001"} {
		x, _ := new(Big).SetString(s)
		for name, op := range map[string]func(*Big, *Big) *Big{"Asin": Context64.Asin, "Acos": Context64.Acos} {
			z := op(new(Big), x)
			if !z.IsNaN(+1) || z.Context.Conditions != InvalidOperation {
				t.Errorf("%s(%s) = %s (%s), want NaN (invalid operation)", name, s, z, z.Context.Conditions)
			}
		}
	}
}

func TestInverseTrigAlias(t *testing.T) {
	for _, tc := range []struct {
		name, x, want string
		op            func(*Big, *Big) *Big
	}{
		{"Asin", "-1.00", "-1.570796326794897", Context64.Asin},
		{"Atan", "-Infinity", "-1.570796326794897", Context64.Atan},
	} {
		x, _ := new(Big).SetString(tc.x)
		if z := tc.op(x, x); z.String() != tc.want {
			t.Errorf("in-place %s(%s) = %s, want %s", tc.name, tc.x, z, tc.want)
		}
	}
	for _, tc := range []struct {
		y, x int64
		want string
	}{
		{1, 1, "0.7853981633974483"},
		{-1, 1, "-0.7853981633974483"},
		{1, -1, "2.356194490192345"},
		{-1, -1, "-2.356194490192345"},
	} {
		for _, aliasX := range []bool{true, false} {
			y, x := New(tc.y, 0), New(tc.x, 0)
			z := y
			if aliasX {
				z = x
			}
			Context64.Atan2(z, y, x)
			if z.String() != tc.want {
				t.Errorf("Atan2(%d, %d), z == x: %t, got %s, want %s", tc.y, tc.x, aliasX, z, tc.want)
			}
		}
	}
}

func TestAtan2NaN(t *testing.T) {
	for _, signal := range []bool{false, true} {
		for _, first := range []bool{false, true} {
			y, x := new(Big).SetNaN(signal), New(1, 0)
			if !first {
				x, y = y, x
			}
			z := Context64.Atan2(new(Big), y, x)
			if !z.IsNaN(+1) || (z.Context.Conditions&InvalidOperation != 0) != signal {
				t.Errorf("Atan2(%s, %s) = %s (%s), want quiet NaN, invalid operation: %t", y, x, z, z.Context.Conditions, signal)
			}
		}
	}
}

// Reference values were evaluated with mpmath at 165 decimal digits and
// rounded to the requested number of significant digits, ties to even.
func TestInverseTrigReduction(t *testing.T) {
	for _, tc := range []struct {
		name, x, want string
		op            func(*Big, *Big) *Big
	}{
		{"Asin", "0.999999999999999999", "1.570796325380683", Context64.Asin},
		{"Asin", "-0.999999999999999999", "-1.570796325380683", Context64.Asin},
		{"Acos", "0.99999999999999999999", "1.414213562373095E-10", Context64.Acos},
		{"Acos", "-0.99999999999999999999", "3.141592653448372", Context64.Acos},
		{"Acos", "0." + strings.Repeat("9", 100), "1.414213562373095048801688724209698E-50", Context128.Acos},
		{"Asin", "0.49999999999999999", "0.5235987755982988615301018467540686", Context128.Asin},
		{"Asin", "0.50000000000000001", "0.5235987755982988846241126143390991", Context128.Asin},
		{"Asin", "-0.50", "-0.5235987755982989", Context64.Asin},
		{"Asin", "0.02", "0.02000133357339049175061498620977721", Context128.Asin},
		{"Atan", "0.6", "0.5404195002705842", Context64.Atan},
	} {
		for _, inPlace := range []bool{false, true} {
			x, _ := new(Big).SetString(tc.x)
			z := new(Big)
			if inPlace {
				z = x
			}
			tc.op(z, x)
			if z.String() != tc.want || z.Context.Conditions != Inexact|Rounded {
				t.Errorf("%s(%s), in place %t, got %s (%s), want %s (inexact, rounded)", tc.name, tc.x, inPlace, z, z.Context.Conditions, tc.want)
			}
		}
	}
}

func TestInverseTrigSignedZero(t *testing.T) {
	for name, op := range map[string]func(*Big, *Big) *Big{"Asin": Context64.Asin, "Atan": Context64.Atan} {
		for _, neg := range []bool{false, true} {
			x := New(0, 0).SetSignbit(neg)
			if z := op(x, x); !z.IsFinite() || !z.isZero() || z.Signbit() != neg || z.Context.Conditions != 0 {
				t.Errorf("%s(negative=%t) got %s (%s)", name, neg, z, z.Context.Conditions)
			}
		}
	}
}

func TestInverseTrigEndpointRounding(t *testing.T) {
	c := Context{Precision: 7, RoundingMode: ToPositiveInf}
	for _, tc := range []struct {
		name, x string
		op      func(*Big, *Big) *Big
	}{
		{"Asin", "-1", c.Asin}, {"Atan", "-Infinity", c.Atan},
	} {
		x, _ := new(Big).SetString(tc.x)
		if z := tc.op(x, x); z.String() != "-1.570796" {
			t.Errorf("%s(%s) rounded up to %s, want -1.570796", tc.name, tc.x, z)
		}
	}
}

func BenchmarkInverseTrigReduction(b *testing.B) {
	for _, tc := range []struct {
		name, x string
		op      func(*Big, *Big) *Big
	}{
		{"AcosNearOne", "0.99999999999999999999", Context64.Acos},
		{"AsinNearOne", "0.999999999999999999", Context64.Asin},
		{"AsinHalf", "0.5", Context64.Asin},
		{"AsinQuarter", "0.25", Context64.Asin},
		{"AtanZero", "0", Context64.Atan},
	} {
		b.Run(tc.name, func(b *testing.B) {
			x, _ := new(Big).SetString(tc.x)
			var z Big
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				z.Context.Conditions = 0
				tc.op(&z, x)
			}
		})
	}
}
