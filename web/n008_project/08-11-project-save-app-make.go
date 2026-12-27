//go:build js && wasm

package project

import (
	"strings"

	page "github.com/skycoin/skycoin-cx-playground/web/n001_page"
	filesystem "github.com/skycoin/skycoin-cx-playground/web/n002_filesystem"
	shell "github.com/skycoin/skycoin-cx-playground/web/n003_shell"
	window "github.com/skycoin/skycoin-cx-playground/web/n004_window"
)

// ProjectSaveAppMake returns the menu entry that asks for a folder and
// downloads it.
func ProjectSaveAppMake() window.App {
	return window.App{
		Name:  "project-save",
		Title: "save project",
		Help:  "download a folder as a zip file",
		Run: func([]string) error {
			go func() {
				directory := strings.TrimSpace(page.PromptAsk("Folder to download as a zip file", shell.HomeDirectory))
				if directory == "" {
					return
				}
				if _, _, failure := folderDownload("save project", filesystem.FileSystemOpen(), directory); failure != nil {
					page.FailureShow(failure)
				}
			}()
			return nil
		},
	}
}
