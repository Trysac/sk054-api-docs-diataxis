# Security notes

## Threat model

`github.com/Trysac/sk054-api-docs-diataxis` reads documentation files and one OpenAPI spec from paths given by the caller, and writes a report. It has no network code, reads no environment variables, and never executes the analysed files.

### Defended

- **Network access**: the tool makes no network calls.
- **Code execution**: analysed code, curl examples and documentation are parsed as text and never run.
- **Oversized input**: inputs above the size limit are rejected with exit code 2.
- **YAML tricks**: anchors, aliases and merge keys in the spec are rejected with exit code 2 instead of being expanded.
- **Non-deterministic output**: output is sorted and identical across runs, so a report can be compared or diffed.
- **Overwriting files**: `scaffold` creates missing pages and never overwrites existing files.

### Not defended

- **Malicious but valid input**: a crafted spec or document can still produce misleading findings; the tool does not verify the truth of the documentation.
- **Heuristic results**: quadrant classification and rules R03 and R05 rely on headings, path names and text. A page can be misclassified, and a finding can be a false positive or a false negative.
- **Filesystem permissions**: the tool reads whatever paths it is given; it does not restrict them beyond the checks above.
- **Sensitive content in docs**: the tool does not detect secrets in documentation.

## Supply chain

The module uses the Go standard library only. Releases are git tags served through the Go module proxy and checksum database. No registry token is stored in the repository.

## Reporting

To report a vulnerability, see [SECURITY.md](../SECURITY.md).
