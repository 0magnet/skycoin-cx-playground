//go:build js && wasm

package terminal

import window "github.com/skycoin/skycoin-cx-playground/web/n004_window"

// TerminalAppMake returns the app that opens a shell.
func TerminalAppMake(terminalState *TerminalState) window.App {
	return window.App{
		Name:   "shell",
		Title:  "terminal",
		Help:   "a websh shell with cx on its PATH",
		Width:  820,
		Height: 500,
		NewTab: true,
		Open: func([]string) (window.Pane, error) {
			return &terminalPane{terminalState: terminalState}, nil
		},
	}
}
