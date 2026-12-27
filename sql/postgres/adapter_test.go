package postgres

import (
	"strconv"
	"strings"
	"testing"

	"github.com/ericlagergren/decimal/v4"
)

func TestValueRounding(t *testing.T) {
	for _, tc := range []struct {
		input string
		mode  decimal.RoundingMode
		want  int64
	}{
		{"1e-16385", decimal.ToNearestEven, 0},
		{"9e-16384", decimal.ToNearestEven, 1},
		{"25e-16384", decimal.ToNearestEven, 2},
		{"25e-16384", decimal.ToNearestAway, 3},
		{"-1e-999999999", decimal.ToNegativeInf, -1},
		{"0e-999999999", decimal.AwayFromZero, 0},
	} {
		x, ok := new(decimal.Big).SetString(tc.input)
		if !ok {
			t.Fatal(tc.input)
		}
		x.Context.RoundingMode = tc.mode
		before, ctx := x.String(), x.Context
		d := Decimal{V: x, Round: true}
		value, err := d.Value()
		if err != nil {
			t.Fatal(err)
		}
		got, ok := new(decimal.Big).SetString(value.(string))
		if !ok || !got.IsFinite() || got.Cmp(decimal.New(tc.want, MaxFractionalDigits)) != 0 || got.Scale() > MaxFractionalDigits {
			t.Errorf("Value(%s, %v) = %v, want %dE-%d", tc.input, tc.mode, value, tc.want, MaxFractionalDigits)
		}
		if x.String() != before || x.Context != ctx {
			t.Errorf("Value changed %s to %s or modified its context", before, x)
		}
	}
}

func TestValueBounds(t *testing.T) {
	for _, tc := range []struct {
		input string
		round bool
		part  string
	}{
		{"1e131072", true, "integral"},
		{"1e-16384", false, "fractional"},
		{"1e131071", true, ""},
		{"1e-16383", false, ""},
		{strings.Repeat("9", MaxIntegralDigits) + "." + strings.Repeat("9", MaxFractionalDigits+1), true, "integral"},
	} {
		x, ok := new(decimal.Big).SetString(tc.input)
		if !ok {
			t.Fatal("SetString failed")
		}
		d := Decimal{V: x, Round: tc.round}
		v, err := d.Value()
		if tc.part == "" {
			if err != nil || v != x.String() {
				t.Errorf("Value(%s) = %v, %v", tc.input, v, err)
			}
		} else if e, ok := err.(*LengthError); !ok || e.Part != tc.part || e.N != e.max+1 || v != nil {
			t.Errorf("Value: got %v, want %s length error", err, tc.part)
		}
	}
}

func TestScanSyntax(t *testing.T) {
	for _, input := range []interface{}{"bad", []byte("bad"), nil} {
		x := decimal.New(42, 0)
		d := Decimal{V: x}
		if err := d.Scan(input); err == nil || x.String() != "42" || d.V != x {
			t.Errorf("Scan(%v) = %s, %v, want unchanged value and error", input, d.V, err)
		}
	}
	x := decimal.New(42, 0)
	x.Context.Conditions = decimal.ConversionSyntax
	d := Decimal{V: x}
	if err := d.Scan("12.3"); err != nil || x.String() != "12.3" || d.V != x || x.Context.Conditions != decimal.ConversionSyntax {
		t.Errorf("Scan valid number: %v, %v", d.V, err)
	}
	if err := d.Scan([]byte("NaN")); err != nil || !x.IsNaN(0) {
		t.Errorf("Scan literal NaN: %v, %v", d.V, err)
	}
}

func TestNilReceiver(t *testing.T) {
	var d *Decimal
	if v, err := d.Value(); v != nil || err != nil {
		t.Errorf("Value() = %v, %v, want NULL", v, err)
	}
	if err := d.Scan("1"); err == nil {
		t.Error("Scan into a nil Decimal succeeded")
	}
}

func TestValueSmallestExponent(t *testing.T) {
	const minInt = -int(^uint(0)>>1) - 1
	x, ok := new(decimal.Big).SetString("1e" + strconv.Itoa(minInt))
	if !ok || x.Scale() != minInt {
		t.Fatalf("got %s with scale %d", x, x.Scale())
	}
	v, err := (&Decimal{V: x}).Value()
	if e, ok := err.(*LengthError); !ok || e.Part != "fractional" {
		t.Errorf("Value() = %v, %v, want a fractional length error", v, err)
	}
	v, err = (&Decimal{V: x, Round: true}).Value()
	if err != nil || v != "0E-16383" {
		t.Errorf("rounded Value() = %v, %v, want 0E-16383", v, err)
	}
	if x.Scale() != minInt {
		t.Error("Value changed its operand")
	}
}
