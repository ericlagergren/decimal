package dectest

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"

	. "github.com/ericlagergren/decimal"
)

// Test checks a decTest file. Keep evaluating after mismatches so the
// first failing operation does not hide the rest of the corpus.
func Test(t *testing.T, file string) {
	t.Helper()
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	exhaustive := !testing.Short() && os.Getenv("DECIMAL_EXHAUSTIVE") == "1"
	allow := os.Getenv("DECIMAL_ALLOW_DIAGNOSTICS") == "1"
	totals, err := runCases(f, exhaustive, allow, func(c *Case, err error) {
		t.Errorf("%s: %v", c.ShortString(60), err)
	})
	t.Logf("decTest checked=%d failed=%d skipped=%d diagnostics=%d reasons=%v", totals.checked, totals.failed, totals.skipped, totals.diagnostics, totals.reasons)
	if err != nil {
		t.Fatal(err)
	}
	if totals.checked == 0 {
		t.Skip("no executable cases in this file")
	}
}

type counts struct {
	checked, failed, skipped, diagnostics int
	reasons                               map[string]int
}

func run(r io.Reader, exhaustive bool, report func(*Case, error)) (counts, error) {
	return runCases(r, exhaustive, false, report)
}

func runCases(r io.Reader, exhaustive, allowDiagnostics bool, report func(*Case, error)) (counts, error) {
	totals := counts{reasons: make(map[string]int)}
	s := NewScanner(r)
	for s.Scan() {
		c := s.Case()
		reason := skipReason(c, exhaustive)
		// Context interprets zero as the package default for each limit,
		// so it cannot enforce an explicit Emin or Emax of zero.
		if reason == "" && (s.zeroMin || s.zeroMax) {
			reason = "explicit zero exponent bound"
		}
		if reason != "" {
			totals.skipped++
			totals.reasons[reason]++
			continue
		}
		totals.checked++
		if err := evaluate(c); err != nil {
			if _, ok := err.(diagnosticDifference); ok {
				totals.diagnostics++
				if allowDiagnostics {
					continue
				}
			}
			totals.failed++
			// Limit diagnostics per file without limiting coverage.
			if totals.failed <= 10 || testing.Verbose() {
				report(c, err)
			}
		}
	}
	return totals, s.Err()
}

var nilary = map[Op]func(ctx Context, z *Big) *Big{
	OpReduce:      (Context).Reduce,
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
	OpLog10:      Context.Log10,
	OpLn:         Context.Log,
	OpMinus:      Context.Neg,
	OpNextMinus:  Context.NextMinus,
	OpNextPlus:   Context.NextPlus,
	OpSquareRoot: Context.Sqrt,
}

var binary = map[Op]func(ctx Context, z, x, y *Big) *Big{
	OpAdd: Context.Add,
	OpCopySign: func(_ Context, z, x, y *Big) *Big {
		return z.CopySign(x, y)
	},
	OpDivide:    Context.Quo,
	OpDivideInt: Context.QuoInt,
	OpMax: func(ctx Context, z, x, y *Big) *Big {
		return ctx.Set(z, Max(x, y))
	},
	OpMaxMag: func(ctx Context, z, x, y *Big) *Big {
		return ctx.Set(z, MaxAbs(x, y))
	},
	OpMin: func(ctx Context, z, x, y *Big) *Big {
		return ctx.Set(z, Min(x, y))
	},
	OpMinMag: func(ctx Context, z, x, y *Big) *Big {
		return ctx.Set(z, MinAbs(x, y))
	},
	OpMultiply:  Context.Mul,
	OpPower:     Context.Pow,
	OpRemainder: Context.Rem,
	OpSubtract:  Context.Sub,
}

var ternary = map[Op]func(ctx Context, z, x, y, u *Big) *Big{
	OpFMA: Context.FMA,
}

func arity(op Op) int {
	switch op {
	case OpClass, OpToSci:
		return 1
	case OpCompare, OpCompareTotal, OpCompareTotMag, OpQuantize, OpSameQuantum:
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

// unclampedArithmetic selects finite cases where a fixed-width format's
// exponent restriction cannot change the reference result. Inputs must
// already fit, and a folded result could only have exponent Etop. Keep
// that boundary and every case expecting Clamped out of this subset.
func unclampedArithmetic(c *Case) bool {
	switch c.Op {
	case OpAbs, OpAdd, OpSubtract, OpMinus, OpMultiply, OpDivide, OpDivideInt,
		OpRemainder, OpFMA, OpSquareRoot, OpQuantize, OpReduce, OpMax, OpMin,
		OpMaxMag, OpMinMag, OpCopy, OpCopyAbs, OpCopyNegate, OpCopySign,
		OpNextMinus, OpNextPlus, OpToIntegralX:
	default:
		return false
	}
	if c.Conditions & ^(Inexact|Rounded|Subnormal|Underflow) != 0 ||
		c.Prec < MinPrecision || c.Prec > MaxPrecision ||
		c.MinScale >= 0 || c.MinScale < MinScale || c.MaxScale <= 0 || c.MaxScale > MaxScale {
		return false
	}
	tiny, top := c.MinScale-c.Prec+1, c.MaxScale-c.Prec+1
	fits := func(d Data, maxExp int) bool {
		v, ok := new(Big).SetString(string(d))
		return ok && v.Context.Conditions == 0 && v.IsFinite() &&
			v.Precision() <= c.Prec && -v.Scale() >= tiny && -v.Scale() <= maxExp
	}
	for _, d := range c.Inputs {
		if !fits(d, top) {
			return false
		}
	}
	return fits(c.Output, top-1)
}

func skipReason(c *Case, exhaustive bool) string {
	if _, ok := skip[c.ID]; ok {
		return "excluded ID"
	}
	if _, ok := longRunning[c.ID]; ok && !exhaustive {
		return "exhaustive"
	}
	if c.Mode == round05up {
		return "05up"
	}
	if c.Conditions&lostDigits != 0 {
		return "lost digits"
	}
	if arity(c.Op) == 0 {
		return c.Op.String()
	}
	// Classification and representation comparisons do not produce a
	// decimal result and cannot be affected by exponent clamping.
	if c.Clamp {
		switch c.Op {
		case OpClass, OpCompare, OpCompareTotal, OpCompareTotMag, OpSameQuantum:
		default:
			if !unclampedArithmetic(c) {
				return "clamp"
			}
		}
	}
	for _, d := range c.Inputs {
		if strings.HasPrefix(string(d), "#") {
			return "null or encoded operand"
		}
	}
	if strings.HasPrefix(string(c.Output), "#") || c.Output == NoData {
		return "encoded or absent result"
	}
	if c.Op == OpCompare {
		for _, operand := range c.Inputs {
			if nan, _ := operand.IsNaN(); nan {
				return "Cmp has no NaN result"
			}
		}
	}
	if c.Op == OpQuantize && len(c.Inputs) == 2 {
		// Quantize accepts an integer scale, not a decimal operand.
		if nan, _ := c.Inputs[1].IsNaN(); nan {
			return "nonfinite quantum"
		}
		if _, inf := c.Inputs[1].IsInf(); inf {
			return "nonfinite quantum"
		}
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
	ctx := Context{Precision: c.Prec, OperatingMode: GDA, RoundingMode: c.Mode, MinScale: c.MinScale, MaxScale: c.MaxScale}
	z := WithContext(ctx)
	if c.Op == OpToSci {
		// Pass malformed literals to the parser intact and check its status.
		if _, ok := ctx.SetString(z, string(c.Inputs[0])); !ok {
			return fmt.Errorf("SetString rejected input without a decimal result")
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
			return checkText(c, x.Class(), x.Context.Conditions)
		case OpCompare:
			return checkText(c, strconv.Itoa(x.Cmp(y)), x.Context.Conditions)
		case OpCompareTotal:
			return checkText(c, strconv.Itoa(x.CmpTotal(y)), x.Context.Conditions)
		case OpCompareTotMag:
			return checkText(c, strconv.Itoa(x.CmpTotalAbs(y)), x.Context.Conditions)
		case OpQuantize:
			z = ctx.Quantize(x, y.Scale())
		case OpSameQuantum:
			result := "0"
			if x.SameQuantum(y) {
				result = "1"
			}
			return checkText(c, result, x.Context.Conditions)
		}
	}
	want := WithContext(ctx)
	if _, ok := want.SetString(string(c.Output)); !ok || want.Context.Conditions != 0 {
		return fmt.Errorf("invalid expected decimal %q", c.Output)
	}
	want.Context.Conditions = c.Conditions
	if !equal(z, want) {
		err := fmt.Errorf("got %s (%v), want %s (%v)", z, z.Context.Conditions, want, want.Context.Conditions)
		if generatedDiagnostic(c, z, want) {
			return diagnosticDifference{err}
		}
		return err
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
		v := WithContext(ctx)
		if _, ok := v.SetString(string(d)); !ok || v.Context.Conditions != 0 {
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
		return x.IsNaN(0) && x.IsNaN(-1) == y.IsNaN(-1) && x.Payload() == y.Payload()
	default:
		return x.IsFinite() && x.Scale() == y.Scale() && x.Precision() == y.Precision() && x.Cmp(y) == 0
	}
}
