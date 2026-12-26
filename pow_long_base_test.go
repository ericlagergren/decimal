package decimal

import (
	"strings"
	"testing"
)

// The precision of a power depends on the context, not on the length of the
// base. The result must still take every digit of the base into account.
func TestPowLongBase(t *testing.T) {
	for _, base := range []string{
		"1." + strings.Repeat("37", 600),
		"1." + strings.Repeat("0", 600) + "1",
		"0." + strings.Repeat("9", 600),
		strings.Repeat("7", 600),
	} {
		x, _ := new(Big).SetString(base)
		for _, exp := range []string{"-1.234567", "0.3", "2.5"} {
			y, _ := new(Big).SetString(exp)
			wide := Context{Precision: 700}.Pow(new(Big), x, y)
			for _, prec := range []int{1, 16, 34} {
				for _, mode := range []RoundingMode{ToNearestEven, ToZero, AwayFromZero} {
					c := Context{Precision: prec, RoundingMode: mode}
					got, want := c.Pow(new(Big), x, y), c.Set(new(Big), wide)
					if got.Cmp(want) != 0 {
						t.Errorf("%.8s...^%s at %d digits, %s: got %s, want %s", base, exp, prec, mode, got, want)
					}
				}
			}
		}
	}
}

func BenchmarkPowLongBase(b *testing.B) {
	x, _ := new(Big).SetString("1." + strings.Repeat("37", 1000))
	y := New(-1234567, 6)
	var z Big
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		Context64.Pow(&z, x, y)
	}
}
