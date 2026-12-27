//go:build js && wasm

package editor

import shell "github.com/skycoin/skycoin-cx-playground/web/n003_shell"

// EditorAppletRegister adds the command open FILE, which edits a file in a
// window. The command edit edits in the terminal it is typed in.
func EditorAppletRegister() {
	shell.AppletRegister("open", "open a file in an editor window", func(call *shell.AppletCall) int {
		if len(call.AppletArguments) != 1 {
			call.AppletErrorPrint("usage: open FILE\n")
			return 2
		}
		if failure := editorFileOpen(call.AppletPathResolve(call.AppletArguments[0])); failure != nil {
			call.AppletErrorPrint("%v\n", failure)
			return 1
		}
		return 0
	})
}
