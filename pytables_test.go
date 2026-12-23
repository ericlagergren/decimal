package decimal

import (
	"bufio"
	"compress/gzip"
	"fmt"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// This is the subset of the fptest format written by tables.py. The
// deprecated suite parser does not support ties toward zero (=v).
type pyTable struct {
	name, op string
	arity    int
}

var pyTables = []pyTable{
	{"absolute-value", "A", 1},
	{"addition", "+", 2},
	{"class", "?", 1},
	{"common-logarithm", "log10", 1},
	{"comparison", "qC", 2},
	{"convert-to-rat", "rat", 2},
	{"convert-to-string", "cfd", 1},
	{"division", "/", 2},
	{"exponential-function", "exp", 1},
	{"fused-multiply-add", "*-", 3},
	{"integer-division", "//", 2},
	{"multiplication", "*", 2},
	{"natural-logarithm", "log", 1},
	{"negation", "~", 1},
	{"next-minus", "Nd", 1},
	{"next-plus", "Nu", 1},
	{"power", "pow", 2},
	{"quantization", "quant", 2},
	{"reduction", "norm", 1},
	{"remainder", "%", 2},
	{"round-to-integral-exact", "rtie", 1},
	{"sign", "sign", 1},
	{"signbit", "signbit", 1},
	{"square-root", "V", 1},
	{"subtraction", "-", 2},
}

var pyModes = map[string]RoundingMode{
	"=0": ToNearestEven, "=^": ToNearestAway, "=v": ToNearestTowardZero,
	"0": ToZero, "^": AwayFromZero, "<": ToNegativeInf, ">": ToPositiveInf,
}

var pyFlags = map[rune]Condition{
	'c': Clamped, 'z': DivisionByZero, 'x': Inexact, 'i': InvalidOperation,
	'o': Overflow, 'r': Rounded, 's': Subnormal, 'u': Underflow,
}

func TestPytables(t *testing.T) {
	for _, table := range pyTables {
		t.Run(table.name, func(t *testing.T) {
			path := filepath.Join("testdata", "pytables", table.name+"-tables.gz")
			f, err := os.Open(path)
			if os.IsNotExist(err) && os.Getenv("DECIMAL_REQUIRE_FIXTURES") != "1" {
				t.Skipf("missing %s, run bash testdata/pytables/generate.bash", path)
			}
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			stats, err := table.run(f)
			t.Logf("checked=%d failed=%d within_one_ulp=%d skipped=%d", stats.checked, stats.failed, stats.tolerated, stats.skipped)
			if stats.skipped != 0 {
				t.Log("Cmp and Sign are undefined for NaN inputs")
			}
			for _, detail := range stats.details {
				t.Log(detail)
			}
			if err != nil {
				t.Fatal(err)
			}
			if stats.failed != 0 {
				t.Errorf("%d Python reference mismatches by mode: %v", stats.failed, stats.failuresByMode)
			}
		})
	}
}

type pyStats struct {
	checked, failed, skipped, tolerated int
	details                             []string
	failuresByMode                      map[string]int
}

const pyDetailLimit = 5

type pyOutcome int

const (
	pyChecked pyOutcome = iota
	pySkipped
	pyTolerated
)

func (table pyTable) run(r io.Reader) (stats pyStats, err error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return stats, err
	}
	defer gz.Close()
	s := bufio.NewScanner(gz)
	s.Buffer(nil, 1<<20)
	for line := 1; s.Scan(); line++ {
		row := s.Text()
		result, err := table.check(row)
		switch result {
		case pyTolerated:
			stats.tolerated++
		case pySkipped:
			stats.skipped++
			continue
		}
		stats.checked++
		if err != nil {
			stats.failed++
			if stats.failuresByMode == nil {
				stats.failuresByMode = make(map[string]int)
			}
			mode := "invalid"
			if f := strings.Fields(row); len(f) >= 2 {
				if m, ok := pyModes[f[1]]; ok {
					mode = m.String()
				}
			}
			stats.failuresByMode[mode]++
			if len(stats.details) < pyDetailLimit {
				stats.details = append(stats.details, fmt.Sprintf("#%d %.150s: %.180s", line, row, err))
			}
		}
	}
	if err := s.Err(); err != nil {
		return stats, fmt.Errorf("reading table after %d lines: %w", stats.checked+stats.skipped, err)
	}
	if stats.checked == 0 {
		return stats, fmt.Errorf("table contains no executable cases")
	}
	return stats, nil
}

// Validate the complete fixture token independently of SetString's
// acceptance of numeric prefixes and conversion-syntax conditions.
var pyDecimal = regexp.MustCompile(`^[+-]?(?:[0-9]+(?:[.][0-9]*)?(?:[Ee][+-]?[0-9]+)?|Inf(?:inity)?|s?NaN[0-9]*)$`)

func pyNumber(s string) (*Big, error) {
	if !pyDecimal.MatchString(s) {
		return nil, fmt.Errorf("invalid decimal %.60q", s)
	}
	x, ok := new(Big).SetString(s)
	if !ok || x.Context.Conditions != 0 {
		return nil, fmt.Errorf("invalid decimal %.60q", s)
	}
	return x, nil
}

func (table pyTable) check(row string) (pyOutcome, error) {
	f := strings.Fields(row)
	n := table.arity + 4
	if (len(f) != n && len(f) != n+1) || f[n-2] != "->" || !strings.HasPrefix(f[0], "d") || !strings.HasSuffix(f[0], table.op) {
		return pyChecked, fmt.Errorf("malformed %s row", table.name)
	}
	prec, err := strconv.Atoi(strings.TrimSuffix(f[0][1:], table.op))
	mode, ok := pyModes[f[1]]
	if err != nil || prec < 1 || prec > MaxPrecision || !ok {
		return pyChecked, fmt.Errorf("invalid precision or rounding mode")
	}
	ctx := Context{Precision: prec, RoundingMode: mode}
	var flags Condition
	if len(f) > n {
		for _, r := range f[n] {
			flag, ok := pyFlags[r]
			if !ok || flags&flag != 0 {
				return pyChecked, fmt.Errorf("invalid condition %q", r)
			}
			flags |= flag
		}
	}
	var inputs [3]*Big
	hasNaN := false
	for i, s := range f[2 : n-2] {
		x, err := pyNumber(s)
		if err != nil {
			return pyChecked, err
		}
		x.Context = ctx
		hasNaN = hasNaN || x.IsNaN(0)
		inputs[i] = x
	}
	x, y, u := inputs[0], inputs[1], inputs[2]
	z := WithContext(ctx)
	output := f[n-1]
	var text string
	switch table.op {
	case "A":
		ctx.Abs(z, x)
	case "+":
		ctx.Add(z, x, y)
	case "?":
		text = x.Class()
	case "log10":
		ctx.Log10(z, x)
	case "qC":
		if hasNaN {
			return pySkipped, nil
		}
		text = strconv.Itoa(x.Cmp(y))
	case "rat":
		if !x.IsInt() || !y.IsInt() || y.Sign() == 0 {
			return pyChecked, fmt.Errorf("invalid ratio")
		}
		ctx.SetRat(z, new(big.Rat).SetFrac(x.Int(nil), y.Int(nil)))
	case "cfd":
		text = x.String()
	case "/":
		ctx.Quo(z, x, y)
	case "exp":
		ctx.Exp(z, x)
	case "*-":
		ctx.FMA(z, x, y, u)
	case "//":
		ctx.QuoInt(z, x, y)
	case "*":
		ctx.Mul(z, x, y)
	case "log":
		ctx.Log(z, x)
	case "~":
		ctx.Neg(z, x)
	case "Nd":
		ctx.NextMinus(z, x)
	case "Nu":
		ctx.NextPlus(z, x)
	case "pow":
		ctx.Pow(z, x, y)
	case "quant":
		scale, ok := y.Int64()
		if !ok || !y.IsInt() || int64(int(scale)) != scale {
			return pyChecked, fmt.Errorf("invalid scale")
		}
		z = ctx.Quantize(x, int(scale))
	case "norm":
		z = ctx.Reduce(x)
	case "%":
		ctx.Rem(z, x, y)
	case "rtie":
		z = ctx.RoundToInt(x)
	case "sign":
		if hasNaN {
			return pySkipped, nil
		}
		text = strconv.Itoa(x.Sign())
	case "signbit":
		text = "False"
		if x.Signbit() {
			text = "True"
		}
	case "V":
		ctx.Sqrt(z, x)
	case "-":
		ctx.Sub(z, x, y)
	default:
		return pyChecked, fmt.Errorf("unsupported operation %q", table.op)
	}
	if text != "" {
		if text != output || x.Context.Conditions != flags {
			return pyChecked, fmt.Errorf("got %.60q (%s), want %.60q (%s)", text, x.Context.Conditions, output, flags)
		}
		return pyChecked, nil
	}
	want, err := pyNumber(output)
	if err != nil {
		return pyChecked, err
	}
	// Python reports both division subconditions as InvalidOperation.
	gotFlags := z.Context.Conditions
	if gotFlags&(DivisionUndefined|DivisionImpossible) != 0 {
		gotFlags = gotFlags&^(DivisionUndefined|DivisionImpossible) | InvalidOperation
	}
	if gotFlags == flags {
		if pyValueEqual(z, want, hasNaN) {
			return pyChecked, nil
		}
		// Only inexact power has a tolerance. All other comparisons
		// measure agreement with Python, including Exp, Log and Log10.
		if table.op == "pow" && flags&Inexact != 0 && pyPowerClose(z, want, ctx) {
			return pyTolerated, nil
		}
	}
	return pyChecked, fmt.Errorf("got %s (%s), want %s (%s)", pyShort(z.String()), z.Context.Conditions, pyShort(output), flags)
}

func pyShort(s string) string {
	if len(s) > 45 {
		return s[:14] + "..." + s[len(s)-28:]
	}
	return s
}

func pyValueEqual(got, want *Big, hasNaN bool) bool {
	if got.Signbit() != want.Signbit() || got.IsFinite() != want.IsFinite() {
		return false
	}
	if want.IsInf(0) {
		return got.IsInf(0)
	}
	if want.IsNaN(0) {
		// Newly generated NaNs may carry Go diagnostic IDs. A supplied
		// NaN payload, in contrast, must propagate unchanged.
		return got.IsNaN(0) && got.IsNaN(-1) == want.IsNaN(-1) &&
			(got.Payload() == want.Payload() || !hasNaN && want.Payload() == 0)
	}
	return got.Cmp(want) == 0 && got.Scale() == want.Scale() && got.Precision() == want.Precision()
}

func pyPowerClose(got, want *Big, ctx Context) bool {
	if !got.IsFinite() || !want.IsFinite() || got.Signbit() != want.Signbit() ||
		got.isZero() || want.isZero() || got.Precision() > ctx.Precision ||
		want.Precision() > ctx.Precision || got.Cmp(want) == 0 {
		return false
	}
	// Decimal.power can differ by one unit in the last place. Use
	// the reference magnitude and extra precision for the subtraction.
	ulp := New(1, -max(want.adjusted()-ctx.Precision+1, ctx.etiny()))
	work := Context{Precision: max(got.Precision(), want.Precision()) + 2}
	diff := work.Sub(new(Big), got, want)
	return diff.IsFinite() && diff.CmpAbs(ulp) <= 0
}
