package decimal

import (
	"testing"
)

type finiteFraction struct {
	terms []Term
	i     int
}

func (g *finiteFraction) Next() bool { g.i++; return g.i <= len(g.terms) }
func (g *finiteFraction) Term() Term { return g.terms[g.i-1] }
func TestWallisFinite(t *testing.T) {
	terms := []Term{{B: New(7, 0)}, {A: New(1, 0), B: New(2, 0)}}
	for n, want := range []string{"42", "7", "7.5"} {
		z := New(42, 0)
		got := Context64.Wallis(z, &finiteFraction{terms: terms[:n]})
		if got != z || got.String() != want {
			t.Errorf("n=%d: got %s, want %s", n, got, want)
		}
	}
}
