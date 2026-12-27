//go:build js && wasm

package project

import (
	"fmt"

	page "github.com/skycoin/skycoin-cx-playground/web/n001_page"
	filesystem "github.com/skycoin/skycoin-cx-playground/web/n002_filesystem"
	shell "github.com/skycoin/skycoin-cx-playground/web/n003_shell"
	window "github.com/skycoin/skycoin-cx-playground/web/n004_window"
)

// ProjectLoadAppMake returns the menu entry that stores a zip file or files
// in the home folder. The file picker needs the click on the entry.
func ProjectLoadAppMake() window.App {
	return window.App{
		Name:  "project-load",
		Title: "load project",
		Help:  "upload a zip file or a folder into ~",
		Run: func([]string) error {
			picked := page.FilePickerOpen(false)
			go func() {
				files := <-picked
				if len(files) == 0 {
					return
				}
				count, err := pickedFilesStore(filesystem.FileSystemOpen(), files, shell.HomeDirectory)
				if err != nil {
					page.AlertShow("load project: " + err.Error())
					return
				}
				page.ConsoleLinePrint(fmt.Sprintf("load project: %d files into %s", count, shell.HomeDirectory))
			}()
			return nil
		},
	}
}
