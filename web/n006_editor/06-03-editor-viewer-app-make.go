//go:build js && wasm

package editor

import (
	page "github.com/skycoin/skycoin-cx-playground/web/n001_page"
	window "github.com/skycoin/skycoin-cx-playground/web/n004_window"
)

// EditorViewerAppMake returns the app with which the file manager opens a
// file. It shows its failure, since the file manager does not.
func EditorViewerAppMake() window.App {
	return window.App{
		Name:     "viewer",
		Unlisted: true,
		Run: func(arguments []string) error {
			if len(arguments) == 0 {
				page.FailureShow(&page.Failure{FailureAction: "open viewer", FailureReason: "no file to view"})
				return nil
			}
			if failure := editorFileOpen(arguments[0]); failure != nil {
				page.FailureShow(failure)
			}
			return nil
		},
	}
}
