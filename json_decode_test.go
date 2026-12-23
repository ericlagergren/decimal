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
