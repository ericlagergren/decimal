package decimal

import "testing"

func TestSplitDefaultPrecision(t *testing.T) {
	one := func(uint64) *Big { return New(1, 0) }
	two := func(uint64) *Big { return New(2, 0) }
	got := BinarySplitDynamic(Context{}, one, one, one, two)
	want := BinarySplitDynamic(Context{Precision: DefaultPrecision}, one, one, one, two)
	if got.CmpTotal(want) != 0 || got.Context.Conditions != want.Context.Conditions {
		t.Errorf("zero precision: %s (%v), explicit default: %s (%v)", got, got.Context.Conditions, want, want.Context.Conditions)
	}
}

func TestContextBinarySplit(t *testing.T) {
	one := func(uint64) *Big { return New(1, 0) }
	three := func(uint64) *Big { return New(3, 0) }
	c := Context{Precision: 3, RoundingMode: ToPositiveInf}
	dst := Context{Precision: 8, Conditions: Clamped}
	z := WithContext(dst)
	want := dst
	want.Conditions |= Inexact | Rounded
	if got := c.BinarySplit(z, 0, 1, one, one, one, three); got != z || z.String() != "0.334" || z.Context != want {
		t.Fatalf("fixed: %s (%+v)", z, z.Context)
	}
	z.Context = dst
	z.SetUint64(2)
	// The sum of 2^(-n-1) is one. The callback reads the destination.
	q := func(uint64) *Big {
		if z.Cmp(New(2, 0)) != 0 {
			t.Fatal("destination overwritten during evaluation")
		}
		return z
	}
	if got := (Context{}).BinarySplitDynamic(z, one, one, one, q); got != z || z.Cmp(New(1, 0)) != 0 || z.Context != want {
		t.Fatalf("dynamic: %s (%+v)", z, z.Context)
	}
}

func TestBinarySplitInvalidContext(t *testing.T) {
	bad := Context{Precision: -1}
	term := func(uint64) *Big { t.Fatal("invalid context consumed a term"); return nil }
	for _, z := range []*Big{
		BinarySplit(new(Big), bad, 0, 1, term, term, term, term),
		BinarySplitDynamic(bad, term, term, term, term),
	} {
		if !z.IsNaN(1) || z.Context.Conditions != InvalidContext {
			t.Errorf("got %s (%v)", z, z.Context.Conditions)
		}
	}
}
