//go:build js && wasm

package page

import "syscall/js"

// GlobalTextSet sets the name of the page to text, or removes it when text
// is empty.
func GlobalTextSet(name, text string) {
	if text == "" {
		js.Global().Delete(name)
		return
	}
	js.Global().Set(name, text)
}
