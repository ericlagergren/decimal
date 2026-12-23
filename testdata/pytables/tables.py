#!/usr/bin/env python3

from decimal import *
import os
import gzip
import random
import sys
import io

ops = {
    "*": "multiplication",
    "+": "addition",
    "-": "subtraction",
    "/": "division",
    "qC": "comparison",
    "quant": "quantization",
    "A": "absolute-value",
    "cfd": "convert-to-string",
    "~": "negation",
    "*-": "fused-multiply-add",
    "L": "base-b-logarithm",
    "?": "class",
    "V": "square-root",
    "%": "remainder",
    "Nu": "next-plus",
    "Nd": "next-minus",

    # Custom
    "rat": "convert-to-rat",
    "sign": "sign",
    "signbit": "signbit",
    "exp": "exponential-function",
    "log": "natural-logarithm",
    "log10": "common-logarithm",
    "pow": "power",
    "//": "integer-division",
    "norm": "reduction",
    "rtie": "round-to-integral-exact",
    "shift": "shift",
}

modes = {
    "=0": ROUND_HALF_EVEN,
    "=^": ROUND_HALF_UP,
    "0": ROUND_DOWN,
    "<": ROUND_FLOOR,
    ">": ROUND_CEILING,
    "=v": ROUND_HALF_DOWN,
    "^": ROUND_UP,
}


def rand_bool():
    return random.randint(0, 1) % 2 == 0


def maybe_strip_sign(x):
    if x.is_signed() and random.randint(0, 20) != 10:
        # Unary minus rounds to the active precision and sets flags before
        # the operation under test. copy_abs is exact and quiet.
        return x.copy_abs()
    return x


def make_dec(nbits=5000):
    r = random.randint(0, 50)
    sign = int(rand_bool())
    if r < 2:
        return Decimal((sign, (), "n" if r == 0 else "F"))
    digits = Decimal(random.getrandbits(random.randint(1, nbits))).as_tuple().digits
    exponent = -random.randint(0, len(digits)) if rand_bool() else 0
    return Decimal((sign, digits, exponent))


def rand_dec(quant=None, nbits=None):
    if quant is None:
        quant = False
    if nbits is None:
        nbits = 5000
    with localcontext() as ctx:
        ctx.clear_traps()

        if quant:
            d = Decimal((0, (1,), random.randint(-750, 750)))
        else:
            d = make_dec(nbits)
            for _ in range(random.randint(0, 3)):
                q = random.randint(0, 4)
                if q == 1:
                    d *= make_dec(nbits)
                elif q == 2:
                    d /= make_dec(nbits)
                elif q == 3:
                    d -= make_dec(nbits)
                elif q == 4:
                    d += make_dec(nbits)
                # else: == 0
    return d


def conv(x):
    if x is None:
        return None
    if isinstance(x, Decimal):
        if x.is_infinite():
            return '-Inf' if x.is_signed() else 'Inf'
        else:
            return x
    return x


def write_line(out, prec, op, mode, r, x, y=None, u=None, flags=None):
    if x is None:
        raise ValueError("bad args")

    x = conv(x)
    y = conv(y)
    u = conv(u)
    r = conv(r)
    if y is not None:
        if u is not None:
            str = "d{}{} {} {} {} {} -> {} {}\n".format(
                prec, op, mode, x, y, u, r, flags)
        else:
            str = "d{}{} {} {} {} -> {} {}\n".format(
                prec, op, mode, x, y, r, flags)
    else:
        str = "d{}{} {} {} -> {} {}\n".format(
            prec, op, mode, x, r, flags)
    out.write(str)


def shrinkctx():
    getcontext().prec = random.randint(1, 500)


def directed_reference(method):
    """Round exp, ln or log10 to the active mode using an enclosure."""
    target = getcontext()
    # Python always uses half-even for these methods. Exact and special
    # results need no adjustment, and their native flags must be preserved.
    with localcontext() as work:
        work.clear_flags()
        work.prec += 16
        for _ in range(8):
            value = method()
            if not work.flags[Inexact]:
                break
            # Only exp can overflow or round to zero here. A positive
            # result beyond the wider range is also outside the target
            # range. Trigger the corresponding directed rounding below.
            if work.flags[Overflow] or value.is_zero():
                break
            # A correctly rounded result is bracketed by its two neighbors.
            # Accept only if rounding both endpoints agrees, including flags.
            lo, hi = value.next_minus(), value.next_plus()
            left, right = target.copy(), target.copy()
            left.clear_flags()
            right.clear_flags()
            a, b = left.plus(lo), right.plus(hi)
            if a.as_tuple() == b.as_tuple() and left.flags == right.flags:
                for flag, raised in left.flags.items():
                    if raised:
                        target.flags[flag] = True
                return a
            work.prec *= 2
            work.clear_flags()
        else:
            raise ArithmeticError("could not resolve rounding at target precision")

    if not work.flags[Inexact]:
        return method()
    if work.flags[Overflow]:
        return target.multiply(Decimal((0, (1,), target.Emax)), Decimal(10))
    return target.divide(Decimal((0, (1,), target.Etiny())), Decimal(10))


def transcendental(method):
    if os.environ.get("DECIMAL_DIRECTED_REFERENCE") == "1" and getcontext().rounding in (
            ROUND_DOWN, ROUND_UP, ROUND_CEILING, ROUND_FLOOR):
        return directed_reference(method)
    return method()


def positive_integer_power(x, n, native):
    """Check an inexact normal power using monotone multiplication."""
    endpoints = []
    for mode in (ROUND_FLOOR, ROUND_CEILING):
        with localcontext() as work:
            work.prec += len(str(n)) + 16
            work.rounding = mode
            work.clear_flags()
            acc, base, k = Decimal(1), x, n
            while k:
                if k & 1:
                    acc *= base
                k >>= 1
                if k:
                    base *= base
            if work.flags[Overflow] or work.flags[Underflow]:
                return native
        # Round both bounds in the target mode without setting its flags.
        endpoints.append(getcontext().copy().plus(acc))
    lo, hi = endpoints
    if lo.is_normal() and lo.as_tuple() == hi.as_tuple():
        return lo
    return native


def power_reference(x, y):
    target = getcontext()
    if os.environ.get("DECIMAL_DIRECTED_REFERENCE") != "1" or target.rounding not in (
            ROUND_UP, ROUND_CEILING, ROUND_FLOOR, ROUND_DOWN):
        return target.power(x, y)

    # Some decimal implementations return a clamped zero for extreme
    # powers even when rounding away from zero. A finite nonzero base
    # raised to a finite exponent cannot have an exact zero result.
    with localcontext() as work:
        work.clear_flags()
        value = work.power(x, y)
    if (value.is_zero() and work.flags[Underflow] and x.is_finite()
            and not x.is_zero() and y.is_finite()):
        # Recreate the directed endpoint and flags in the target context.
        # Dividing a signed minimum subnormal by ten also handles the
        # direction toward zero, which must keep Clamped.
        tiny = Decimal((int(value.is_signed()), (1,), target.Etiny()))
        return target.divide(tiny, Decimal(10))
    # Avoid converting a huge exponent to an integer just to check a
    # reference value. A bounded exponent takes at most 64 squarings.
    if (work.flags[Inexact] and not work.flags[Overflow] and value.is_normal()
            and x.is_finite() and x > 0 and y.is_finite()
            and 0 < y < 2**64 and y == y.to_integral_value()):
        value = positive_integer_power(x, int(y), value)
    for flag, raised in work.flags.items():
        if raised:
            target.flags[flag] = True
    return value


def perform_op(op):
    r = None
    x = None
    y = None  # possibly unused
    u = None  # possibly unused

    # Binary
    if op == "*":
        x = rand_dec()
        y = rand_dec()
        r = x * y
    elif op == "+":
        x = rand_dec()
        y = rand_dec()
        r = x + y
    elif op == "-":
        x = rand_dec()
        y = rand_dec()
        r = x - y
    elif op == "/":
        x = rand_dec()
        y = rand_dec()
        r = x / y
    elif op == "//":
        x = rand_dec()
        y = rand_dec()
        r = x // y
    elif op == "%":
        x = rand_dec()
        y = rand_dec()
        r = x % y
    elif op == "qC":
        x = rand_dec()
        y = rand_dec()
        while x.is_nan() or y.is_nan():  # Big.Cmp is undefined for NaNs.
            x, y = rand_dec(), rand_dec()
        r = x.compare(y)
    elif op == "quant":
        x = rand_dec()
        y = rand_dec(True)
        r = x.quantize(y)
        y = -y.as_tuple().exponent
    elif op == "pow":
        shrinkctx()
        x = rand_dec(nbits=64)
        y = rand_dec(nbits=64)
        r = power_reference(x, y)
    elif op == "shift":
        x = rand_dec()
        y = Decimal(random.randint(-getcontext().prec, getcontext().prec))
        r = x.shift(y)

    # Unary
    elif op == "A":
        x = rand_dec()
        r = getcontext().abs(x)
    elif op == "cfd":
        x = rand_dec()
        r = str(x)
    elif op == "rat":
        x = rand_dec()
        while True:
            try:
                x, y = x.as_integer_ratio()
                # Keep large integers as Decimals to avoid Python's integer
                # string conversion limit when writing the fixture.
                x, y = Decimal(x), Decimal(y)
                r = +x if y == 1 else x / y
                break
            except (ValueError, OverflowError):  # NaN or infinity
                x = rand_dec()
    elif op == "sign":
        x = rand_dec()
        while x.is_nan():  # Big.Sign is undefined for NaNs.
            x = rand_dec()
        if x < 0:
            r = -1
        elif x > 0:
            r = +1
        else:
            r = 0
    elif op == "signbit":
        x = rand_dec()
        r = x.is_signed()
    elif op == "~":
        x = rand_dec()
        r = -x
    elif op == "exp":
        shrinkctx()
        x = rand_dec(nbits=100)
        r = transcendental(x.exp)
    elif op == "log":
        shrinkctx()
        x = maybe_strip_sign(rand_dec(nbits=128))
        r = transcendental(x.ln)
    elif op == "L":
        shrinkctx()
        x = maybe_strip_sign(rand_dec(nbits=128))
        r = x.logb()
    elif op == "log10":
        shrinkctx()
        x = maybe_strip_sign(rand_dec(nbits=128))
        r = transcendental(x.log10)
    elif op == "?":
        x = rand_dec()
        r = x.number_class()
    elif op == "V":
        x = maybe_strip_sign(rand_dec())
        r = x.sqrt()
    elif op == "norm":
        x = rand_dec()
        r = x.normalize()
    elif op == "rtie":
        x = rand_dec()
        r = x.to_integral_exact()
    elif op == "Nu":
        x = rand_dec()
        r = x.next_plus()
    elif op == "Nd":
        x = rand_dec()
        r = x.next_minus()

    # Ternary
    elif op == "*-":
        x = rand_dec()
        y = rand_dec()
        u = rand_dec()
        r = x.fma(y, u)
    else:
        raise ValueError("bad op {}".format(op))

    return (r, x, y, u)


traps = {
    Clamped: "c",
    DivisionByZero: "z",
    Inexact: "x",
    InvalidOperation: "i",
    Overflow: "o",
    Rounded: "r",
    Subnormal: "s",
    Underflow: "u",
    FloatOperation: "***",
}


def make_tables(items, count):
    for op, name in items:
        # Generating one table must reproduce the same rows as a full run.
        random.seed("decimal:0xdeadbeef:" + op)
        print("generating {} ({} cases)".format(name, count))
        path = "{}-tables.gz".format(name)
        with localcontext() as ctx, gzip.GzipFile(path, "wb", mtime=0) as gz:
            ctx.Emax = MAX_EMAX
            ctx.Emin = MIN_EMIN
            ctx.clear_traps()
            with io.TextIOWrapper(gz, encoding="ascii", newline="\n") as f:
                for i in range(count):
                    mode = tuple(modes)[i % len(modes)]
                    ctx.rounding = modes[mode]
                    ctx.prec = random.randint(1, random.randint(1, 1000))
                    ctx.clear_flags()

                    r, x, y, u = perform_op(op)
                    flags = "".join(code for flag, code in traps.items()
                                    if ctx.flags[flag])
                    write_line(f, ctx.prec, op, mode, r, x, y, u, flags)


if __name__ == "__main__":
    count = int(sys.argv[1])
    if count < 1:
        raise SystemExit("case count must be positive")
    if len(sys.argv) > 2:
        item = sys.argv[2]
        items = [(item, ops[item])]
    else:
        # There are no corresponding decimal.Big methods for these two.
        items = [(op, name) for op, name in ops.items() if op not in ("L", "shift")]
    make_tables(items, count)
