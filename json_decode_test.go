package decimal

import (
	"encoding/json"
	"testing"
)

func TestUnmarshalJSONDecimals(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{`"1\u0032"`, "12"},
		{`"\u002d1.2\u0065+3"`, "-1.2E+3"},
		{`"NaN"`, "NaN"},
		{`"-0.00"`, "-0.00"},
		{`"-Infinity"`, "-Infinity"},
		{`"123456789012345678901234.567"`, "123456789012345678901234.567"},
		{`123456789012345678901234.567`, "123456789012345678901234.567"},
		{`-0.00`, "-0.00"},
		{`null`, "42"},
	} {
		x := New(42, 0)
		x.Context.Precision = 2
		x.Context.Conditions = Rounded | ConversionSyntax
		before := x.Context
		if err := json.Unmarshal([]byte(tc.input), x); err != nil || x.String() != tc.want || x.Context != before {
			t.Errorf("Unmarshal(%s) = %s, %v, context %+v", tc.input, x, err, x.Context)
		}
	}
}

func TestUnmarshalJSONFailure(t *testing.T) {
	for _, s := range []string{`"bad"`, `""`, `"1\u00202"`, `"1.2.3"`, `"null"`, `false`, `[]`, `{}`, `"\q"`, `01`, `NaN`} {
		x := New(42, 0)
		x.Context.Conditions = Inexact
		before := x.Context
		if err := x.UnmarshalJSON([]byte(s)); err == nil || x.String() != "42" || x.Context != before {
			t.Errorf("UnmarshalJSON(%s) = %s, %v, context %+v", s, x, err, x.Context)
		}
	}
}

func TestUnmarshalJSONQuotedSyntax(t *testing.T) {
	for _, s := range []string{`"`, `"123`, `"1" "2"`, `"1"2"`, "\"12\n3\""} {
		z := New(42, 0)
		err := z.UnmarshalJSON([]byte(s))
		if _, ok := err.(*json.SyntaxError); !ok || z.String() != "42" {
			t.Errorf("UnmarshalJSON(%q) = %s, %T, want unchanged value and *json.SyntaxError", s, z, err)
		}
	}
}

func BenchmarkUnmarshalJSON(b *testing.B) {
	for _, tc := range []struct{ name, s string }{
		{"quoted", `"123.45"`}, {"bare", `123.45`}, {"escaped", `"1\u00323.45"`},
	} {
		data := []byte(tc.s)
		b.Run(tc.name, func(b *testing.B) {
			var z Big
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if err := z.UnmarshalJSON(data); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
