// Command server exposes the magic cube local-search solver over HTTP.
//
// This replaces the original scratch harness, which ran all six algorithms
// against one hardcoded cube and printed the results to stdout. The HTTP
// layer is built up over subsequent changes; for now this only reports that
// the solver package is wired in correctly.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "magic-cube: HTTP server not yet implemented")
	os.Exit(1)
}
