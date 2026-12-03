# api-docs-diataxis

[![Go Reference](https://pkg.go.dev/badge/github.com/Trysac/sk054-api-docs-diataxis.svg)](https://pkg.go.dev/github.com/Trysac/sk054-api-docs-diataxis)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![CI](https://github.com/Trysac/sk054-api-docs-diataxis/actions/workflows/ci.yml/badge.svg)](https://github.com/Trysac/sk054-api-docs-diataxis/actions/workflows/ci.yml)

Structure API docs into Diataxis quadrants (tutorial, how-to, reference, explanation) and check that every example matches the OpenAPI spec or code. File-only, no network

## Problem

Describe in two or three sentences the concrete problem this utility solves, who hits it, and what
they do today without it. Replace this paragraph when the first real feature lands.

## Install

```sh
go get github.com/Trysac/sk054-api-docs-diataxis
```

Requires Go 1.23 or newer. No dependencies outside the standard library.

## Usage

```go
package main

import (
	"errors"
	"fmt"

	"github.com/Trysac/sk054-api-docs-diataxis"
)

func main() {
	// Normalize trims surrounding whitespace and lower-cases the text.
	out, _ := apidocsdiataxis.Normalize("  Hello World ")
	fmt.Println(out) // -> "hello world"

	// Blank input is rejected explicitly instead of returning an empty string.
	if _, err := apidocsdiataxis.Normalize("   "); errors.Is(err, apidocsdiataxis.ErrBlank) {
		fmt.Println("rejected:", err)
	}
}
```

## Documentation

- [Architecture](docs/ARCHITECTURE.md) and [decisions](docs/decisions/)
- [Testing](docs/TESTING.md) and [security](docs/SECURITY.md)
- [Project record](docs/PROJECT.md) and [stack](docs/STACK.md)
- [Changelog](CHANGELOG.md) and [contributing guide](CONTRIBUTING.md)

## License

[MIT](LICENSE) (c) 2026 Miguel Gomez
