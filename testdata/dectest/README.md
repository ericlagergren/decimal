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
including four index files. The script checks the archive SHA-256 before
extracting the .decTest files, which Git ignores.

The runner lists checked, failed and skipped cases per file. A strict
comparison can fail on diagnostic NaN payloads, conditions or representation
even when the mathematical result agrees. Unsupported operations and modes
are reported as skips. The short run includes large exponent gaps in
integer division and remainder, directed powers and powers of one with
large integer exponents. It exercises the same cases as the full GDA run.

## NaN comparisons

The runner checks the sign, NaN class, payload and status of every NaN
result. There is no exception list for generated operation codes.
DECIMAL_ALLOW_DIAGNOSTICS no longer suppresses failures.

For zero divided by zero, decTest names Division_undefined. The package
records both DivisionUndefined and the corresponding InvalidOperation
signal. The runner requires exactly those flags and retains the original
fixture text in failure messages.
