# api-docs-diataxis

Structure API docs into Diataxis quadrants (tutorial, how-to, reference, explanation) and check that every curl example matches the OpenAPI spec. File-only: no network, no environment reads, and the analysed code is never executed. Licensed under MIT.

## Install

```sh
go install github.com/Trysac/sk054-api-docs-diataxis/cmd/apidocs@latest
```

From a checkout, use `go run ./cmd/apidocs ...` instead. The free Lite skill lives in `skill/api-docs-diataxis/` and runs without building anything (POSIX `sh`, `grep`, `sed`, `awk`).

## Use it in an agent

To use it in an agent, copy the folder `skill/api-docs-diataxis/` to where it looks for skills (Claude Code: `~/.claude/skills/`), start a new session and ask for the task ("Document this API.") or call `/api-docs-diataxis`.

## Usage

```sh
apidocs audit <docs-dir> --spec <openapi file> [--format json|md]
apidocs scaffold <docs-dir>   # creates missing quadrant pages, never overwrites
apidocs rules                 # lists the rule ids
```

Example run and its output:

```sh
$ go run ./cmd/apidocs audit testdata/ok/docs --spec testdata/ok/openapi.yaml --format md
# API docs audit

## Pages

| Path | Quadrant |
| --- | --- |
| explanation/authentication.md | explanation |
| how-to/list-users.md | how-to |
| reference/users.md | reference |
| tutorial/getting-started.md | tutorial |

## Findings

No findings.
```

The JSON output has `pages[]` (`path`, `quadrant`), `broken_examples[]`, `gaps[]` and `findings[]`. Output is sorted and byte-identical across runs. The spec may be JSON or YAML. Anchors, aliases and merge keys are rejected with exit 2. Quadrant classification and rules R03 and R05 are heuristics based on headings, path names and text; see `docs/rules.md`.

## Public API summary

- Commands: `audit`, `scaffold`, `rules`. Flag: `--format json|md` (default md).
- Rule ids: SK054-R01 page mixes quadrants; R02 no tutorial; R03 endpoint without reference; R04 example uses a path or parameter absent from the spec; R05 example without a response status; R06 no explanation page (authentication, limits); R07 broken internal link.
- `scaffold` never overwrites existing files.
- Limits: the spec and docs must stay under the size limit; exceeding it is a usage error (exit 2).
- Details: `docs/usage.md` (commands, flags) and `docs/rules.md` (one section per rule).

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | no findings |
| 1 | findings reported |
| 2 | usage error, unreadable docs or spec, invalid spec, size limit exceeded |

## Security

See [docs/SECURITY.md](docs/SECURITY.md) for the threat model and the limits of the tool.
