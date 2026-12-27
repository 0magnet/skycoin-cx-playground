//go:build js && wasm

package project

import shell "github.com/skycoin/skycoin-cx-playground/web/n003_shell"

// projectSaveAppletRun is the command project-save [DIR].
func projectSaveAppletRun(call *shell.AppletCall) int {
	directory := call.AppletDirectory()
	if len(call.AppletArguments) > 0 {
		directory = call.AppletPathResolve(call.AppletArguments[0])
	}
	name, count, failure := folderDownload("project-save", call.AppletFileSystem(), directory)
	if failure != nil {
		call.AppletErrorPrint("%v\n", failure)
		return 1
	}
	call.AppletOutputPrint("downloading %s, %d files\n", name, count)
	return 0
}
