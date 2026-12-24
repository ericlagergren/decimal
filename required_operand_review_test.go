package decimal

import "testing"

func TestRequiredOperandSignals(t *testing.T) {
	c := Context{Precision: 3}
	for _, name := range []string{"Set", "CheckNaNs", "QuoRem_x", "QuoRem_y"} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if p := recover(); p != nil {
					t.Errorf("GDA call panicked with missing operand: %v", p)
				}
			}()
			z, r := new(Big), new(Big)
			z.Context.Conditions = Rounded
			r.Context.Conditions = Clamped
			switch name {
			case "Set":
				c.Set(z, nil)
			case "CheckNaNs":
				if !c.CheckNaNs(z, nil, nil) {
					t.Error("missing first operand went unreported")
				}
			case "QuoRem_x":
				c.QuoRem(z, nil, New(1, 0), r)
			case "QuoRem_y":
				c.QuoRem(z, New(1, 0), nil, r)
			}
			if !z.IsNaN(1) || z.Context.Conditions != Rounded|InvalidOperation {
				t.Errorf("got %s (%v)", z, z.Context.Conditions)
			}
			if name == "QuoRem_x" || name == "QuoRem_y" {
				if !r.IsNaN(1) || r.Context.Conditions != Clamped|InvalidOperation {
					t.Errorf("remainder %s (%v)", r, r.Context.Conditions)
				}
			}
		})
	}
	if c.CheckNaNs(new(Big), New(1, 0), nil) {
		t.Error("second operand must remain optional")
	}
}
