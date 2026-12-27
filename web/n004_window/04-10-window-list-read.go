//go:build js && wasm

package window

import (
	"strconv"
	"strings"

	winbox "github.com/0magnet/winbox-go"
)

// windowRowMake reads the row of open. Its number is the one in its ID.
func windowRowMake(open *winbox.WinBox) WindowRow {
	number, _ := strconv.Atoi(strings.TrimPrefix(open.ID, "winbox-"))
	return WindowRow{
		WindowNumber:  number,
		WindowTitle:   open.Title,
		WindowX:       int(open.X),
		WindowY:       int(open.Y),
		WindowWidth:   int(open.Width),
		WindowHeight:  int(open.Height),
		WindowFocused: open.Focused,
	}
}

// WindowListRead returns every open window, the lowest first.
func WindowListRead() []WindowRow {
	var rows []WindowRow
	for _, open := range winbox.Stack() {
		rows = append(rows, windowRowMake(open))
	}
	return rows
}
