//go:build js && wasm

package control

import (
	"fmt"
	"strings"

	window "github.com/skycoin/skycoin-cx-playground/web/n004_window"
)

// controlWindowRowText is one line about a window.
func controlWindowRowText(row window.WindowRow) string {
	text := fmt.Sprintf("window %d %q at x %d y %d, width %d height %d", row.WindowNumber, row.WindowTitle, row.WindowX, row.WindowY, row.WindowWidth, row.WindowHeight)
	if row.WindowFocused {
		text += ", focused"
	}
	return text
}

// controlWindowListText lists the open windows and the applications.
func controlWindowListText() string {
	var text strings.Builder
	for _, row := range window.WindowListRead() {
		text.WriteString(controlWindowRowText(row) + "\n")
	}
	text.WriteString("applications:")
	for _, application := range controlApplications() {
		text.WriteString(" " + application.ControlApplicationName)
	}
	return text.String()
}
