//go:build js && wasm

package control

// ControlApplication is an app under the name that a command gives it.
type ControlApplication struct {
	ControlApplicationName string
	ControlAppName         string
	// ControlWindowTitle starts the title of each window of the app.
	ControlWindowTitle string
}

// controlApplications lists the apps that window_list names. window_open
// takes the other apps of the desk by their own name.
func controlApplications() []ControlApplication {
	return []ControlApplication{
		{ControlApplicationName: "terminal", ControlAppName: "shell", ControlWindowTitle: "terminal"},
		{ControlApplicationName: "files", ControlAppName: "files", ControlWindowTitle: "files"},
		{ControlApplicationName: "editor", ControlAppName: "editor-window", ControlWindowTitle: "edit"},
		{ControlApplicationName: "browser", ControlAppName: "browser", ControlWindowTitle: "netscrape"},
		{ControlApplicationName: "agent", ControlAppName: "agent", ControlWindowTitle: "agent"},
	}
}

// controlWindowReference turns the name of an application into the title of
// its windows. A number stays as it is.
func controlWindowReference(reference string) string {
	for _, application := range controlApplications() {
		if application.ControlApplicationName == reference {
			return application.ControlWindowTitle
		}
	}
	return reference
}
