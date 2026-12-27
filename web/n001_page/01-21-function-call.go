//go:build js && wasm

package page

import "syscall/js"

// FunctionCall calls the function name of the page, if there is one.
func FunctionCall(name string) {
	if function := js.Global().Get(name); function.Type() == js.TypeFunction {
		function.Invoke()
	}
}
