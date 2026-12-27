//go:build js && wasm

package window

// WindowRow is one open window as a list shows it.
type WindowRow struct {
	WindowNumber              int
	WindowTitle               string
	WindowX, WindowY          int
	WindowWidth, WindowHeight int
	WindowFocused             bool
}
