//go:build js && wasm

// Package control runs the typed commands that control the workstation, for
// the agent and for the browser tests.
package control

// ControlCommand asks the workstation for one change or one look. The page
// sends it as JSON, and ControlCommandRun runs it. The page reads and writes
// files itself, see dist/js/agent-control.js.
type ControlCommand struct {
	ControlOperation   string `json:"operation"`
	ControlApplication string `json:"application"`
	// ControlArgument is what the application opens: a folder for files, a
	// file for editor, an address for browser.
	ControlArgument string `json:"argument"`
	// ControlWindow is the number of a window, or an application for its top
	// window.
	ControlWindow string `json:"window"`
	ControlX      int    `json:"x"`
	ControlY      int    `json:"y"`
	// ControlCommandLine is typed in a terminal, or runs in ControlDirectory
	// with ControlStdin as input.
	ControlCommandLine string `json:"command"`
	ControlDirectory   string `json:"directory"`
	ControlStdin       string `json:"stdin"`
}
