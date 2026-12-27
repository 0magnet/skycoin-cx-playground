//go:build js && wasm

package page

import "syscall/js"

// ProgramStop stops program. A program that never started is left alone.
func ProgramStop(program Program) {
	if program.programValue.Truthy() && program.programValue.Get("kill").Type() == js.TypeFunction {
		program.programValue.Call("kill", true)
	}
}
