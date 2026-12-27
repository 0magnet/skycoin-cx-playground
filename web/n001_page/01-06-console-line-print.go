//go:build js && wasm

package page

import "syscall/js"

// ConsoleLinePrint prints line to the browser console.
func ConsoleLinePrint(line string) {
	js.Global().Get("console").Call("log", line)
}
