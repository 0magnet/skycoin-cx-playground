//go:build js && wasm

// Package editor holds the windows with the text editor of websh.
package editor

import (
	"errors"

	shell "github.com/skycoin/skycoin-cx-playground/web/n003_shell"
	window "github.com/skycoin/skycoin-cx-playground/web/n004_window"
	terminal "github.com/skycoin/skycoin-cx-playground/web/n005_terminal"
)

// EditorAppMake returns the app that edits a file in a terminal of its own.
// The window closes when the editor quits.
func EditorAppMake(terminalState *terminal.TerminalState) window.App {
	return window.App{
		Name:     "editor-window",
		Title:    "edit",
		Unlisted: true,
		Width:    760,
		Height:   520,
		Open: func(arguments []string) (window.Pane, error) {
			if len(arguments) == 0 {
				return nil, errors.New("no file to edit")
			}
			return terminal.TerminalCommandPaneMake(terminalState, "edit "+shell.WordQuote(arguments[0])+"; exit", window.ElementWindowClose), nil
		},
	}
}
