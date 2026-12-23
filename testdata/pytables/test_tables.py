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
