//go:build js && wasm

package editor

import (
	"errors"

	window "github.com/skycoin/skycoin-cx-playground/web/n004_window"
)

// EditorViewerAppMake returns the app with which the file manager opens a
// file.
func EditorViewerAppMake() window.App {
	return window.App{
		Name:     "viewer",
		Unlisted: true,
		Run: func(arguments []string) error {
			if len(arguments) == 0 {
				return errors.New("viewer: no file")
			}
			return editorFileOpen(arguments[0])
		},
	}
}
