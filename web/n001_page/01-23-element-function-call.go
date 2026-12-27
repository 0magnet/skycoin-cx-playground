//go:build js && wasm

package page

import "syscall/js"

// ElementFunctionCall gives element to the function name of the page.
func ElementFunctionCall(name string, element Element) {
	js.Global().Call(name, element)
}
