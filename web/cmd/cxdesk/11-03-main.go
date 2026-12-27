//go:build js && wasm

// Command cxdesk is the CX workstation: a desk with websh terminals, a file
// manager, the websh text editor and a lazily loaded netscrape browser, all
// on bottle's jsfs. cx and cxcorefile are wasm programs in /bin that the page
// writes there, so `cx main.cx lib.cx` runs the real cx.wasm as a process,
// with stdin, pipes and exit codes. A CX server listening on 127.0.0.1 is on
// bottle's vnet, where another process or the browser window dials it.
package main

import (
	page "github.com/skycoin/skycoin-cx-playground/web/n001_page"
	shell "github.com/skycoin/skycoin-cx-playground/web/n003_shell"
	window "github.com/skycoin/skycoin-cx-playground/web/n004_window"
	terminal "github.com/skycoin/skycoin-cx-playground/web/n005_terminal"
	editor "github.com/skycoin/skycoin-cx-playground/web/n006_editor"
	browser "github.com/skycoin/skycoin-cx-playground/web/n007_browser"
	project "github.com/skycoin/skycoin-cx-playground/web/n008_project"
	agent "github.com/skycoin/skycoin-cx-playground/web/n010_agent"
)

func main() {
	state := &workstationState{}
	window.DeskOpen("desktop")

	shell.PageAppletsRegister()
	browser.BrowserAppletRegister()
	editor.EditorAppletRegister()
	project.ProjectAppletsRegister()

	window.AppRegister(terminal.TerminalAppMake(&state.terminalState))
	window.AppRegister(window.FilesAppMake(shell.HomeDirectory))
	window.AppRegister(editor.EditorViewerAppMake())
	window.AppRegister(editor.EditorAppMake(&state.terminalState))
	window.AppRegister(browser.BrowserAppMake(&state.browserState))
	window.AppRegister(agent.AgentAppMake())
	window.AppRegister(project.ProjectSaveAppMake())
	window.AppRegister(project.ProjectLoadAppMake())

	if failure := window.AppOpen("files", window.Placement{X: 20, Y: 20, Width: 360, Height: 420}); failure != nil {
		page.FailureShow(failure)
	}
	if failure := window.AppOpen("shell", window.Placement{X: 400, Y: 20}); failure != nil {
		page.FailureShow(failure)
		return
	}

	controlFunctionExport(state)
	page.FunctionCall("__cxdeskReady")
	select {}
}
