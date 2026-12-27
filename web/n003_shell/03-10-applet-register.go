//go:build js && wasm

package shell

import (
	"context"

	webshshell "github.com/0magnet/websh/shell"
	"mvdan.cc/sh/v3/interp"
)

// AppletRegister adds the command name to every shell. run returns its exit
// code.
func AppletRegister(name, help string, run func(call *AppletCall) int) {
	webshshell.RegisterApplet(name, help, func(ctx context.Context, appletShell *webshshell.Shell, handler *interp.HandlerContext, arguments []string) int {
		return run(&AppletCall{AppletArguments: arguments, appletContext: ctx, appletShell: appletShell, appletHandler: handler})
	})
}
