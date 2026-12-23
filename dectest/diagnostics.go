package dectest

import . "github.com/ericlagergren/decimal"

// diagnosticDifference marks a specific, observable departure from the
// decTest result. Strict comparison still reports it as a failure.
type diagnosticDifference struct{ error }

// generatedDiagnostic recognizes only operation-generated diagnostics
// where the reference asks for a positive quiet NaN without a payload.
// The numeric codes are the observable Payload values defined in big.go.
// Keep this list independent of the implementation under test.
func generatedDiagnostic(c *Case, got, want *Big) bool {
	const (
		addInfinities      Payload = 3
		mulZeroInf         Payload = 20
		quantizeInf        Payload = 25
		quantizeScale      Payload = 27
		quantizePrecision  Payload = 28
		divideZeroZero     Payload = 29
		divideInfinities   Payload = 30
		integerPrecision   Payload = 31
		quotientPrecision  Payload = 32
		remainderInf       Payload = 35
		remainderByZero    Payload = 37
		subtractInfinities Payload = 39
	)
	if !want.IsNaN(1) || want.Signbit() || want.Payload() != 0 ||
		!got.IsNaN(1) || got.Signbit() || got.Payload() == 0 {
		return false
	}
	flags := want.Context.Conditions
	// decTest names the specific condition. For 0/0 the package also
	// records the InvalidOperation signal. Require both bits exactly.
	if flags == DivisionUndefined {
		flags |= InvalidOperation
	}
	if got.Context.Conditions != flags {
		return false
	}
	// Quantize overwrites its input. Check the original operands.
	if len(c.Inputs) < 2 || len(c.Inputs) > 3 {
		return false
	}
	x, y, u, err := parseInputs(Context{}, c)
	if err != nil || x.IsNaN(0) || y.IsNaN(0) {
		return false
	}
	// FMA evaluates an invalid product before a quiet addend.
	// Never exempt a propagated payload, even one equal to a code.
	if u != nil && u.IsNaN(0) && (u.IsNaN(-1) || c.Op != OpFMA || got.Payload() != mulZeroInf) {
		return false
	}
	zero := func(v *Big) bool { return v.IsFinite() && v.Sign() == 0 }
	p := got.Payload()
	switch want.Context.Conditions {
	case DivisionUndefined:
		return (c.Op == OpDivide || c.Op == OpDivideInt || c.Op == OpRemainder) &&
			p == divideZeroZero && zero(x) && zero(y)
	case DivisionImpossible:
		return (c.Op == OpDivideInt || c.Op == OpRemainder) &&
			(p == integerPrecision || p == quotientPrecision) && x.IsFinite() && y.IsFinite() && !zero(y)
	case InvalidOperation:
		switch c.Op {
		case OpAdd:
			return p == addInfinities && x.IsInf(0) && y.IsInf(0) && x.Signbit() != y.Signbit()
		case OpSubtract:
			return p == subtractInfinities && x.IsInf(0) && y.IsInf(0) && x.Signbit() == y.Signbit()
		case OpMultiply, OpFMA:
			if p == addInfinities && c.Op == OpFMA && u != nil {
				productNeg := x.Signbit() != y.Signbit()
				return u.IsInf(0) && (x.IsInf(0) || y.IsInf(0)) && !zero(x) && !zero(y) &&
					productNeg != u.Signbit()
			}
			return p == mulZeroInf && (zero(x) && y.IsInf(0) || x.IsInf(0) && zero(y))
		case OpQuantize:
			return p == quantizeInf && x.IsInf(0) || (p == quantizeScale || p == quantizePrecision) && x.IsFinite()
		case OpRemainder:
			if p == remainderInf || p == remainderByZero {
				return p == remainderInf && x.IsInf(0) && y.IsFinite() ||
					p == remainderByZero && x.IsFinite() && !zero(x) && zero(y)
			}
			fallthrough
		case OpDivide, OpDivideInt:
			return p == divideInfinities && x.IsInf(0) && y.IsInf(0)
		}
	}
	return false
}
