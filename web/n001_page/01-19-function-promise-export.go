//go:build js && wasm

package page

import "syscall/js"

// FunctionPromiseExport gives the page the function name, which returns a
// promise of what run returns for the texts of its arguments.
func FunctionPromiseExport(name string, run func(arguments []string) map[string]any) {
	js.Global().Set(name, js.FuncOf(func(_ js.Value, arguments []js.Value) any {
		texts := argumentTexts(arguments)
		var executor js.Func
		executor = js.FuncOf(func(_ js.Value, settle []js.Value) any {
			resolve := settle[0]
			go func() { resolve.Invoke(run(texts)) }()
			executor.Release()
			return nil
		})
		return js.Global().Get("Promise").New(executor)
	}))
}
