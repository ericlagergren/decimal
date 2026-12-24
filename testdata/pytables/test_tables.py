import decimal
import gzip
import os
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import tables


class PythonTables(unittest.TestCase):
    def test_sign_preparation_is_exact(self):
        # A rounded unary minus polluted the flags on legacy square-root
        # case 1922, even though sqrt(4E+286) is exact.
        x = decimal.Decimal("-3.87954499589187011E+286")
        with decimal.localcontext() as ctx, patch("tables.random.randint", return_value=0):
            ctx.prec = 1
            ctx.clear_flags()
            self.assertEqual(tables.maybe_strip_sign(x), x.copy_abs())
            self.assertEqual(decimal.Decimal("4E+286").sqrt(), decimal.Decimal("2E+143"))
            self.assertFalse(any(ctx.flags.values()))

    def test_directed_transcendentals(self):
        D = decimal.Decimal
        with decimal.localcontext() as ctx, patch.dict(os.environ, {"DECIMAL_DIRECTED_REFERENCE": "1"}):
            ctx.prec = 3
            for method, lower, upper in (
                (D(1).exp, "2.71", "2.72"),
                (D("0.5").ln, "-0.694", "-0.693"),
                (D(2).log10, "0.301", "0.302"),
                # exp(x) is just above 1, requiring more than 16 extra digits.
                (D("1e-60").exp, "1.00", "1.01"),
            ):
                for mode, want in ((decimal.ROUND_FLOOR, lower), (decimal.ROUND_CEILING, upper)):
                    ctx.rounding = mode
                    ctx.clear_flags()
                    result = tables.transcendental(method)
                    self.assertEqual(result.as_tuple(), D(want).as_tuple())
                    self.assertEqual({f for f in ctx.flags if ctx.flags[f]},
                                     {decimal.Rounded, decimal.Inexact})
            ctx.clear_flags()
            self.assertEqual(tables.transcendental(D(100).log10), D(2))
            self.assertFalse(any(ctx.flags.values()))

    def test_directed_exponent_limits(self):
        D = decimal.Decimal
        with decimal.localcontext() as ctx:
            ctx.prec, ctx.Emax, ctx.Emin = 3, 2, -2
            ctx.clear_traps()
            for mode, large, small in (
                (decimal.ROUND_DOWN, "999", "0.0000"),
                (decimal.ROUND_UP, "Infinity", "0.0001"),
            ):
                ctx.rounding = mode
                ctx.clear_flags()
                self.assertEqual(tables.directed_reference(D(100).exp), D(large))
                self.assertTrue(ctx.flags[decimal.Overflow])
                ctx.clear_flags()
                self.assertEqual(tables.directed_reference(D(-100).exp).as_tuple(),
                                 D(small).as_tuple())
                self.assertTrue(ctx.flags[decimal.Underflow])
                self.assertEqual(ctx.flags[decimal.Clamped], D(small).is_zero())

    def test_directed_power_underflow(self):
        D = decimal.Decimal
        with decimal.localcontext() as ctx, patch.dict(os.environ, {"DECIMAL_DIRECTED_REFERENCE": "1"}):
            ctx.prec, ctx.Emax, ctx.Emin = 3, decimal.MAX_EMAX, decimal.MIN_EMIN
            ctx.clear_traps()
            # Powers of ten have a known exact order, far below Etiny.
            even = D(2 * ctx.Etiny())
            odd = D(2 * ctx.Etiny() - 1)
            for mode, base, exponent, digit in (
                (decimal.ROUND_UP, 10, even, 1),
                (decimal.ROUND_UP, -10, odd, 1),
                (decimal.ROUND_CEILING, 10, even, 1),
                (decimal.ROUND_CEILING, -10, odd, 0),
                (decimal.ROUND_FLOOR, -10, odd, 1),
                (decimal.ROUND_FLOOR, 10, even, 0),
                (decimal.ROUND_DOWN, 10, even, 0),
            ):
                ctx.rounding = mode
                ctx.clear_flags()
                value = tables.power_reference(D(base), exponent)
                self.assertEqual(value.as_tuple(), (int(base < 0), (digit,), ctx.Etiny()))
                flags = {decimal.Inexact, decimal.Rounded, decimal.Subnormal, decimal.Underflow}
                if digit == 0:
                    flags.add(decimal.Clamped)
                self.assertEqual({f for f in ctx.flags if ctx.flags[f]}, flags)

            ctx.rounding = decimal.ROUND_UP
            ctx.clear_flags()
            self.assertEqual(tables.power_reference(D("-0"), D(3)).as_tuple(), D("-0").as_tuple())
            self.assertEqual(tables.power_reference(D(2), D(3)), D(8))
            self.assertFalse(any(ctx.flags.values()))

    def test_directed_integer_power(self):
        D = decimal.Decimal
        with decimal.localcontext() as ctx, patch.dict(os.environ, {"DECIMAL_DIRECTED_REFERENCE": "1"}):
            ctx.prec = 1
            # The exact coefficient begins with 900006. An intermediate
            # approximation can lose the nonzero digits after the 9.
            for mode in (decimal.ROUND_UP, decimal.ROUND_CEILING, decimal.ROUND_FLOOR, decimal.ROUND_DOWN):
                ctx.rounding = mode
                want = +D(35 ** 33)
                ctx.clear_flags()
                got = tables.power_reference(D(35), D(33))
                self.assertEqual(got.as_tuple(), want.as_tuple())
                self.assertEqual({f for f in ctx.flags if ctx.flags[f]}, {decimal.Rounded, decimal.Inexact})

    def test_native_default(self):
        with decimal.localcontext() as ctx, patch.dict(os.environ, {"DECIMAL_DIRECTED_REFERENCE": ""}):
            ctx.prec = 3
            ctx.rounding = decimal.ROUND_DOWN
            self.assertEqual(tables.transcendental(decimal.Decimal(1).exp), decimal.Decimal("2.72"))
            ctx.prec = 1
            ctx.rounding = decimal.ROUND_UP
            x, y = decimal.Decimal(35), decimal.Decimal(33)
            self.assertEqual(tables.power_reference(x, y), ctx.power(x, y))

    def test_mode_coverage_and_replay(self):
        cwd = Path.cwd()
        with tempfile.TemporaryDirectory() as directory:
            os.chdir(directory)
            try:
                tables.make_tables([("V", "square-root"), ("+", "addition")], 14)
                path = Path("addition-tables.gz")
                data = path.read_bytes()
                tables.make_tables([("+", "addition")], 14)
                self.assertEqual(path.read_bytes(), data)
            finally:
                os.chdir(cwd)

        rows = gzip.decompress(data).decode("ascii").splitlines()
        self.assertEqual(len(rows), 14)
        self.assertEqual(len(tables.modes), 7)
        self.assertEqual({row.split()[1] for row in rows}, set(tables.modes))
        for row in rows:
            header, mode, x, y, arrow, want, *flags = row.split()
            self.assertEqual(arrow, "->")
            with decimal.localcontext() as ctx:
                ctx.clear_traps()
                ctx.prec = int(header[1:-1])
                ctx.rounding = tables.modes[mode]
                ctx.clear_flags()
                got = decimal.Decimal(x) + decimal.Decimal(y)
                self.assertEqual(got.as_tuple(), decimal.Decimal(want).as_tuple())
                actual = {tables.traps[flag] for flag in ctx.flags if ctx.flags[flag]}
                self.assertEqual(actual, set("".join(flags)))


if __name__ == "__main__":
    unittest.main()
