//go:build js && wasm

package terminal

// TerminalState is the state of all terminals.
type TerminalState struct {
	// terminalPanes is every open terminal, oldest first.
	terminalPanes []*terminalPane
}
