//go:build js && wasm

package project

import (
	page "github.com/skycoin/skycoin-cx-playground/web/n001_page"
	shell "github.com/skycoin/skycoin-cx-playground/web/n003_shell"
)

// projectLoadAppletRun is the command project-load [--folder] [DIR].
func projectLoadAppletRun(call *shell.AppletCall) int {
	directory := call.AppletDirectory()
	folder := false
	for _, argument := range call.AppletArguments {
		if argument == "--folder" || argument == "-folder" {
			folder = true
			continue
		}
		directory = call.AppletPathResolve(argument)
	}
	picked := page.FilePickerOpen(folder)
	call.AppletOutputPrint("pick a zip file, some files or a folder... (Ctrl+C to cancel)\n")
	var pick page.FilePick
	select {
	case pick = <-picked:
	case <-call.AppletCancelled():
		return 130
	}
	if len(pick.PickedFiles) == 0 && len(pick.UnreadFiles) == 0 {
		call.AppletErrorPrint("project-load: nothing picked\n")
		return 1
	}
	count, failure := pickedFilesStore("project-load", call.AppletFileSystem(), pick, directory)
	call.AppletOutputPrint("%d files into %s\n", count, directory)
	if failure != nil {
		call.AppletErrorPrint("%v\n", failure)
		return 1
	}
	return 0
}
