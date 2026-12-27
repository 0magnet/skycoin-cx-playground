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
	var files []page.PickedFile
	select {
	case files = <-picked:
	case <-call.AppletCancelled():
		return 130
	}
	if len(files) == 0 {
		call.AppletErrorPrint("project-load: nothing picked\n")
		return 1
	}
	count, err := pickedFilesStore(call.AppletFileSystem(), files, directory)
	if err != nil {
		call.AppletErrorPrint("project-load: %v\n", err)
		return 1
	}
	call.AppletOutputPrint("%d files into %s\n", count, directory)
	return 0
}
