package decimal

import (
	"testing"
)

func TestQuoRemExceptional(t *testing.T) {
	c := Context{Precision: 3}
	for _, tc := range []struct{ x, y string }{
		{"0", "0"}, {"1", "-0"}, {"7", "Infinity"}, {"-Infinity", "3"}, {"Infinity", "Infinity"}, {"-sNaN23", "1"}, {"1", "NaN7"}, {"-0", "-2"},
	} {
		for _, swap := range []bool{false, true} {
			x, _ := new(Big).SetString(tc.x)
			y, _ := new(Big).SetString(tc.y)
			wantQ := c.QuoInt(new(Big), x, y)
			wantR := c.Rem(new(Big), x, y)
			q, r := x, y
			if swap {
				q, r = y, x
			}
			c.QuoRem(q, x, y, r)
			if q.String() != wantQ.String() || r.String() != wantR.String() || q.Context.Conditions != wantQ.Context.Conditions || r.Context.Conditions != wantR.Context.Conditions {
				t.Errorf("%s / %s (swap=%v): got %s (%v), %s (%v), want %s (%v), %s (%v)", tc.x, tc.y, swap, q, q.Context.Conditions, r, r.Context.Conditions, wantQ, wantQ.Context.Conditions, wantR, wantR.Context.Conditions)
			}
		}
	}
}
func TestQuoRemBoundaryPrecision(t *testing.T) {
	c := Context{Precision: 3}
	for _, tc := range []struct {
		x, y string
		fits bool
	}{{"1000", "1", false}, {"9999", "9", false}, {"1000", "3", true}, {"100000000000000000000000", "100000000000000000000", false}} {
		x, _ := new(Big).SetString(tc.x)
		y, _ := new(Big).SetString(tc.y)
		q, r := c.QuoRem(new(Big), x, y, new(Big))
		for _, v := range []*Big{q, r} {
			if v.IsFinite() != tc.fits || !tc.fits && (!v.IsNaN(1) || v.Context.Conditions != DivisionImpossible) {
				t.Errorf("%s / %s: got %s (%v), fits=%v", tc.x, tc.y, v, v.Context.Conditions, tc.fits)
			}
		}
	}
}
