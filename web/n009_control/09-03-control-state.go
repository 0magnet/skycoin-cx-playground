//go:build js && wasm

package control

import "context"

// ControlState is the state of the control commands.
type ControlState struct {
	// controlProgramStops ends each running program_run, by its number.
	controlProgramStops map[int]context.CancelFunc
	controlProgramCount int
}
