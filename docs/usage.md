# Usage

## Commands

- `apidocs audit <docs-dir> --spec <file> [--format json|md]` scans every `.md` page below the
  docs directory and checks it against the OpenAPI spec. Default format is `json`.
- `apidocs scaffold <docs-dir>` creates `tutorial/getting-started.md`, `how-to/common-tasks.md`,
  `reference/endpoints.md` and `explanation/authentication-and-limits.md`. An existing file is
  never overwritten; it is reported as `skipped`.
- `apidocs rules [--format json|md]` lists the rule ids.
- `apidocs help` prints the usage text.

Flags accept `--name value` and `--name=value`. The same program is also built as
`cmd/api-docs-diataxis`.

## Output

JSON: `pages[]` with `path` and `quadrant` (`tutorial`, `how-to`, `reference`, `explanation`,
`mixed` or `unclassified`), `broken_examples[]` (R04, R05), `gaps[]` (R02, R03, R06) and
`findings[]` (all rules, each with `rule`, `severity`, `file`, `line`, `message`). Markdown shows
the page table and the findings list.

## Exit codes

0 no findings, 1 findings, 2 usage or input error (the message goes to stderr).

## Limits

Spec up to 5 MiB, page up to 2 MiB, at most 5000 files and folders in the docs tree, nesting depth
up to 64. Symbolic links are not followed.

## Supported spec syntax

JSON, or YAML with block maps and lists, flow collections, quoted and plain scalars, and block
scalars. Parameters declared with `$ref: '#/components/parameters/Name'` are resolved. Anchors,
aliases, tags and merge keys make the audit exit with code 2 instead of being ignored.
