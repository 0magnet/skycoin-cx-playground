//go:build js && wasm

package shell

import "strings"

// LineResult is what a command line that ran without a terminal gave.
type LineResult struct {
	ExitCode       int
	Stdout, Stderr strings.Builder
}
