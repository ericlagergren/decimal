package decimal

import "testing"

func TestStrictGeneratedNaNs(t *testing.T) {
	zero, one := New(0, 0), New(1, 0)
	inf, minusInf := new(Big).SetInf(false), new(Big).SetInf(true)
	for _, tc := range []struct {
		name  string
		code  Payload
		flags Condition
		op    func(Context, *Big)
	}{
		{"add", addinfinf, InvalidOperation, func(c Context, z *Big) { c.Add(z, inf, minusInf) }},
		{"subtract", subinfinf, InvalidOperation, func(c Context, z *Big) { c.Sub(z, inf, inf) }},
		{"multiply", mul0inf, InvalidOperation, func(c Context, z *Big) { c.Mul(z, zero, inf) }},
		{"divide", quoinfinf, InvalidOperation, func(c Context, z *Big) { c.Quo(z, inf, inf) }},
		{"zero over zero", quo00, InvalidOperation | DivisionUndefined, func(c Context, z *Big) { c.Quo(z, zero, zero) }},
		{"integer quotient", quorem_, DivisionImpossible, func(c Context, z *Big) { c.QuoInt(z, New(100, 0), one) }},
		{"remainder", remx0, InvalidOperation, func(c Context, z *Big) { c.Rem(z, one, zero) }},
		{"quantize", quantinf, InvalidOperation, func(c Context, z *Big) { c.Quantize(z.SetInf(true), 0) }},
		{"fma addend alias", mul0inf, InvalidOperation, func(c Context, z *Big) { c.FMA(z, zero, inf, z) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, mode := range []OperatingMode{GDA, GDAWithDiagnostics} {
				c := Context{Precision: 1, OperatingMode: mode}
				for _, dst := range []OperatingMode{GDA, GDAWithDiagnostics} {
					z := WithContext(Context{Precision: 4, OperatingMode: dst, Conditions: Rounded})
					tc.op(c, z)
					want := new(Big).SetNaN(false)
					if mode == GDAWithDiagnostics {
						want.compact = uint64(tc.code)
					}
					if z.CmpTotal(want) != 0 || z.String() != want.String() || z.Payload() != want.Payload() ||
						z.Context.Conditions != Rounded|tc.flags || z.Context.OperatingMode != dst {
						t.Errorf("%v into %v: got %s (%v), want %s (%v)", mode, dst, z, z.Context.Conditions, want, Rounded|tc.flags)
					}
				}
			}
		})
	}
}

func TestStrictOperandNaN(t *testing.T) {
	c := Context{Precision: 2}
	inf, zero := new(Big).SetInf(false), new(Big)
	z := WithContext(c).Mul(inf, zero)
	literal, _ := WithContext(c).SetString("NaN20")
	if z.CmpTotal(literal) >= 0 || z.Payload() != 0 || literal.Payload() != 20 {
		t.Fatalf("generated %s and literal %s must be distinct", z, literal)
	}
	if b, err := z.MarshalText(); err != nil || string(b) != "NaN" {
		t.Errorf("MarshalText = %q, %v", b, err)
	}
	for _, tc := range []struct {
		in, want string
		flags    Condition
	}{
		{"NaN20", "NaN20", 0}, {"-sNaN120", "-NaN20", InvalidOperation}, {"NaN123", "NaN23", 0},
	} {
		v, _ := WithContext(c).SetString(tc.in)
		v.Add(v, zero)
		if v.String() != tc.want || v.Context.Conditions != tc.flags {
			t.Errorf("%s: got %s (%v)", tc.in, v, v.Context.Conditions)
		}
	}
	z.Context.Conditions = 0
	z.Add(New(123, 0), zero)
	if z.String() != "1.2E+2" || z.Context.Conditions != Inexact|Rounded {
		t.Errorf("finite add = %s (%v)", z, z.Context.Conditions)
	}
}

func TestDefaultAndDiagnosticModes(t *testing.T) {
	if GDA != 0 || Go != 1 || GDAWithDiagnostics.String() != "GDAWithDiagnostics" {
		t.Fatal("unexpected operating modes")
	}
	zero, inf := new(Big), new(Big).SetInf(false)
	for _, tc := range []struct {
		mode OperatingMode
		want string
		code Payload
	}{
		{GDA, "NaN", 0}, {GDAWithDiagnostics, "NaN20", 20},
	} {
		z := WithContext(Context{OperatingMode: tc.mode})
		z.Mul(inf, zero)
		b, err := z.MarshalText()
		if err != nil || string(b) != tc.want || z.String() != tc.want || z.Payload() != tc.code || z.Context.Conditions != InvalidOperation {
			t.Errorf("%v: %s (%v), text %q, err %v", tc.mode, z, z.Context.Conditions, b, err)
		}
		v, _ := new(Big).SetString(tc.want)
		if z.CmpTotal(v) != 0 {
			t.Errorf("%v: %s differs from %s", tc.mode, z, v)
		}
		z.Context.Conditions = 0
		z.Add(z, zero)
		if z.String() != tc.want || z.Context.Conditions != 0 {
			t.Errorf("%v propagation: %s (%v)", tc.mode, z, z.Context.Conditions)
		}
	}
}
