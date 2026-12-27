//go:build js && wasm

package page

import "syscall/js"

// ElementChildAdd adds an element with the id that fills parent.
func ElementChildAdd(parent Element, id string) {
	child := js.Global().Get("document").Call("createElement", "div")
	child.Set("id", id)
	child.Get("style").Set("cssText", "position:absolute;inset:0")
	parent.Call("appendChild", child)
}
