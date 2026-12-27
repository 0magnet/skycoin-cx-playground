//go:build js && wasm

package main

import (
	page "github.com/skycoin/skycoin-cx-playground/web/n001_page"
	shell "github.com/skycoin/skycoin-cx-playground/web/n003_shell"
	window "github.com/skycoin/skycoin-cx-playground/web/n004_window"
	terminal "github.com/skycoin/skycoin-cx-playground/web/n005_terminal"
)

// controlFunctionsExport gives the page the functions with which the browser
// tests drive the workstation.
func controlFunctionsExport(state *workstationState) {
	// __cxdeskSubmit(line) types a line in the first terminal.
	page.FunctionExport("__cxdeskSubmit", func(arguments []string) {
		if len(arguments) > 0 {
			terminal.TerminalLineSubmit(&state.terminalState, arguments[0])
		}
	})
	// __cxdeskExec(directory, line, stdin) runs a line in a shell with no
	// terminal and resolves {code, stdout, stderr}.
	page.FunctionPromiseExport("__cxdeskExec", func(arguments []string) map[string]any {
		texts := append(arguments, "", "", "")
		result := shell.LineRun(texts[0], texts[1], texts[2])
		return map[string]any{
			"code":   result.ExitCode,
			"stdout": result.Stdout.String(),
			"stderr": result.Stderr.String(),
		}
	})
	// __cxdeskOpen(app, arguments...) opens an app.
	page.FunctionExport("__cxdeskOpen", func(arguments []string) {
		if len(arguments) == 0 {
			return
		}
		go func() {
			if failure := window.AppOpen(arguments[0], window.Placement{}, arguments[1:]...); failure != nil {
				page.FailureShow(failure)
			}
		}()
	})
}
