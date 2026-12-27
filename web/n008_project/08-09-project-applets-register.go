//go:build js && wasm

package project

import shell "github.com/skycoin/skycoin-cx-playground/web/n003_shell"

// ProjectAppletsRegister adds the commands for projects and zip files.
func ProjectAppletsRegister() {
	shell.AppletRegister("zip", "zip ARCHIVE PATH...: put files and folders in a zip file", zipAppletRun)
	shell.AppletRegister("unzip", "unzip ARCHIVE [-d DIR]: extract a zip file", unzipAppletRun)
	shell.AppletRegister("project-save", "project-save [DIR]: download a folder as DIR.zip", projectSaveAppletRun)
	shell.AppletRegister("project-load", "project-load [--folder] [DIR]: upload a zip file, files or a folder into DIR", projectLoadAppletRun)
}
