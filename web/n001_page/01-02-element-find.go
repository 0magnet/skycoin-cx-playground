//go:build js && wasm

package page

import "syscall/js"

// ElementFind returns the element with the id, and whether the page has it.
func ElementFind(id string) (Element, bool) {
	element := js.Global().Get("document").Call("getElementById", id)
	return element, element.Truthy()
}
