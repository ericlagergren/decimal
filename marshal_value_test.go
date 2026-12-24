package decimal

import (
	"encoding/json"
	"encoding/xml"
	"testing"
)

// A Big that is not addressable used to be encoded as its exported fields,
// which are the Context alone.
func TestMarshalValue(t *testing.T) {
	type fields struct {
		XMLName xml.Name `json:"-" xml:"r"`
		V       Big
		P       *Big
		N       *Big
	}
	for _, s := range []string{
		"0", "-0", "1.25", "-1.250", "1E+30", "12345678901234567890123.456",
		"NaN", "sNaN12", "-Infinity",
	} {
		x, ok := new(Big).SetString(s)
		if !ok {
			t.Fatalf("SetString(%q) failed", s)
		}
		text := x.String()
		q := `"` + text + `"`
		for _, test := range []struct {
			name string
			v    interface{}
			want string
		}{
			{"value", *x, q},
			{"pointer", x, q},
			{"struct", fields{V: *x, P: x}, `{"V":` + q + `,"P":` + q + `,"N":null}`},
			{"slice", []Big{*x}, `[` + q + `]`},
			{"array", [1]Big{*x}, `[` + q + `]`},
			{"map", map[string]Big{"k": *x}, `{"k":` + q + `}`},
			{"interface", []interface{}{*x}, `[` + q + `]`},
		} {
			got, err := json.Marshal(test.v)
			if err != nil || string(got) != test.want {
				t.Errorf("json %s: %s, %v, want %s", test.name, got, err, test.want)
			}
		}

		b, err := json.Marshal(*x)
		if err != nil {
			t.Fatal(err)
		}
		var z Big
		if err := json.Unmarshal(b, &z); err != nil || z.CmpTotal(x) != 0 {
			t.Errorf("round trip of %s = %s, %v", text, &z, err)
		}

		want := "<r><V>" + text + "</V><P>" + text + "</P></r>"
		if got, err := xml.Marshal(fields{V: *x, P: x}); err != nil || string(got) != want {
			t.Errorf("xml: %s, %v, want %s", got, err, want)
		}
	}
}

// textOverride has a MarshalText of its own that allows for a nil Big.
type textOverride struct{ *Big }

func (d textOverride) MarshalText() ([]byte, error) {
	if d.Big == nil {
		return []byte("none"), nil
	}
	return d.Big.MarshalText()
}

// Big must not promote any other encoding method, which would take
// precedence over the MarshalText of a type that embeds *Big.
func TestMarshalEmbedded(t *testing.T) {
	for _, test := range []struct {
		v    textOverride
		want string
	}{
		{textOverride{}, `"none"`},
		{textOverride{New(125, 2)}, `"1.25"`},
	} {
		if got, err := json.Marshal(test.v); err != nil || string(got) != test.want {
			t.Errorf("got %s, %v, want %s", got, err, test.want)
		}
	}
}
