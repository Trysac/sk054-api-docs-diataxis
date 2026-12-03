# Testing

## Running

```sh
go test ./...             # unit, end-to-end and example tests
go test -cover .          # coverage summary for the library package
```

## What is tested

- Rule checks: every rule SK054-R01 to SK054-R07 has at least one positive fixture (finding reported) and one negative fixture (no finding) in unit tests.
- End-to-end: tests build and run the `apidocs` binary against fixtures and check stdout, stderr and exit codes (0, 1, 2).
- Determinism: tests check that two runs on the same input produce byte-identical output.
- Lite skill: a test runs the POSIX scripts under `skill/api-docs-diataxis/scripts/` against fixtures and checks their output and exit codes.
- Fixtures live under `testdata/` (for example `testdata/ok/` and `testdata/bad/`).

## Policy

- Tests are deterministic: no network, no wall clock, no dependence on test order.
- Fixture files that carry a build or tool configuration name (for example `go.mod`) are stored with a `.txt` suffix and restored in a temporary copy before the test runs.
- Sample insecure or invalid content in fixtures is inert data and is never executed.
- Each bug fix starts with a failing test that reproduces it.

## Layout

`<file>_test.go` sits next to the file it tests. Fixtures and golden files go in `testdata/`.
