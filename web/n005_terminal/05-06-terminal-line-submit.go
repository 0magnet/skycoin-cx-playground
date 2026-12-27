//go:build js && wasm

package terminal

// TerminalLineSubmit types line in the oldest terminal the person uses.
func TerminalLineSubmit(terminalState *TerminalState, line string) {
	for _, pane := range terminalState.terminalPanes {
		if pane.session != nil && pane.commandLine == "" {
			pane.session.Submit(line)
			return
		}
	}
}
