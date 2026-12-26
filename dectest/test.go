package dectest

import (
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	. "github.com/ericlagergren/decimal/v4"
)

// Test checks a decTest file. Keep evaluating after mismatches so the
// first failing operation does not hide the rest of the corpus.
func Test(t *testing.T, file string) {
	t.Helper()
	TestFile(t, file)
}

// TestFile runs Test and reports how many records were checked and
// skipped. A directive-only index file contributes zero to both totals.
func TestFile(t *testing.T, file string) (checked, skipped int) {
	t.Helper()
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	totals, err := run(f, testing.Verbose(), func(c *Case, err error) {
		t.Errorf("%s: %v", c.ShortString(60), err)
	})
	t.Logf("decTest checked=%d failed=%d skipped=%d reasons=%v", totals.checked, totals.failed, totals.skipped, totals.reasons)
	if err != nil {
		t.Fatal(err)
	}
	return totals.checked, totals.skipped
}

type counts struct {
	checked, failed, skipped int
	reasons                  map[string]int
}

func run(r io.Reader, verbose bool, report func(*Case, error)) (counts, error) {
	totals := counts{reasons: make(map[string]int)}
	s := NewScanner(r)
	for s.Scan() {
		c := s.Case()
		reason := skipReason(c)
		if reason != "" {
			totals.skipped++
			totals.reasons[reason]++
			continue
		}
		totals.checked++
		if err := evaluate(c); err != nil {
			totals.failed++
			// Limit diagnostics per file without limiting coverage.
			if totals.failed <= 10 || verbose {
				report(c, err)
			}
		}
	}
	return totals, s.Err()
}

var nilary = map[Op]func(ctx Context, z *Big) *Big{
	OpReduce:      (Context).Reduce,
	OpTrim:        Context.Trim,
	OpToIntegral:  (Context).RoundToIntegralValue,
	OpToIntegralX: (Context).RoundToInt,
}

var unary = map[Op]func(ctx Context, z, x *Big) *Big{
	OpApply: (Context).Set,
	OpAbs:   Context.Abs,
	OpCanonical: func(_ Context, z, x *Big) *Big {
		return z.Canonical(x)
	},
	OpCopy: func(_ Context, z, x *Big) *Big {
		return z.Copy(x)
	},
	OpCopyAbs: func(_ Context, z, x *Big) *Big {
		return z.CopyAbs(x)
	},
	OpCopyNegate: func(_ Context, z, x *Big) *Big {
		return z.CopyNeg(x)
	},
	OpExp:        Context.Exp,
	OpInvert:     Context.Invert,
	OpLog10:      Context.Log10,
	OpLogB:       Context.LogB,
	OpLn:         Context.Log,
	OpMinus:      Context.Neg,
	OpPlus:       Context.Plus,
	OpNextMinus:  Context.NextMinus,
	OpNextPlus:   Context.NextPlus,
	OpSquareRoot: Context.Sqrt,
}

var binary = map[Op]func(ctx Context, z, x, y *Big) *Big{
	OpAdd: Context.Add,
	OpAnd: Context.And,
	OpCopySign: func(_ Context, z, x, y *Big) *Big {
		return z.CopySign(x, y)
	},
	OpDivide:        Context.Quo,
	OpDivideInt:     Context.QuoInt,
	OpCompareTotal:  Context.CompareTotal,
	OpCompareTotMag: Context.CompareTotalAbs,
	OpCompare:       Context.Compare,
	OpCompareSig:    Context.CompareSignal,
	OpMax:           Context.Max,
	OpMaxMag:        Context.MaxAbs,
	OpMin:           Context.Min,
	OpMinMag:        Context.MinAbs,
	OpMultiply:      Context.Mul,
	OpNextToward:    Context.NextToward,
	OpOr:            Context.Or,
	OpQuantize:      Context.QuantizeLike,
	OpRescale:       Context.Rescale,
	OpPower:         Context.Pow,
	OpRemainder:     Context.Rem,
	OpRemainderNear: Context.RemNear,
	OpRotate:        Context.Rotate,
	OpShift:         Context.Shift,
	OpScaleB:        Context.ScaleB,
	OpSubtract:      Context.Sub,
	OpXor:           Context.Xor,
}

var ternary = map[Op]func(ctx Context, z, x, y, u *Big) *Big{
	OpFMA: Context.FMA,
}

func arity(op Op) int {
	switch op {
	case OpClass, OpToSci, OpToEng:
		return 1
	case OpSameQuantum:
		return 2
	}
	switch {
	case nilary[op] != nil || unary[op] != nil:
		return 1
	case binary[op] != nil:
		return 2
	case ternary[op] != nil:
		return 3
	}
	return 0
}

func skipReason(c *Case) string {
	if c.Conditions&lostDigits != 0 {
		return "lost digits"
	}
	if arity(c.Op) == 0 {
		return c.Op.String()
	}
	if c.Output == NoData {
		return "absent result"
	}
	if c.Prec > MaxPrecision || c.MaxScale > MaxScale || c.MinScale < MinScale {
		return "architecture limits"
	}
	return ""
}

func evaluate(c *Case) error {
	if n := arity(c.Op); n == 0 || len(c.Inputs) != n || c.Output == "" {
		return fmt.Errorf("expected %d operands and a result", n)
	}
	if c.Prec < MinPrecision {
		return fmt.Errorf("invalid precision %d", c.Prec)
	}
	ctx := Context{
		Precision: c.Prec, Clamp: c.Clamp, OperatingMode: GDA, RoundingMode: c.Mode,
		MinScale: c.MinScale, MaxScale: c.MaxScale,
		MinScaleSet: c.zeroMin, MaxScaleSet: c.zeroMax,
		DecNumberLimits: true,
	}
	z := WithContext(ctx)
	if c.Op == OpToSci || c.Op == OpToEng {
		// Pass malformed literals to the parser intact and check its status.
		if _, ok := ctx.SetString(z, string(c.Inputs[0])); !ok {
			return fmt.Errorf("SetString rejected input without a decimal result")
		}
		if c.Op == OpToEng {
			return checkText(c, z.EngineeringString(), z.Context.Conditions)
		}
		return checkText(c, z.String(), z.Context.Conditions)
	}
	x, y, u, err := parseInputs(ctx, c)
	if err != nil {
		return err
	}
	switch {
	case nilary[c.Op] != nil:
		z = nilary[c.Op](ctx, x)
	case unary[c.Op] != nil:
		z = unary[c.Op](ctx, z, x)
	case binary[c.Op] != nil:
		z = binary[c.Op](ctx, z, x, y)
	case ternary[c.Op] != nil:
		z = ternary[c.Op](ctx, z, x, y, u)
	default:
		switch c.Op {
		case OpClass:
			return checkText(c, ctx.Class(x), x.Context.Conditions)
		case OpSameQuantum:
			result := "0"
			if x.SameQuantum(y) {
				result = "1"
			}
			return checkText(c, result, x.Context.Conditions)
		}
	}
	if strings.Contains(string(c.Output), "#") {
		return checkEncoded(c, z)
	}
	want := WithContext(ctx)
	if _, ok := want.SetString(string(c.Output)); !ok || want.Context.Conditions != 0 {
		return fmt.Errorf("invalid expected decimal %q", c.Output)
	}
	want.Context.Conditions = resultConditions(c)
	if !equal(z, want) {
		return fmt.Errorf("got %s (%v), want %s (%v)", z, z.Context.Conditions, want, want.Context.Conditions)
	}
	return nil
}

func checkText(c *Case, got string, flags Condition) error {
	if got != string(c.Output) || flags != c.Conditions {
		return fmt.Errorf("got %q (%v), want %q (%v)", got, flags, c.Output, c.Conditions)
	}
	return nil
}

func parseInputs(ctx Context, c *Case) (x, y, u *Big, err error) {
	var operands [3]*Big
	for i, d := range c.Inputs {
		if d == "#" {
			// Only operations with a decimal result and a checked operand
			// can report invalid operation for a missing reference.
			switch c.Op {
			case OpClass, OpSameQuantum, OpCanonical, OpCopy, OpCopyAbs,
				OpCopyNegate, OpCopySign, OpApply, OpToIntegral, OpToIntegralX:
				return nil, nil, nil, fmt.Errorf("%s does not accept null operands", c.Op)
			}
			continue
		}
		s, err := fixtureLiteral(string(d))
		if err != nil {
			return nil, nil, nil, fmt.Errorf("invalid operand %d: %q: %w", i+1, d, err)
		}
		v := WithContext(ctx)
		if _, ok := v.SetString(s); !ok || v.Context.Conditions != 0 {
			return nil, nil, nil, fmt.Errorf("invalid operand %d: %q (%v)", i+1, d, v.Context.Conditions)
		}
		operands[i] = v
	}
	return operands[0], operands[1], operands[2], nil
}

func equal(x, y *Big) bool {
	if x.Signbit() != y.Signbit() || x.Context.Conditions != y.Context.Conditions {
		return false
	}
	switch {
	case y.IsInf(0):
		return x.IsInf(0)
	case y.IsNaN(0):
		return x.IsNaN(0) && x.IsNaN(-1) == y.IsNaN(-1) && x.PayloadDigits() == y.PayloadDigits()
	default:
		return x.IsFinite() && x.Scale() == y.Scale() && x.Precision() == y.Precision() && x.Cmp(y) == 0
	}
}
