# General Decimal Arithmetic tests

From the repository root, run the bundled tests without network access.

```sh
go test -count=1 ./dectest
```

TestGDASmoke runs all 48 local cases from dectest/testdata/smoke.gda
through the regular scanner and runner. Missing, skipped and failed cases
fail this test. The cases cover all seven supported rounding modes, signed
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
are reported as skips. To include long-running cases, set
DECIMAL_EXHAUSTIVE=1 and remove -short. Run that option separately with
appropriate time and memory limits.

## Generated NaN diagnostics

Strict comparison is the default. The diagnostics count is a subset of
the failures where decTest expects a plain positive quiet NaN and the
package supplies an operation-specific numeric code through Payload().
For zero divided by zero, decTest names Division_undefined and the
package records both DivisionUndefined and InvalidOperation.

To check the library's diagnostic convention separately, run

```sh
DECIMAL_REQUIRE_FIXTURES=1 DECIMAL_ALLOW_DIAGNOSTICS=1 go test -count=1 -short -v -run '^TestDecTests$' .
```

This opt-in run counts recognized differences under diagnostics instead
of failed. They remain in checked. It checks the operation, operands,
code, sign, NaN class and flags. Unexpected codes, propagated payload
differences and failed conversions still fail the run.
