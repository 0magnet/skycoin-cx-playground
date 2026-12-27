//go:build js && wasm

package terminal

import (
	"slices"

	page "github.com/skycoin/skycoin-cx-playground/web/n001_page"
	shell "github.com/skycoin/skycoin-cx-playground/web/n003_shell"
)

// terminalPane is a shell in a window.
type terminalPane struct {
	terminalState *TerminalState
	session       *shell.Session
	// commandLine runs once the shell is up, and onExit gets the element of
	// the pane when the shell exits.
	commandLine string
	onExit      func(element page.Element)
}

// Mount starts the shell in element.
func (pane *terminalPane) Mount(element page.Element) error {
	greeting := greetingText
	if pane.commandLine != "" {
		greeting = ""
	}
	session, err := shell.SessionStart(element, greeting, func() {
		if pane.onExit != nil {
			pane.onExit(element)
		}
	})
	if err != nil {
		return err
	}
	pane.session = session
	pane.terminalState.terminalPanes = append(pane.terminalState.terminalPanes, pane)
	if pane.commandLine != "" {
		session.Submit(pane.commandLine)
	}
	return nil
}

// Close ends the shell.
func (pane *terminalPane) Close() {
	pane.terminalState.terminalPanes = slices.DeleteFunc(pane.terminalState.terminalPanes, func(open *terminalPane) bool { return open == pane })
	if pane.session != nil {
		pane.session.Close()
		pane.session = nil
	}
}
