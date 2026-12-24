package decimal

import "testing"

func TestESeriesRounding(t *testing.T) {
	// Python decimal.Decimal(1).exp() at 325 digits, enough to round
	// independently at 301 digits, just above the cached constant.
	ref, ok := new(Big).SetString("2.718281828459045235360287471352662497757247093699959574966967627724076630" +
		"353547594571382178525166427427466391932003059921817413596629043572900334295" +
		"260595630738132328627943490763233829880753195251019011573834187930702154089" +
		"149934884167509244761460668082264800168477411853742345442437107539077744992" +
		"069551702761838606261331385")
	if !ok || ref.Precision() != 325 {
		t.Fatal("invalid reference for e")
	}
	for _, mode := range []RoundingMode{ToPositiveInf, AwayFromZero, ToZero, ToNegativeInf, ToNearestEven, ToNearestAway, ToNearestTowardZero} {
		t.Run(mode.String(), func(t *testing.T) {
			ctx := Context{Precision: 301, RoundingMode: mode}
			want := ctx.Set(new(Big), ref)
			// Exp follows the rounding mode only in Go mode.
			goCtx := ctx
			goCtx.OperatingMode = Go
			for _, z := range []*Big{ctx.E(new(Big)), goCtx.Exp(new(Big), New(1, 0))} {
				if z.Cmp(want) != 0 || z.Precision() != ctx.Precision || z.Context.Conditions != Inexact|Rounded {
					t.Errorf("got %s (%s), want %s (inexact, rounded)", z, z.Context.Conditions, want)
				}
			}
		})
	}
}
