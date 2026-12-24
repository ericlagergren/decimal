package decimal

import (
	"strings"
	"testing"
)

func TestMoveDigits(t *testing.T) {
	for _, tc := range []struct {
		p                       int
		x, count, shift, rotate string
		flags                   Condition
	}{
		{3, "-103.898", "-1", "-0.089", "-0.889", 0},
		{3, "-103.898", "0", "-0.898", "-0.898", 0},
		{3, "-103.898", "3", "-0.000", "-0.898", 0},
		{3, "-103.898", "-3", "-0.000", "-0.898", 0},
		{4, "7", "-1", "0", "7000", 0},
		{4, "-9E-10", "1", "-9.0E-9", "-9.0E-9", 0},
		{4, "-0.00", "2", "-0.00", "-0.00", 0},
		{4, "Infinity", "1", "Infinity", "Infinity", 0},
		{4, "Infinity", "5", "NaN", "NaN", InvalidOperation},
		{4, "10", "-5", "NaN", "NaN", InvalidOperation},
		{4, "10", "0.0", "NaN", "NaN", InvalidOperation},
		{4, "10", "2E+1", "NaN", "NaN", InvalidOperation},
		{4, "10", "18446744073709551617", "NaN", "NaN", InvalidOperation},
		{4, "-NaN2", "Infinity", "-NaN2", "-NaN2", 0},
		{4, "NaN3", "-sNaN14", "-NaN14", "-NaN14", InvalidOperation},
		{20, "18446744073709551615", "-1", "1844674407370955161", "51844674407370955161", 0},
		{25, "1234567890123456789012345", "2", "3456789012345678901234500", "3456789012345678901234512", 0},
		{MaxPrecision, "120", "-1", "12", "12", 0},
		{UnlimitedPrecision, "1", "1", "NaN", "NaN", InvalidContext},
	} {
		c := Context{Precision: tc.p, RoundingMode: AwayFromZero}
		for _, op := range []struct {
			name string
			fn   func(z, x, y *Big) *Big
			want string
		}{{"shift", c.Shift, tc.shift}, {"rotate", c.Rotate, tc.rotate}} {
			for dst := 0; dst < 3; dst++ {
				x, _ := new(Big).SetString(tc.x)
				y, _ := new(Big).SetString(tc.count)
				z := []*Big{new(Big), x, y}[dst]
				z.Context = Context{Precision: 2, Conditions: Clamped}
				wantCtx := z.Context
				wantCtx.Conditions |= tc.flags
				if op.fn(z, x, y) != z || z.String() != op.want || z.Context != wantCtx {
					t.Errorf("%s(%s, %s) dst=%d: got %s (%+v), want %s (%+v)", op.name, tc.x, tc.count, dst, z, z.Context, op.want, wantCtx)
				}
			}
		}
	}
}

func TestMoveDigitsAllCounts(t *testing.T) {
	const input = "1234567890123456789012345678901"
	for _, p := range []int{1, 7, 16, 19, 20, 31, 34} {
		x, _ := new(Big).SetString(input)
		digits := strings.Repeat("0", p) + input
		digits = digits[len(digits)-p:]
		z := WithPrecision(p)
		for n := -p; n <= p; n++ {
			y := New(int64(n), 0)
			offset := (n + p) % p
			want := digits[offset:] + digits[:offset]
			if z.Rotate(x, y).String() != strings.TrimLeft(want, "0") {
				t.Fatalf("rotate %d by %d: got %s, want %s", p, n, z, want)
			}
			if n < 0 {
				want = digits[:p+n]
			} else {
				want = digits[n:] + strings.Repeat("0", n)
			}
			want = strings.TrimLeft(want, "0")
			if want == "" {
				want = "0"
			}
			if z.Shift(x, y).String() != want || z.Context.Conditions != 0 {
				t.Fatalf("shift %d by %d: got %s (%v), want %s", p, n, z, z.Context.Conditions, want)
			}
		}
	}
}
