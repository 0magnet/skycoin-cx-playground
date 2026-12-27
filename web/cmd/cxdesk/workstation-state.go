//go:build js && wasm

package main

// workstationState is all state of the workstation. main holds the only one,
// and each pane has a pointer to it.
type workstationState struct {
	// terminalPanes is every open terminal, oldest first.
	terminalPanes []*terminalPane
	// browserMountCount numbers the mount elements of the browser windows.
	browserMountCount int
}
