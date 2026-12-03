# Stack

## Used

| Tool | Why |
|---|---|
| Go >= 1.23 | Oldest supported release line; one toolchain covers build, test and format. |
| Go modules | Module definition and checksum verification (`go.sum`). |
| Standard library only | The module has no third-party dependencies, so there is no dependency surface to audit. |
| gofmt + go vet | The canonical formatter and static checks. |
| go test | Unit tests, end-to-end tests that run the built binary, and runnable examples. |
| POSIX sh, awk, grep, sed | Used by the Lite skill scripts, which must run without the CLI. |

## Discarded

| Tool | Why not |
|---|---|
| Third-party YAML libraries | The reader is written in the standard library so that the tool stays dependency-free and rejects unsupported YAML features explicitly. |
| GitHub Actions | Not used: the repository is validated locally. |
| testify | The standard `testing` package keeps the module dependency-free. |
