//go:build js && wasm

package main

import (
	"encoding/json"

	page "github.com/skycoin/skycoin-cx-playground/web/n001_page"
	control "github.com/skycoin/skycoin-cx-playground/web/n009_control"
)

// controlFunctionExport gives the page __cxdeskControl(commandJSON), which
// resolves the ControlResult as JSON. dist/js/desk-agent.js wraps it.
func controlFunctionExport(state *workstationState) {
	page.FunctionPromiseExport("__cxdeskControl", func(arguments []string) any {
		var command control.ControlCommand
		result := control.ControlResult{ControlFailed: true, ControlText: "control: want one command"}
		if len(arguments) == 1 {
			err := json.Unmarshal([]byte(arguments[0]), &command)
			if failure := page.FailureMake("control", err); failure != nil {
				result.ControlText = failure.Error()
			} else {
				result = control.ControlCommandRun(&state.controlState, &state.terminalState, command)
			}
		}
		resultJSON, _ := json.Marshal(result)
		return string(resultJSON)
	})
}
