//go:build js && wasm

package page

import "syscall/js"

// AlertShow shows text in an alert box and waits until it is closed.
func AlertShow(text string) {
	js.Global().Call("alert", text)
}
