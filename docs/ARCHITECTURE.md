# Architecture

## Purpose

`github.com/Trysac/sk054-api-docs-diataxis` is a Go module with the package `apidocsdiataxis` at the repository root and a command-line tool named `apidocs`. The tool structures API documentation into Diataxis quadrants (tutorial, how-to, reference, explanation) and checks that curl examples match an OpenAPI spec. It performs file reads only: no network, no environment reads, and no execution of the analysed code.

## Shape

```text
cmd/apidocs, cmd/api-docs-diataxis  (thin entry points, both call Run)
                    |
                    v
package apidocsdiataxis (repository root)
                    +-- spec reader: JSON or YAML OpenAPI, no anchors, aliases or merge keys
                    +-- page classifier: quadrant from headings, path names and text
                    +-- rule checks SK054-R01 .. R07
                    +-- renderers: json and md, sorted output
```

- **Entry points**: `cmd/apidocs` and `cmd/api-docs-diataxis` are two thin `main` packages that pass their arguments to the same `Run` function.
- **Public API**: the exported identifiers of the root package. Unexported identifiers and internal helpers may change without notice.
- **Errors**: invalid input is reported through returned errors; the CLI maps usage errors, unreadable inputs, invalid specs and size-limit violations to exit code 2.
- **Side effects**: the library reads files only. Output is written by the entry point.

## Lite skill

`skill/api-docs-diataxis/` contains a skill that runs without building the CLI. Its POSIX `sh` and `awk` scripts cover rules R02, R06 and R07 and print findings in the same `file:line: RULE message` form.

## Decisions

Recorded decisions are kept in `docs/` alongside the other project records. Heuristic rules are documented in `docs/rules.md`.
