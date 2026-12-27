//go:build js && wasm

package control

import (
	"fmt"

	page "github.com/skycoin/skycoin-cx-playground/web/n001_page"

	window "github.com/skycoin/skycoin-cx-playground/web/n004_window"
	terminal "github.com/skycoin/skycoin-cx-playground/web/n005_terminal"
)

// ControlCommandRun runs command and waits for its result. It must not run
// in an event of the page, since the page waits for the event.
func ControlCommandRun(controlState *ControlState, terminalState *terminal.TerminalState, command ControlCommand) ControlResult {
	var text string
	var failure *page.Failure
	reference := controlWindowReference(command.ControlWindow)
	switch command.ControlOperation {
	case "window_list":
		text = controlWindowListText()
	case "window_open":
		return controlWindowOpen(command)
	case "window_close":
		text, failure = "closed", window.WindowClose(reference)
	case "window_focus":
		text, failure = "focused", window.WindowFocus(reference)
	case "window_move":
		var row window.WindowRow
		row, failure = window.WindowMove(reference, command.ControlX, command.ControlY)
		text = "moved " + controlWindowRowText(row)
	case "screen_text":
		text, failure = window.WindowTextRead(reference)
	case "terminal_type":
		text = "typed"
		terminal.TerminalLineSubmit(terminalState, command.ControlCommandLine)

	case "program_run":
		return controlProgramRun(controlState, command)
	case "program_stop":
		text = "stopped"
		for _, stop := range controlState.controlProgramStops {
			stop()
		}
	default:
		failure = &page.Failure{FailureAction: "control", FailureReason: fmt.Sprintf("no operation %q", command.ControlOperation)}
	}
	if failure != nil {
		return ControlResult{ControlFailed: true, ControlText: failure.Error()}
	}
	return ControlResult{ControlText: text}
}
