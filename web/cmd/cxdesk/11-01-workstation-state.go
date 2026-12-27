//go:build js && wasm

package main

import (
	terminal "github.com/skycoin/skycoin-cx-playground/web/n005_terminal"
	browser "github.com/skycoin/skycoin-cx-playground/web/n007_browser"
	control "github.com/skycoin/skycoin-cx-playground/web/n009_control"
)

// workstationState is all state of the workstation. main holds the only one.
type workstationState struct {
	terminalState terminal.TerminalState
	browserState  browser.BrowserState
	controlState  control.ControlState
}
