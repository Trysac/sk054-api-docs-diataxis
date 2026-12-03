# Standard-library YAML subset reader and heuristic Diataxis classification

Status: accepted (generated, pending human review)

## Context

The audit must read OpenAPI specs offline, with no dependencies allowed, and classify Markdown pages into Diataxis quadrants deterministically. An earlier attempt silently ignored flow-style YAML and component parameter references, producing false R04 reports.

## Decision

Implement a small YAML subset reader (block and flow collections, quoted scalars, block scalars) plus JSON via encoding/json, resolve components.parameters references, and reject anchors, aliases, tags and merge keys with a spec_invalid error (exit 2) instead of ignoring them. Classify pages from heading keywords, with the folder or file name as fallback; a page with headings from two or more quadrants is mixed. Examples are fenced curl commands matched against the spec paths, server base paths and declared query names.

## Consequences

No dependencies and fully deterministic output. Unsupported YAML constructs fail loudly rather than yielding false findings. Classification, R03 and R05 are heuristics and are documented as such; teams with unusual heading wording may need to rename headings. Only curl examples are verified.
