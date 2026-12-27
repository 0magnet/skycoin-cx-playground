//go:build js && wasm

package terminal

import (
	page "github.com/skycoin/skycoin-cx-playground/web/n001_page"
	window "github.com/skycoin/skycoin-cx-playground/web/n004_window"
)

// TerminalCommandPaneMake returns a terminal that runs commandLine and gives
// its element to onExit when its shell exits.
func TerminalCommandPaneMake(terminalState *TerminalState, commandLine string, onExit func(element page.Element)) window.Pane {
	return &terminalPane{terminalState: terminalState, commandLine: commandLine, onExit: onExit}
}
