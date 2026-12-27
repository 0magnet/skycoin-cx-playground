//go:build js && wasm

package project

import (
	"bytes"

	shell "github.com/skycoin/skycoin-cx-playground/web/n003_shell"
)

// zipAppletRun is the command zip ARCHIVE PATH...
func zipAppletRun(call *shell.AppletCall) int {
	var operands []string
	for _, argument := range call.AppletArguments {
		if argument != "-r" {
			operands = append(operands, argument)
		}
	}
	if len(operands) < 2 {
		call.AppletErrorPrint("usage: zip ARCHIVE PATH...\n")
		return 2
	}
	var roots []string
	for _, operand := range operands[1:] {
		roots = append(roots, call.AppletPathResolve(operand))
	}
	var archive bytes.Buffer
	count, err := archiveWrite(call.AppletFileSystem(), call.AppletDirectory(), roots, &archive)
	if err != nil {
		call.AppletErrorPrint("zip: %v\n", err)
		return 1
	}
	if err := call.AppletFileWrite(operands[0], archive.Bytes()); err != nil {
		call.AppletErrorPrint("zip: %v\n", err)
		return 1
	}
	call.AppletOutputPrint("%s: %d files, %d bytes\n", operands[0], count, archive.Len())
	return 0
}
