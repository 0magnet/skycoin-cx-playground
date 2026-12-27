//go:build js && wasm

package editor

import (
	"path"

	page "github.com/skycoin/skycoin-cx-playground/web/n001_page"
	window "github.com/skycoin/skycoin-cx-playground/web/n004_window"
)

// editorFileOpen opens the file at filePath in an editor window.
func editorFileOpen(filePath string) *page.Failure {
	return window.AppOpen("editor-window", window.Placement{Title: "edit " + path.Base(filePath)}, filePath)
}
