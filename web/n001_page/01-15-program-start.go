//go:build js && wasm

package page

import "syscall/js"

// ProgramStart starts the wasm program at path in directory with the
// variables of environment.
func ProgramStart(path, directory string, environment map[string]any) Program {
	options := js.Global().Get("Object").New()
	options.Set("argv", []any{path})
	options.Set("cwd", directory)
	options.Set("env", environment)
	return Program{programValue: js.Global().Get("proc").Call("spawn", options)}
}
