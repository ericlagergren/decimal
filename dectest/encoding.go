package dectest

import (
	"fmt"
	"strconv"
	"strings"

	. "github.com/ericlagergren/decimal/v4"
	"github.com/ericlagergren/decimal/v4/internal/dpd"
)

// A leading # introduces the raw bits. A width followed by # specifies
// a decimal literal in that concrete format, independent of the working
// precision. In particular, 64#1E+384 and 128#1E+384 have different scales.
func fixtureLiteral(s string) (string, error) {
	i := strings.IndexByte(s, '#')
	switch i {
	case -1:
		return s, nil
	case 0:
		return dpd.Decode(s[1:])
	}
	bits, err := concreteWidth(s[:i])
	if err != nil {
		return "", err
	}
	return dpd.Convert(s[i+1:], bits)
}

func concreteWidth(prefix string) (int, error) {
	switch prefix {
	case "32", "64", "128":
		return strconv.Atoi(prefix)
	default:
		return 0, fmt.Errorf("invalid format %q", prefix)
	}
}

// Format-dependent results are encoded after the operation, which can
// raise additional conditions. For example, tointegralx preserves the
// exponent in 1.23E+384, but storing that result as decimal64 clamps it.
// See https://speleotrove.com/decimal/dtfile.html.
func encodeResult(z *Big, bits int, mode RoundingMode) (string, Condition, error) {
	got, err := dpd.Encode(z.String(), bits)
	flags := z.Context.Conditions
	if err == nil {
		return got, flags, nil
	}
	var ctx Context
	switch bits {
	case 32:
		ctx = Context32
	case 64:
		ctx = Context64
	case 128:
		ctx = Context128
	default:
		return "", 0, err
	}
	ctx.Clamp = true
	ctx.RoundingMode = mode
	v := ctx.Set(new(Big), z)
	got, err = dpd.Encode(v.String(), bits)
	return got, flags | v.Context.Conditions, err
}

// Compare the actual bits with the fixture as written. Decoding both
// sides would silently accept a redundant declet in a canonical result.
func checkEncoded(c *Case, z *Big) error {
	i := strings.IndexByte(string(c.Output), '#')
	want := string(c.Output[i+1:])
	bits := len(want) * 4
	if i > 0 {
		var err error
		bits, err = concreteWidth(string(c.Output[:i]))
		if err != nil {
			return err
		}
		s, err := dpd.Convert(want, bits)
		if err != nil {
			return err
		}
		want, err = dpd.Encode(s, bits)
		if err != nil {
			return err
		}
	}
	got, flags, err := encodeResult(z, bits, c.Mode)
	if err != nil {
		return err
	}
	// Copy operations preserve the raw representation except for the
	// sign. Big stores only the decoded value, so carry those original
	// bits separately and check the actual result against both forms.
	switch c.Op {
	case OpCopy, OpCopyAbs, OpCopyNegate, OpCopySign:
		if strings.HasPrefix(string(c.Inputs[0]), "#") && len(c.Inputs[0]) == len(want)+1 {
			raw, err := dpd.CopySign(string(c.Inputs[0][1:]), z.Signbit())
			if err != nil {
				return err
			}
			copied, err := dpd.Decode(raw)
			if err != nil {
				return err
			}
			actual, err := dpd.Decode(got)
			if err != nil {
				return err
			}
			if copied != actual {
				return fmt.Errorf("copy changed %s to %s", copied, actual)
			}
			got = raw
		}
	}
	wantFlags := resultConditions(c)
	if !strings.EqualFold(got, want) || flags != wantFlags {
		return fmt.Errorf("got #%s (%v), want #%s (%v)", got, flags, want, wantFlags)
	}
	return nil
}
