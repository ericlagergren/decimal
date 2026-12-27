// Package debug provides simple routines for debugging continued fractions.
package debug

import (
	"bytes"
	"math"
	"strings"
)

type Term struct {
	A string
	B string
}

// TODO(eric): drop this once 1.10 becomes our minimum supported version
func round(x float64) float64 {
	t := math.Trunc(x)
	if math.Abs(x-t) >= 0.5 {
		return t + math.Copysign(1, x)
	}
	return t
}

func Dump(t []Term) string {
	max := len(t)
	if max >= 25 {
		max = 25
	}

	var length int
	for _, m := range t[:max] {
		length += len(m.B) + len(" + ")
	}

	const ddots = "⋱"
	if max < len(t) {
		length += len(ddots)
	}

	var (
		buf    bytes.Buffer
		lpad   int
		dashes = bytes.Repeat([]byte{'-'}, length)
	)
	pad := func(n int) { buf.WriteString(strings.Repeat(" ", n)) }
	for _, m := range t[:max] {
		a, b := m.A, m.B

		pad(lpad)

		neg := strings.HasPrefix(a, "-")
		if neg {
			a = a[1:]
		}

		half := int(round(float64(len(b)+length)/2.0) + round(float64(len(a))/2))
		pad(half)
		buf.WriteString(a)
		pad(half)
		buf.WriteByte('\n')

		pad(lpad)
		buf.WriteString(b)
		if neg {
			buf.WriteString(" - ")
		} else {
			buf.WriteString(" + ")
		}
		buf.Write(dashes[:length])
		buf.WriteByte('\n')

		lpad += len(b) + len(" + ")
		length -= len(b) + len(" + ")
	}

	if max < len(t) {
		pad(lpad)
		buf.WriteString(t[max].B)
		buf.WriteString(" + ")
		buf.WriteString(ddots)
	}
	return buf.String()
}
