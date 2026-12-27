package debug

import "testing"

func TestDump(t *testing.T) {
	long := make([]Term, 30)
	for i := range long {
		long[i] = Term{A: "1", B: "2"}
	}
	Dump(long)

	for _, tc := range []struct {
		terms []Term
		want  string
	}{
		{nil, ""},
		{[]Term{{"1", "2"}, {"-3", "4"}}, "      1      \n2 + --------\n        3    \n    4 - ----\n"},
		// Numerators that are missing or wider than the rest.
		{[]Term{{"", "1"}}, "      \n1 + ----\n"},
		{[]Term{{"", ""}}, "    \n + ---\n"},
		{[]Term{{"-", "1"}}, "      \n1 - ----\n"},
		{[]Term{{"123456789", "1"}}, "        123456789        \n1 + ----\n"},
	} {
		if got := Dump(tc.terms); got != tc.want {
			t.Errorf("Dump(%q) = %q, want %q", tc.terms, got, tc.want)
		}
	}
}
