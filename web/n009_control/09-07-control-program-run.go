//go:build js && wasm

package control

import (
	"context"
	"fmt"

	shell "github.com/skycoin/skycoin-cx-playground/web/n003_shell"
)

// controlProgramRun runs a command line in a shell without a terminal, until
// it ends or program_stop stops it.
func controlProgramRun(controlState *ControlState, command ControlCommand) ControlResult {
	runContext, stop := context.WithCancel(context.Background())
	if controlState.controlProgramStops == nil {
		controlState.controlProgramStops = map[int]context.CancelFunc{}
	}
	controlState.controlProgramCount++
	number := controlState.controlProgramCount
	controlState.controlProgramStops[number] = stop
	defer func() {
		delete(controlState.controlProgramStops, number)
		stop()
	}()
	lineResult := shell.LineRun(runContext, command.ControlDirectory, command.ControlCommandLine, command.ControlStdin)
	result := ControlResult{
		ControlExitCode: lineResult.ExitCode,
		ControlStdout:   lineResult.Stdout.String(),
		ControlStderr:   lineResult.Stderr.String(),
	}
	result.ControlText = fmt.Sprintf("exit status %d\n%s%s", result.ControlExitCode, result.ControlStdout, result.ControlStderr)
	return result
}
