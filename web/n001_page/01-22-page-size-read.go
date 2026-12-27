//go:build js && wasm

package page

import "syscall/js"

// PageSizeRead returns the width and height of the page in pixels.
func PageSizeRead() (width, height float64) {
	return js.Global().Get("innerWidth").Float(), js.Global().Get("innerHeight").Float()
}
