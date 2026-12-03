// Command api-docs-diataxis is an alias of the apidocs command.
package main

import (
	"os"

	apidocs "github.com/Trysac/sk054-api-docs-diataxis"
)

func main() {
	os.Exit(apidocs.Run(os.Args[1:], os.Stdout, os.Stderr))
}
