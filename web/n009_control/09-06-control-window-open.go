//go:build js && wasm

package control

import (
	"path"

	window "github.com/skycoin/skycoin-cx-playground/web/n004_window"
)

// controlWindowOpen opens a window of an application, or runs an app of the
// desk that has none.
func controlWindowOpen(command ControlCommand) ControlResult {
	appName := command.ControlApplication
	for _, application := range controlApplications() {
		if application.ControlApplicationName == command.ControlApplication {
			appName = application.ControlAppName
		}
	}
	var placement window.Placement
	var arguments []string
	if command.ControlArgument != "" {
		arguments = []string{command.ControlArgument}
		if appName == "editor-window" {
			placement.Title = "edit " + path.Base(command.ControlArgument)
		}
	}
	countBefore := len(window.WindowListRead())
	if failure := window.AppOpen(appName, placement, arguments...); failure != nil {
		return ControlResult{ControlFailed: true, ControlText: failure.Error()}
	}
	rows := window.WindowListRead()
	if len(rows) <= countBefore {
		return ControlResult{ControlText: "started " + command.ControlApplication}
	}
	return ControlResult{ControlText: "opened " + controlWindowRowText(rows[len(rows)-1])}
}
