// scanroster keeps the scanPort-exporter node list in sync with wikis,
// documents and APIs.
package main

import (
	"os"

	"scanroster/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
