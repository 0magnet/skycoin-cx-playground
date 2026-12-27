//go:build js && wasm

package page

import "syscall/js"

// ConsoleErrorPrint prints err to the browser console.
func ConsoleErrorPrint(err error) {
	js.Global().Get("console").Call("error", "cxdesk: "+err.Error())
}
