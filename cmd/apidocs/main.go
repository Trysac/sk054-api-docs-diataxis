// Command apidocs audits API documentation against the Diataxis quadrants and an OpenAPI spec.
package main

import (
	"os"

	apidocs "github.com/Trysac/sk054-api-docs-diataxis"
)

func main() {
	os.Exit(apidocs.Run(os.Args[1:], os.Stdout, os.Stderr))
}
