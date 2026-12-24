package decimal

import (
	"fmt"
	"testing"
)

func TestAtanTermCount(t *testing.T) {
	// Exact decimal arguments, evaluated at 120 digits with mpmath.
	for _, tc := range []struct {
		p       int
		x, want string
	}{
		{7, "0.42773229768060432205", "0.4041827"},
		{16, "0.08188405727168833945", "0.08170177918010877"},
		{16, "0.27868439544740756081", "0.2717883271144493"},
		{80, "1.001", "0.78589791348078161796981858391858291493006375521201906344487548477095204287530239"},
		{80, "0.5", "0.46364760900080611621425623146121440202853705428612026381093308872019786416574171"},
		{34, "1e-100", "1e-100"},
		{16, "1e100", "1.570796326794897"},
	} {
		for _, negative := range []bool{false, true} {
			for _, alias := range []bool{false, true} {
				c := Context{Precision: tc.p}
				x, _ := new(Big).SetString(tc.x)
				want, _ := new(Big).SetString(tc.want)
				x.SetSignbit(negative)
				want.SetSignbit(negative)
				z := new(Big)
				if alias {
					z = x
				}
				if got := c.Atan(z, x); got != z || !got.IsFinite() || got.Cmp(want) != 0 {
					t.Errorf("Atan(%s) negative=%t alias=%t got %s, want %s", tc.x, negative, alias, z, want)
				}
			}
		}
	}
}

func TestAtanNarrowExponentRange(t *testing.T) {
	c := Context{Precision: 80, MinScale: -1, MaxScale: 2}
	want, _ := new(Big).SetString("0.46364760900080611621425623146121440202853705428612026381093308872019786416574171")
	z := c.Atan(new(Big), New(5, 1))
	if !z.IsFinite() || z.Cmp(want) != 0 || z.Context.Conditions != Inexact|Rounded {
		t.Fatalf("Atan(0.5) = %s (%s), want %s (inexact, rounded)", z, z.Context.Conditions, want)
	}
}

func BenchmarkAtanTermCount(b *testing.B) {
	for _, p := range []int{16, 34, 200, 1000} {
		c := Context{Precision: p}
		for _, s := range []string{"0.27868439544740756081", "0.5", "1.001"} {
			b.Run(fmt.Sprintf("p%d/%s", p, s), func(b *testing.B) {
				x, _ := new(Big).SetString(s)
				var z Big
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					z.Context.Conditions = 0
					c.Atan(&z, x)
				}
				if !z.IsFinite() {
					b.Fatal(&z)
				}
			})
		}
	}
}
