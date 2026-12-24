package decimal

import "testing"

// QuoRem must agree with QuoInt and Rem, whichever operands it overwrites.
func TestQuoRemMatchesParts(t *testing.T) {
	values := []string{
		"0", "-0", "0.00", "-0E+3", "1", "-7", "2.50", "-1000", "999", "9999", "1E+5",
		"123456789012345678901234", "-1E-30", "Infinity", "-Infinity", "NaN7", "-NaN", "sNaN23",
	}
	for _, c := range []Context{{Precision: 3}, {Precision: 34}, Context64} {
		for _, xs := range values {
			for _, ys := range values {
				x, _ := new(Big).SetString(xs)
				y, _ := new(Big).SetString(ys)
				wantQ := c.QuoInt(new(Big), x, y)
				wantR := c.Rem(new(Big), x, y)
				if x.IsFinite() && y.IsFinite() && y.Sign() != 0 && wantR.Context.Conditions&(Rounded|Clamped) != 0 {
					continue // Only Rem rounds to the context.
				}
				for _, layout := range []string{"fresh", "q=x r=y", "q=y r=x"} {
					x, _ := new(Big).SetString(xs)
					y, _ := new(Big).SetString(ys)
					q, r := new(Big), new(Big)
					switch layout {
					case "q=x r=y":
						q, r = x, y
					case "q=y r=x":
						q, r = y, x
					}
					c.QuoRem(q, x, y, r)
					for _, v := range []struct {
						name      string
						got, want *Big
					}{{"quotient", q, wantQ}, {"remainder", r, wantR}} {
						if v.got.String() != v.want.String() || v.got.Context.Conditions != v.want.Context.Conditions {
							t.Errorf("%s / %s, precision %d, %s: %s = %s (%v), want %s (%v)", xs, ys, c.Precision, layout,
								v.name, v.got, v.got.Context.Conditions, v.want, v.want.Context.Conditions)
						}
					}
				}
			}
		}
	}
}
