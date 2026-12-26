package decimal

import "testing"

func TestNilOperand(t *testing.T) {
	c := Context{Precision: 3, Traps: InvalidOperation}
	one := New(1, 0)
	for _, op := range []func(*Big, *Big, *Big) *Big{c.Add, c.Sub, c.Mul, c.Quo, c.QuoInt, c.Rem, c.RemNear, c.Pow, c.Atan2, c.Hypot, c.NextToward, c.Compare, c.CompareSignal, c.CompareTotal, c.CompareTotalAbs, c.Max, c.Min, c.MaxAbs, c.MinAbs, c.Rescale, c.QuantizeLike, c.ScaleB, c.Shift, c.Rotate, c.And, c.Or, c.Xor} {
		for _, v := range [][2]*Big{{nil, one}, {one, nil}, {nil, nil}} {
			z := WithContext(c)
			z.Context.Conditions = Rounded
			if op(z, v[0], v[1]) != z || !z.IsNaN(1) || z.Context.Conditions != Rounded|InvalidOperation || z.Context.Err() != InvalidOperation {
				t.Fatalf("binary nil result %s (%v)", z, z.Context.Conditions)
			}
		}
	}
	for _, op := range []func(*Big, *Big) *Big{c.Abs, c.Plus, c.Neg, c.NextMinus, c.NextPlus, c.Exp, c.Log, c.Log10, c.LogB, c.Sqrt, c.Invert} {
		z := op(new(Big), nil)
		if !z.IsNaN(1) || z.Context.Conditions != InvalidOperation {
			t.Fatalf("unary nil result %s (%v)", z, z.Context.Conditions)
		}
	}
	for _, z := range []*Big{c.Reduce(nil), c.Trim(nil), c.FMA(new(Big), one, one, nil)} {
		if !z.IsNaN(1) || z.Context.Conditions != InvalidOperation {
			t.Fatalf("nil result %s (%v)", z, z.Context.Conditions)
		}
	}
}
