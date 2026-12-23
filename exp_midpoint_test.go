package decimal

import "testing"

func TestExpMidpointRefinement(t *testing.T) {
	// exp(x) > 1+x for nonzero x. For x=5e-p the linear term
	// lands exactly halfway and the positive quadratic term decides.
	// Other inputs straddle ln(1.0000005) and ln(1.0000015).
	for _, tc := range []struct {
		p       int
		x, want string
	}{
		{16, "5e-16", "1.000000000000001"},
		{34, "5e-34", "1.000000000000000000000000000000001"},
		{7, "4.999998750000417666510416729166640625e-7", "1.000001"},
		{7, "4.999998750000415666510416729166640625e-7", "1.000000"},
		{7, "1.49999887500112489873437651874810156494e-6", "1.000001"},
		{7, "1.49999887500112509873437651874810156494e-6", "1.000002"},
	} {
		for _, m := range []RoundingMode{ToNearestEven, ToNearestAway, ToNearestTowardZero} {
			for _, alias := range []bool{false, true} {
				x, _ := new(Big).SetString(tc.x)
				z := new(Big)
				if alias {
					z = x
				}
				z.Context.Conditions = Clamped
				c := Context{Precision: tc.p, RoundingMode: m}
				if got := c.Exp(z, x); got != z || z.String() != tc.want || z.Context.Conditions != Clamped|Inexact|Rounded {
					t.Errorf("Exp(%s) %s alias=%v got %s (%v), want %s", tc.x, m, alias, z, z.Context.Conditions, tc.want)
				}
			}
		}
	}
}

func BenchmarkExpMidpoint(b *testing.B) {
	for _, tc := range []struct{ name, x string }{{"ordinary", "0.5"}, {"near", "5e-16"}} {
		b.Run(tc.name, func(b *testing.B) {
			x, _ := new(Big).SetString(tc.x)
			var z Big
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				Context64.Exp(&z, x)
			}
		})
	}
}
