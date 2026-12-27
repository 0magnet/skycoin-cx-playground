//go:build js && wasm

package page

import "syscall/js"

// FailureShow shows failure in a box on the desktop, where it stays until
// the person closes it, and prints it to the browser console.
func FailureShow(failure *Failure) {
	js.Global().Get("console").Call("error", "cxdesk: "+failure.Error())
	document := js.Global().Get("document")
	list, found := ElementFind("failures")
	if !found {
		list = document.Call("createElement", "div")
		list.Set("id", "failures")
		document.Get("body").Call("appendChild", list)
	}
	box := document.Call("createElement", "div")
	box.Call("setAttribute", "role", "alert")
	text := document.Call("createElement", "span")
	text.Set("textContent", failure.Error())
	button := document.Call("createElement", "button")
	button.Set("textContent", "Close")
	// The page closes the box, so it closes after the workstation ended too.
	button.Call("setAttribute", "onclick", "this.parentNode.remove()")
	box.Call("append", text, button)
	list.Call("appendChild", box)
}
