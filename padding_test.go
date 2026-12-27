package decimal

import "testing"

// Each operand is a few bytes long, but the exact result has hundreds of
// millions of digits or more. These calls used to run out of memory.
func TestExcessPadding(t *testing.T) {
	const storage = InvalidOperation | InsufficientStorage
	one := New(1, 0)
	exps := []int{400000000, MaxScale / 2}
	for _, c := range []Context{
		{Precision: UnlimitedPrecision},
		{Precision: MaxPrecision},
		{OperatingMode: Go},
	} {
		for _, e := range exps {
			large, small, long := New(3, -e), New(3, e), New(1, -30)
			Context{Precision: 31}.Add(long, long, one)
			for _, test := range []struct {
				name string
				op   func(z *Big)
				inGo bool // unbounded in Go mode too
			}{
				{"add large", func(z *Big) { c.Add(z, one, large) }, true},
				{"add small", func(z *Big) { c.Add(z, one, small) }, true},
				{"add long", func(z *Big) { c.Add(z, small, long) }, true},
				{"sub", func(z *Big) { c.Sub(z, large, one) }, true},
				{"fma", func(z *Big) { c.FMA(z, one, large, one) }, true},
				{"fma alias", func(z *Big) { z.Set(one); c.FMA(z, one, large, z) }, true},
				{"quoint", func(z *Big) { c.QuoInt(z, large, one) }, false},
				{"rem", func(z *Big) { c.Rem(z, long, small) }, false},
				{"remnear", func(z *Big) { c.RemNear(z, one, small) }, false},
				{"quorem", func(z *Big) { c.QuoRem(z, large, one, new(Big)) }, false},
				{"quantize", func(z *Big) { z.Set(large); c.Quantize(z, 0) }, false},
			} {
				if c.OperatingMode == Go && !test.inGo {
					continue
				}
				func() {
					var z Big
					defer func() {
						err, _ := recover().(ErrNaN)
						if panicked := err.Msg != ""; panicked != (c.OperatingMode == Go) {
							t.Errorf("%s, 1E+%d, %v: panicked = %t", test.name, e, c.OperatingMode, panicked)
						}
						// A panic can leave the old value in an aliased z.
						if !z.IsNaN(+1) && c.OperatingMode != Go || z.Context.Conditions != storage {
							t.Errorf("%s, 1E+%d, precision %d: %v", test.name, e, c.Precision, z.Context.Conditions)
						}
					}()
					test.op(&z)
				}()
			}
		}
	}
}

func TestPaddingAllowed(t *testing.T) {
	c := Context{Precision: UnlimitedPrecision}
	var z Big
	// No zeros have to be written for these.
	if c.Add(&z, New(0, -MaxScale), New(1, 0)); z.String() != "1" {
		t.Errorf("0E+max + 1 = %.20s, %v", &z, z.Context.Conditions)
	}
	if c.Rem(&z, New(1, MaxScale), New(1, 0)); !z.IsFinite() {
		t.Errorf("1E-max %% 1: %v", z.Context.Conditions)
	}
	if (Context{Precision: 16}).Add(&z, New(1, -MaxScale), New(1, 0)); !z.IsFinite() {
		t.Errorf("1E+max + 1: %v", z.Context.Conditions)
	}
	// Long operands and a high precision raise the limit.
	x, y := New(1, 0), New(1, 0)
	x.precision = 2 * maxPadding
	for _, test := range []struct {
		c    Context
		n    uint64
		x    *Big
		want bool
	}{
		{c, maxPadding, y, false},
		{c, maxPadding + 1, y, true},
		{c, 2 * maxPadding, x, false},
		{c, 3 * maxPadding, x, true},
		{Context{Precision: 3 * maxPadding}, 3 * maxPadding, y, false},
		{Context{Precision: 3 * maxPadding, OperatingMode: Go}, 3 * maxPadding, y, false},
	} {
		if got := test.c.excessPadding(test.n, test.x, y); got != test.want {
			t.Errorf("excessPadding(%d) with precision %d = %t", test.n, test.c.Precision, got)
		}
	}
}
