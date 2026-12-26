package decimal

import "testing"

func TestNaNOperatingMode(t *testing.T) {
	for _, tc := range []struct {
		name string
		op   func(Context, *Big)
	}{
		{"CheckNaNs", func(c Context, z *Big) { c.CheckNaNs(z, new(Big).SetNaN(true), nil) }},
		{"Add", func(c Context, z *Big) { c.Add(z, new(Big).SetInf(true), new(Big).SetInf(false)) }},
		{"Quo", func(c Context, z *Big) { c.Quo(z, New(0, 0), New(0, 0)) }},
		{"QuoUnlimited", func(c Context, z *Big) { c.Precision = UnlimitedPrecision; c.Quo(z, New(1, 0), New(3, 0)) }},
		{"QuoUnlimitedBig", func(c Context, z *Big) {
			c.Precision = UnlimitedPrecision
			c.Quo(z, New(1, 0), New(1000000000000000003, 0))
		}},
		{"HypotNil", func(c Context, z *Big) { c.Hypot(z, New(1, 0), nil) }},
		{"Atan2Nil", func(c Context, z *Big) { c.Atan2(z, New(1, 0), nil) }},
		{"Sin", func(c Context, z *Big) { c.Sin(z, new(Big).SetInf(false)) }},
		{"Sqrt", func(c Context, z *Big) { c.Sqrt(z, New(-1, 0)) }},
		{"Log", func(c Context, z *Big) { c.Log(z, New(-1, 0)) }},
		{"Mul", func(c Context, z *Big) { c.Mul(z, New(1, 0), new(Big).SetNaN(true)) }},
		{"FMA", func(c Context, z *Big) { c.FMA(z, New(0, 0), new(Big).SetInf(false), z) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, mode := range []OperatingMode{GDA, Go} {
				c := Context{OperatingMode: mode}
				dst := Context{Precision: 4, OperatingMode: Go - mode, Conditions: Clamped}
				z := WithContext(dst)
				var caught interface{}
				func() {
					defer func() { caught = recover() }()
					tc.op(c, z)
				}()
				if _, ok := caught.(ErrNaN); (mode == Go && !ok) || (mode == GDA && caught != nil) {
					t.Fatalf("%v: recovered %v", mode, caught)
				}
				flags := z.Context.Conditions
				if flags&(InvalidOperation|Clamped) != InvalidOperation|Clamped {
					t.Errorf("%v: flags %v", mode, flags)
				}
				dst.Conditions = flags
				if z.Context != dst {
					t.Errorf("%v: destination changed to %+v", mode, z.Context)
				}
				if mode == GDA && !z.IsNaN(1) {
					t.Errorf("expected quiet NaN, got %s", z)
				}
			}
		})
	}
}

func TestCheckNaNsExplicitPrecision(t *testing.T) {
	x, _ := new(Big).SetString("NaN111")
	y, _ := new(Big).SetString("-sNaN12345")
	c := Context{Precision: 3}
	y.Context.Precision = 6
	if !c.CheckNaNs(y, x, y) || y.String() != "-NaN345" || y.Context.Conditions != InvalidOperation || y.Context.Precision != 6 {
		t.Fatalf("got %s (%+v)", y, y.Context)
	}
	if c.CheckNaNs(y, New(1, 0), nil) || y.String() != "-NaN345" {
		t.Fatal("finite operand changed z")
	}
	c.Add(y, x, New(1, 0))
	if y.String() != "NaN111" || y.Context.Conditions != InvalidOperation {
		t.Fatalf("got %s (%+v)", y, y.Context)
	}
}

func TestQuoRemNaNContext(t *testing.T) {
	c := Context{Precision: 2}
	z, r := WithContext(Context{OperatingMode: Go}), WithContext(Context{OperatingMode: Go})
	c.QuoRem(z, New(0, 0), New(0, 0), r)
	for _, v := range []*Big{z, r} {
		if !v.IsNaN(1) || v.Context.Conditions != InvalidOperation|DivisionUndefined {
			t.Errorf("0/0: %s (%v)", v, v.Context.Conditions)
		}
	}
}
