//go:build go1.18
// +build go1.18

// Package fuzz checks the binary and text decoders and the formatter.
package fuzz

import (
	"fmt"
	"testing"

	"github.com/ericlagergren/decimal/v4"
)

var seeds = []string{"0", "-0.000", "1.000", "-0E+99", "1e-100", "123456789012345678901234567890.12", "Inf", "-Infinity", "NaN42", "-sNaN17"}

// FuzzDecode requires that a decoder either fails without changing its
// receiver or returns a value that survives another round trip.
func FuzzDecode(f *testing.F) {
	// Keep the non-BSON selectors distinct from BSON type codes.
	const text, json, gob = 0xf0, 0xf1, 0xf2
	for _, s := range seeds {
		f.Add(byte(text), []byte(s))
		f.Add(byte(json), []byte(`"`+s+`"`))
		f.Add(byte(gob), []byte("\x01"+s))
		x, _ := new(decimal.Big).SetString(s)
		if typ, data, err := x.MarshalBSONValue(); err == nil {
			f.Add(typ, data)
		}
	}
	f.Add(byte(json), []byte(`"unterminated`))
	f.Add(byte(0x01), []byte{0x9a, 0x99, 0x99, 0x99, 0x99, 0x99, 0xb9, 0x3f}) // double 0.1
	f.Add(byte(0x01), []byte{0, 0, 0, 0, 0, 0, 0xf8, 0x7f})                   // double NaN
	f.Add(byte(0x0a), []byte{})                                               // null
	f.Add(byte(0x10), []byte{0xff, 0xff, 0xff, 0xff})                         // int32
	f.Add(byte(0x12), []byte{0, 0, 0, 0, 0, 0, 0, 0x80})                      // int64
	f.Fuzz(func(t *testing.T, kind byte, data []byte) {
		decode := func(z *decimal.Big, data []byte) error {
			switch kind {
			case text:
				return z.UnmarshalText(data)
			case json:
				return z.UnmarshalJSON(data)
			case gob:
				return z.GobDecode(data)
			default:
				return z.UnmarshalBSONValue(kind, data)
			}
		}
		x, y := decimal.New(4200, 2), new(decimal.Big)
		if err := decode(x, data); err != nil {
			if x.String() != "42.00" || x.Context.Conditions != 0 {
				t.Fatalf("failed decoding of %q left %s (%v)", data, x, x.Context.Conditions)
			}
			return
		}

		var again []byte
		var err error
		switch kind {
		case text, json:
			again, err = x.MarshalText()
		case gob:
			again, err = x.GobEncode()
		default:
			if kind, again, err = x.MarshalBSONValue(); err != nil {
				return // a double need not fit in a Decimal128
			}
		}
		if err != nil {
			t.Fatalf("encoding %s: %v", x, err)
		}
		if kind == json {
			again = []byte(`"` + string(again) + `"`)
		}
		if err := decode(y, again); err != nil {
			t.Fatalf("decoding %q: %v", again, err)
		}
		switch {
		case kind < text && x.IsNaN(0) && y.IsNaN(0): // BSON drops the payload
		case kind < text && x.IsFinite(): // and may change the exponent
			if x.Cmp(y) != 0 || x.Signbit() != y.Signbit() {
				t.Fatalf("%q decoded as %s, then %s", data, x, y)
			}
		case x.CmpTotal(y) != 0:
			t.Fatalf("%q decoded as %s, then %s", data, x, y)
		}
	})
}

// FuzzFormat parses formatted values back.
func FuzzFormat(f *testing.F) {
	for i, s := range seeds {
		f.Add(s, uint8(i), uint8(i))
	}
	f.Add("9.995", uint8(2), uint8(1))
	f.Add("0.05", uint8(1), uint8(6))
	f.Fuzz(func(t *testing.T, s string, prec, mode uint8) {
		x, ok := new(decimal.Big).SetString(s)
		// The length of %f is proportional to the exponent.
		if !ok || x.Context.Conditions != 0 || !x.IsFinite() || x.Scale() > 1000 || x.Scale() < -1000 {
			return
		}
		x.Context.RoundingMode = decimal.RoundingMode(mode % uint8(decimal.Round05Up+1))
		parse := func(text string) *decimal.Big {
			y, ok := new(decimal.Big).SetString(text)
			if !ok || y.Context.Conditions != 0 {
				t.Fatalf("%q, formatted as %q, is invalid", s, text)
			}
			return y
		}
		for _, format := range []string{"%s", "%e", "%E", "%f", "%g"} {
			if text := fmt.Sprintf(format, x); parse(text).Cmp(x) != 0 || parse(text).Signbit() != x.Signbit() {
				t.Fatalf("%s of %q = %q", format, s, text)
			}
		}

		c := decimal.Context{Precision: 5000 + len(s), RoundingMode: x.Context.RoundingMode}
		want := c.Quantize(new(decimal.Big).Copy(x), int(prec))
		if text := fmt.Sprintf("%.*f", int(prec), x); parse(text).CmpTotal(want) != 0 {
			t.Fatalf("%%.%df of %q (%s) = %q, want %s", prec, s, c.RoundingMode, text, want)
		}
		if prec == 0 {
			return
		}
		c.Precision = int(prec)
		want = c.Round(new(decimal.Big).Copy(x))
		for _, format := range []string{"%.*s", "%.*e", "%.*g"} {
			if text := fmt.Sprintf(format, int(prec), x); parse(text).Cmp(want) != 0 {
				t.Fatalf("%s with precision %d of %q (%s) = %q, want %s", format, prec, s, c.RoundingMode, text, want)
			}
		}
	})
}
