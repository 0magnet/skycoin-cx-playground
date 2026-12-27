//go:build js && wasm

package window

import (
	"github.com/0magnet/desk"
	"github.com/0magnet/desk/panes/files"

	filesystem "github.com/skycoin/skycoin-cx-playground/web/n002_filesystem"
)

// FilesAppMake returns the file manager, which opens in directory. It opens
// a file with the app named viewer.
func FilesAppMake(directory string) App {
	return App{
		Name:   "files",
		Title:  "files",
		Help:   "the files in this tab, double click to edit",
		Width:  520,
		Height: 440,
		Open: func(arguments []string) (desk.Pane, error) {
			if len(arguments) > 0 {
				return files.New(filesystem.FileSystemOpen(), arguments[0]), nil
			}
			return files.New(filesystem.FileSystemOpen(), directory), nil
		},
	}
}
