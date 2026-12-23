//go:build go1.18
// +build go1.18

package fuzz

import "testing"

func FuzzDecimalText(f *testing.F) {
	for _, s := range seeds {
		f.Add([]byte(s))
	}
	for _, s := range []string{"1e+", "1..2", "-", ".", "\x00", "Infinityx"} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) { Fuzz(data) })
}
