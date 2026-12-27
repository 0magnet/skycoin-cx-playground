//go:build js && wasm

package project

import shell "github.com/skycoin/skycoin-cx-playground/web/n003_shell"

// unzipAppletRun is the command unzip ARCHIVE [-d DIR].
func unzipAppletRun(call *shell.AppletCall) int {
	directory := call.AppletDirectory()
	var archiveName string
	arguments := call.AppletArguments
	for i := 0; i < len(arguments); i++ {
		switch {
		case arguments[i] == "-d" && i+1 < len(arguments):
			i++
			directory = call.AppletPathResolve(arguments[i])
		case archiveName == "":
			archiveName = arguments[i]
		}
	}
	if archiveName == "" {
		call.AppletErrorPrint("usage: unzip ARCHIVE [-d DIR]\n")
		return 2
	}
	content, err := call.AppletFileRead(archiveName)
	if err != nil {
		call.AppletErrorPrint("unzip: %v\n", err)
		return 1
	}
	count, leftFiles, err := archiveExtract(call.AppletFileSystem(), content, directory)
	if err != nil {
		call.AppletErrorPrint("unzip: %v\n", err)
		return 1
	}
	call.AppletOutputPrint("%d files into %s\n", count, directory)
	if failure := leftFilesFailure("unzip", leftFiles); failure != nil {
		call.AppletErrorPrint("%v\n", failure)
		return 1
	}
	return 0
}
