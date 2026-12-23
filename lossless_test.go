package decimal

import (
	"testing"
)

func TestLosslessTinyOperand(t *testing.T) {
	c := Context{OperatingMode: Go, Precision: 3}
	for _, tc := range []struct{ x, y, sum, diff string }{
		{"1", "1e-20", "1.00000000000000000001", "0.99999999999999999999"},
		{"-1", "1e-20", "-0.99999999999999999999", "-1.00000000000000000001"},
		{"100000000000000000001", "0.00001", "100000000000000000001.00001", "100000000000000000000.99999"},
	} {
		x, _ := WithContext(c).SetString(tc.x)
		y, _ := WithContext(c).SetString(tc.y)
		if got := WithContext(c).Add(x, y); got.String() != tc.sum {
			t.Errorf("%s + %s = %s, want %s", tc.x, tc.y, got, tc.sum)
		}
		if got := x.Sub(x, y); got.String() != tc.diff {
			t.Errorf("%s - %s = %s, want %s", tc.x, tc.y, got, tc.diff)
		}
	}
}
