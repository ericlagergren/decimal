# General Decimal Arithmetic tests

From the repository root, run the bundled tests without network access.

```sh
go test -count=1 ./dectest
```

TestGDASmoke runs all 52 local cases from dectest/testdata/smoke.gda
through the regular scanner and runner. Missing, skipped and failed cases
fail this test. The cases cover all eight supported rounding modes, signed
zero, scale, NaN payloads, flags, fused arithmetic and large coefficients.

To compare against the external General Decimal Arithmetic 2.62 corpus,
download and verify the archive, or pass an existing zip file as the
script's only argument.

```sh
bash testdata/dectest/generate.bash
DECIMAL_REQUIRE_FIXTURES=1 go test -count=1 -short -v -run '^TestDecTests$' .
```

Without external files TestDecTests skips by default. A partial corpus
runs the files present. DECIMAL_REQUIRE_FIXTURES=1 requires 144 files,
including four index files. On 64-bit systems, a required full run also
checks that exactly 65,127 records ran and none were skipped. A focused
subtest selection still runs just the selected files. Some bounds exceed
the exponent range on 32-bit systems. The script checks the archive SHA-256 before
extracting the .decTest files, which Git ignores.

The runner lists checked, failed and skipped cases per file. A strict
comparison can fail on diagnostic NaN payloads, conditions or representation
even when the mathematical result agrees. Unsupported operations and modes
are reported as skips. The short run includes large exponent gaps in
integer division and remainder, directed powers and powers of one with
large integer exponents. It exercises the same cases as the full GDA run.

## Format-dependent records

A lone # is a null reference. The runner passes nil to the corresponding
Go operation. Hexadecimal operands and results use the internal decimal32,
decimal64 and decimal128 DPD codec. Copies retain noncanonical encoding
bits, while arithmetic results must match canonical bits. Conversion into
a result format can set additional flags after an operation. Typed literals
such as 64#1E+384 are converted at the specified width.

## NaN comparisons

The runner checks the sign, NaN class, payload and status of every NaN
result. There is no exception list for generated operation codes.
DECIMAL_ALLOW_DIAGNOSTICS no longer suppresses failures.

For zero divided by zero, decTest names Division_undefined. The package
records both DivisionUndefined and the corresponding InvalidOperation
signal. The runner requires exactly those flags and retains the original
fixture text in failure messages.

## Mathematical function limits

The external runner selects Context.DecNumberLimits to match the range
checks in decNumber 3.68 for Exp, Log, Log10 and Pow. Precision and both
exponent magnitudes must be below one million. Integral powers from
-1999999997 through 999999999 use the ordinary range. These limits
account for 22 exceptional cases in version 2.62. The default Go context
retains its wider range. TestDecNumberMathLimits checks both behaviors.

See https://speleotrove.com/decimal/decnumber.pdf (pp. 34 and 38).
