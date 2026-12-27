//go:build js && wasm

package page

import "syscall/js"

// FunctionExport gives the page the function name, which calls run with the
// texts of its arguments. run must not wait, since the page waits for it.
func FunctionExport(name string, run func(arguments []string)) {
	js.Global().Set(name, js.FuncOf(func(_ js.Value, arguments []js.Value) any {
		run(argumentTexts(arguments))
		return nil
	}))
}
