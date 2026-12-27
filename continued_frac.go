package decimal

import (
	"fmt"
)

// Term is a specific term in a continued fraction. A and B correspond with the
// a and b variables of the typical representation of a continued fraction. An
// example can be seen in the book, ``Numerical Recipes in C: The Art of
// Scientific Computing'' (ISBN 0-521-43105-5) in figure 5.2.1 on page 169.
type Term struct {
	A, B *Big
}

func (t Term) String() string {
	return fmt.Sprintf("[%s / %s]", t.A, t.B)
}

// Generator represents a continued fraction.
type Generator interface {
	// Next returns true if there are future terms. Every call to Term—even the
	// first—must be preceded by a call to Next. In general, Generators should
	// always return true unless an exceptional condition occurs.
	Next() bool

	// Term returns the next term in the fraction. The caller must not modify
	// any of the Term's fields.
	Term() Term
}

// Contexter lets a Generator override the Context passed to Wallis or
// Lentz, including the precision used for default scratch space and the
// final result.
type Contexter interface {
	Context() Context
}

// Okay, I _am_ sorry about the name of this interface. It's stupid.

// Walliser is analogous to Lentzer, except it's for the Wallis function.
type Walliser interface {
	// Wallis provides scratch space and an absolute tolerance eps
	// for the difference between successive convergents.
	Wallis() (a, a1, b, b1, p, eps *Big)
}

// Wallis sets z to the result of the continued fraction provided
// by the Generator and returns z.
//
// The fraction is evaluated in a top-down manner, using the
// recurrence algorithm discovered by John Wallis. For more
// information on continued fraction representations, see the
// Lentz function. By default, Wallis carries a few guard digits,
// stops when consecutive convergents agree beyond the precision of
// c, and applies c to the result. With a Walliser, it uses c without
// its exponent limits for all operations and the tolerance supplied,
// if any, and applies the limits to the result.
// A convergent with a zero denominator is skipped unless it is the last.
func (c Context) Wallis(z *Big, g Generator) *Big {
	if cg, ok := g.(Contexter); ok {
		c = cg.Context()
	}
	if z.invalidContext(c) || !g.Next() {
		return z
	}

	a, a_1, b, b_1, p := new(Big), new(Big), new(Big), new(Big), new(Big)
	var eps *Big
	work, digits := c, c.precision()+guardDigits
	if ws, ok := g.(Walliser); ok {
		a, a_1, b, b_1, p, eps = ws.Wallis()
		digits = 0
		// The numerators and denominators can grow far beyond their quotient.
		work.MinScale, work.MaxScale = 0, 0
		work.MinScaleSet, work.MaxScaleSet = false, false
		work.Clamp = false
	} else if c.precision() == UnlimitedPrecision {
		digits = 0
	} else {
		// At low precision the rounded convergents can alternate forever.
		work = Context{Precision: min(digits+3, MaxPrecision)}
	}

	t := g.Term()
	a_1.SetUint64(1)
	a.Copy(t.B)
	b_1.SetUint64(0)
	b.SetUint64(1)
	p.Copy(a)
	havePrev := true // p holds the previous convergent

	// A finite fraction may consist of B0 alone. Delay writing z until
	// the generator has had a chance to read its input for the next term.
	if !a.IsFinite() || !g.Next() {
		return c.Set(z, a)
	}
	for {
		t = g.Term()

		z.Copy(a)
		work.FMA(a, a, t.B, work.Mul(a_1, a_1, t.A))
		a_1.Copy(z)

		z.Copy(b)
		work.FMA(b, b, t.B, work.Mul(b_1, b_1, t.A))
		b_1.Copy(z)

		if a.IsFinite() && b.IsFinite() && b.isZero() && !a.isZero() && g.Next() {
			// This convergent is infinite, but later ones need not be.
			// Do not compare across it. If the next partial denominator
			// is zero, that would match without any convergence.
			havePrev = false
			continue
		}

		work.Quo(z, a, b)
		if !z.IsFinite() || havePrev && z.Cmp(p) == 0 {
			break
		}
		if havePrev && eps != nil && work.Sub(p, z, p).CmpAbs(eps) <= 0 {
			break
		}
		if havePrev && digits > 0 && !z.isZero() &&
			work.Sub(p, z, p).adjusted() < z.adjusted()-digits {
			break
		}
		p.Copy(z)
		havePrev = true
		if !g.Next() {
			break
		}
	}
	return c.round(c.fix(z))
}

// Lentzer, if implemented, allows Generators to provide their own backing
// storage for the Lentz function.
type Lentzer interface {
	// Lentz provides the backing storage for a Generator passed to the Lentz
	// function.
	//
	// Arithmetic uses the effective Context, independent of the
	// contexts stored on f, Δ, C, and D.
	//
	// eps should be a sufficiently small decimal, likely 1e-15 or smaller.
	// A tolerance below the resolution of the Context has no further effect.
	// If eps is nil, Lentz uses that resolution.
	//
	// For more information, refer to "Numerical Recipes in C: The Art of
	// Scientific Computing" (ISBN 0-521-43105-5), pg 171.
	Lentz() (f, Δ, C, D, eps *Big)
}

var tiny = New(10, 60)

// guardDigits is the number of digits beyond the precision of the result to
// which consecutive convergents must agree by default.
const guardDigits = 5

// Lentz sets z to the result of the continued fraction provided
// by the Generator and returns z.
//
// The continued fraction should be represented as such:
//
//                          a1
//     f(x) = b0 + --------------------
//                            a2
//                 b1 + ---------------
//                               a3
//                      b2 + ----------
//                                 a4
//                           b3 + -----
//                                  ...
//
// Or, equivalently:
//
//                  a1   a2   a3
//     f(x) = b0 + ---- ---- ----
//                  b1 + b2 + b3 + ···
//
// If terms need to be subtracted, the a_N terms should be
// negative. To compute a continued fraction without b_0, divide
// the result by a_1.
//
// If the first call to the Generator's Next method returns
// false, the result of Lentz is undefined.
//
// Intermediate results carry a few guard digits, rounded to nearest and
// without exponent limits. The Context applies to the result.
//
// Note: the accuracy of the result may be affected by the
// precision of intermediate results. If larger precision is
// desired, use a higher precision Context or a Generator that
// implements Contexter.
func (c Context) Lentz(z *Big, g Generator) *Big {
	// Modified Lentz algorithm from "Numerical Recipes in C:
	// The Art of Scientific Computing" (ISBN 0-521-43105-5), pg 171.
	if cg, ok := g.(Contexter); ok {
		c = cg.Context()
	}
	if z.invalidContext(c) || !g.Next() {
		return z
	}

	f, Δ, C, D := new(Big), new(Big), new(Big), new(Big)
	var eps *Big
	if lz, ok := g.(Lentzer); ok {
		f, Δ, C, D, eps = lz.Lentz()
	}
	if eps == nil {
		eps = New(1, c.precision()+guardDigits)
	}

	// The last factor Δ approaches one only up to rounding errors. Evaluate
	// it with guard digits, and never wait for a difference below them.
	work := Context{Precision: UnlimitedPrecision}
	if p := c.precision(); p != UnlimitedPrecision {
		work.Precision = min(p+guardDigits+3, MaxPrecision)
		if limit := New(1, p+guardDigits); eps.CmpAbs(limit) < 0 {
			eps = limit
		}
	}
	// Generator-provided scratch space may have been used before.
	f.Context.Conditions, C.Context.Conditions, D.Context.Conditions = 0, 0, 0

	// Only a zero denominator requires the modified Lentz safeguard.
	tiny := tiny
	if eps.Scale() > tiny.Scale() {
		tiny = New(10, min(eps.Scale()*2, MaxScale))
	}

	t := g.Term()

	// An isolated B0 is the result, even when it is zero. Copy it
	// before Next, which may reuse the term's storage.
	f.Copy(t.B)
	if !g.Next() {
		return c.Set(z, f)
	}
	C.Copy(f)
	D.SetUint64(0)
	Δ.SetUint64(1) // A_{-1}/B_0
	afterZero := false

	for f.IsFinite() {
		t = g.Term()

		work.FMA(D, t.A, D, t.B)
		if D.IsFinite() && D.isZero() {
			D.Copy(tiny)
		}

		// For convergent A_j/B_j, C_j = A_j/A_{j-1} and
		// D_j = B_{j-1}/B_j. When A_{j-1} is zero, use the
		// saved A_{j-2}/B_{j-1} instead of perturbing the result.
		if afterZero {
			// The reciprocal of the previous C is zero.
			C.Copy(t.B)
			afterZero = false
		} else if C.IsFinite() && C.isZero() {
			work.Mul(f, Δ, t.A)
			work.Quo(f, f, D)
			if !f.IsFinite() || !g.Next() {
				break
			}
			work.Quo(D, one.get(), D)
			afterZero = true
			continue
		} else {
			work.Add(C, t.B, work.Quo(C, t.A, C))
		}

		if C.IsFinite() && C.isZero() {
			if !g.Next() {
				f.SetUint64(0)
				break
			}
			Δ.Context.Conditions = 0
			work.Quo(Δ, f, D) // A_{j-1}/B_j
			f.Context.Conditions |= Δ.Context.Conditions
			f.SetUint64(0)
			work.Quo(D, one.get(), D)
			continue
		}

		// Set D_j = 1/D_j
		work.Quo(D, one.get(), D)

		// Set Δ_j = C_j*D_j
		// Keep rounding from the update, excluding the convergence test.
		Δ.Context.Conditions = 0
		work.Mul(Δ, C, D)
		f.Context.Conditions |= Δ.Context.Conditions

		// Set f_j = f{_j-1}*Δ_j
		work.Mul(f, f, Δ)

		// If |Δ_j - 1| < eps then exit
		if work.Sub(Δ, Δ, one.get()).CmpAbs(eps) < 0 || !g.Next() {
			break
		}
	}
	z.Context.Conditions |= f.Context.Conditions | C.Context.Conditions | D.Context.Conditions
	return c.round(c.fix(z.Copy(f)))
}

/*
func dump(f, Δ, D, C, eps *Big) {
	fmt.Printf(`
f  : %s
Δ  : %s
D  : %s
C  : %s
eps: %s
`, f, Δ, D, C, eps)
}
*/
