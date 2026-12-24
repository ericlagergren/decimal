package dectest

import (
	"strings"
	"testing"
)

func TestDPDDispatch(t *testing.T) {
	const input = `precision: 16
rounding: half_even
minExponent: -383
maxExponent: 384
clamp: 1
dec001 apply -7.50 -> #A2300000000003D0
dec002 apply #A2300000000003D0 -> -7.50
dec003 canonical #77ffff3fcff3fcff -> #77fcff3fcff3fcff
dec004 copy #77ffff3fcff3fcff -> #77ffff3fcff3fcff
dec005 copynegate #77ffff3fcff3fcff -> #f7ffff3fcff3fcff
dec006 add #7e00ffffcff3fcff 0 -> #7c00ff3fcff3fcff Invalid_operation
dec007 apply 1E-398 -> #0000000000000001 Subnormal
dec018 tointegralx 1.23E+384 -> #47fd300000000000 Clamped
clamp: 0
dec008 quantize 64#8.666666666666000E+384 64#1E+384 -> 8.666666666666000E+384
dec009 quantize 64#8.666666666666000E+384 128#1E+384 -> 64#9E+384 Inexact Rounded Clamped
`
	totals, err := run(strings.NewReader(input), false, func(c *Case, err error) { t.Errorf("%s: %v", c.ID, err) })
	if err != nil || totals.checked != 10 || totals.failed != 0 || totals.skipped != 0 {
		t.Fatalf("counts=%+v err=%v", totals, err)
	}
}

func TestDPDRejectsMismatches(t *testing.T) {
	// Identical values can have different concrete representations.
	// Include malformed input and wrong condition bits as negative controls.
	const input = `precision: 16
rounding: half_even
minExponent: -383
maxExponent: 384
clamp: 1
dec010 canonical #77ffff3fcff3fcff -> #77ffff3fcff3fcff
dec011 copy #77ffff3fcff3fcff -> #77fcff3fcff3fcff
dec012 copysign #77ffff3fcff3fcff -1 -> #77ffff3fcff3fcff
dec013 apply #1234 -> 1
dec014 apply 1E-398 -> #0000000000000001
dec015 apply #A2300000000003D0 -> -7.5
dec016 apply #gggggggg -> 0
dec017 apply 1 -> #2238000000000002
`
	totals, err := run(strings.NewReader(input), false, func(*Case, error) {})
	if err != nil || totals.checked != 8 || totals.failed != 8 || totals.skipped != 0 {
		t.Fatalf("counts=%+v err=%v", totals, err)
	}
}
