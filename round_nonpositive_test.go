package decimal

import (
	"testing"
)

func TestRoundNonpositive(t *testing.T) {
	for _, n := range []int{0, -1, -100} {
		z, _ := new(Big).SetString("-123456789012345678.00")
		z.Context.Conditions = Inexact
		if z.Round(n) != z || z.String() != "-123456789012345678.00" || z.Context.Conditions != Inexact {
			t.Errorf("Round(%d) changed z to %s (%s)", n, z, z.Context.Conditions)
		}
	}
}
