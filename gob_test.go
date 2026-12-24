package decimal

import (
	"bytes"
	"encoding/gob"
	"testing"
)

var (
	_ gob.GobEncoder = (*Big)(nil)
	_ gob.GobDecoder = (*Big)(nil)
)

// gob used to send the exported Context and drop the number.
func TestGob(t *testing.T) {
	type message struct {
		P, N *Big
		V    Big
		S    []*Big
		M    map[string]*Big
	}
	for _, s := range []string{
		"0", "-0.00", "19.99", "-1E+30", "1E-999999", "18446744073709551615",
		"-12345678901234567890123456789.0123", "Infinity", "-Infinity",
		"NaN", "-NaN12", "sNaN123456789012345678901234567890",
	} {
		x, _ := new(Big).SetString(s)
		for _, mode := range []OperatingMode{GDA, Go} {
			x.Context.OperatingMode = mode
			in := message{P: x, V: *x, S: []*Big{x}, M: map[string]*Big{"k": x}}
			var b bytes.Buffer
			if err := gob.NewEncoder(&b).Encode(&in); err != nil {
				t.Fatalf("%s: %v", s, err)
			}
			out := message{P: WithContext(Context{Precision: 3})}
			if err := gob.NewDecoder(&b).Decode(&out); err != nil {
				t.Fatalf("%s: %v", s, err)
			}
			for _, z := range []*Big{out.P, &out.V, out.S[0], out.M["k"]} {
				if z.CmpTotal(x) != 0 {
					t.Errorf("%s in mode %v: got %s", s, mode, z)
				}
			}
			if out.N != nil || out.P.Context != (Context{Precision: 3}) {
				t.Errorf("%s: nil pointer = %v, context = %+v", s, out.N, out.P.Context)
			}
		}
	}
}

// A field that is not addressable has to be an error, not a lost number.
func TestGobNotAddressable(t *testing.T) {
	v := struct{ V Big }{*New(1999, 2)}
	if err := gob.NewEncoder(new(bytes.Buffer)).Encode(v); err == nil {
		t.Error("no error for a struct passed by value")
	}
}

func TestGobEmbedded(t *testing.T) {
	type embedded struct{ *Big }
	type message struct{ X embedded }

	var b bytes.Buffer
	enc, dec := gob.NewEncoder(&b), gob.NewDecoder(&b)
	var out message
	if err := enc.Encode(&message{}); err != nil {
		t.Fatal(err)
	}
	if err := dec.Decode(&out); err != nil || out.X.Big != nil {
		t.Errorf("nil: got %v, %v", out.X.Big, err)
	}
	if err := enc.Encode(&message{embedded{New(1999, 2)}}); err != nil {
		t.Fatal(err)
	}
	if err := dec.Decode(&out); err == nil {
		t.Error("decoding into a nil embedded *Big: no error")
	}
}

func TestGobDecodeInvalid(t *testing.T) {
	for _, data := range []string{"\x021.5", "\x01", "\x01junk", "\x011E+99999999999999999999", "1.5"} {
		z := New(42, 0)
		if err := z.GobDecode([]byte(data)); err == nil || z.String() != "42" || z.Context.Conditions != 0 {
			t.Errorf("GobDecode(%q) = %s, %v", data, z, err)
		}
	}
	z := New(42, 0)
	if err := z.GobDecode(nil); err != nil || z.String() != "0" {
		t.Errorf("empty input: got %s, %v", z, err)
	}
}
