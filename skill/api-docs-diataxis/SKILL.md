---
name: api-docs-diataxis
description: "Structure API docs into Diataxis quadrants (tutorial, how-to, reference, explanation) and check that every example matches the OpenAPI spec or code. File-only, no network. Use when documenting an API or reorganizing existing API docs."
metadata:
  version: "1.0.0"
---

# api-docs-diataxis (Lite)

## When to use

- "Document this API." or "Reorganize my docs with Diataxis."
- "Are my curl examples still valid?" or "A getting-started tutorial is missing."
- The repository has an `openapi.yaml` file or a `docs/` folder.

## When NOT to use

- Detecting breaking changes between two API versions: use api-breaking-change-policy.
- Designing tool definitions for agents: use mcp-tool-design.
- Testing examples against a running server: the check compares examples with the spec or code offline and sends no requests.
- APIs with neither an OpenAPI spec nor readable source: there is nothing to verify examples against.
- Customer release notes: use release-notes-for-stakeholders.

## Agent flow

1. Locate `openapi.yaml` and the `docs/` folder.
2. Run `sh scripts/list-gaps.sh docs/` to list missing quadrants and broken links.
3. Classify each page into one quadrant using `references/quadrants.md`.
4. List the examples that do not match the spec and the gaps.
5. Propose a skeleton per quadrant.
6. Write the missing pages with examples copied from the spec.
7. Run the script again until it exits 0.

## Scripts

`scripts/list-gaps.sh <docs-dir>` prints findings as `file:line: RULE message` and exits 0 (no
findings), 1 (findings) or 2 (usage error). It covers SK054-R02 (no tutorial), SK054-R06 (no
explanation page) and SK054-R07 (broken internal link). It reads files only and never calls a
network. Use it on your own documentation only.
