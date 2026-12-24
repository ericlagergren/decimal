package decimal

import (
	"encoding/json"
	"testing"
)

// Empty and truncated strings used to return io.EOF or
// io.ErrUnexpectedEOF, as if the JSON itself were incomplete.
func TestUnmarshalJSONIncompleteString(t *testing.T) {
	for _, s := range []string{`""`, `"-"`, `"+"`, `"Infi"`, `"sNa"`, `"abc"`} {
		z := New(42, 0)
		if err := json.Unmarshal([]byte(s), z); err != ConversionSyntax || z.String() != "42" {
			t.Errorf("Unmarshal(%s) = %s, %v, want 42, %v", s, z, err, ConversionSyntax)
		}
		var v struct{ V *Big }
		if err := json.Unmarshal([]byte(`{"V":`+s+`}`), &v); err != ConversionSyntax {
			t.Errorf("field %s: error = %v, want %v", s, err, ConversionSyntax)
		}
	}
}
