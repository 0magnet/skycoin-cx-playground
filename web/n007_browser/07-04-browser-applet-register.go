//go:build js && wasm

package browser

import (
	"strings"

	shell "github.com/skycoin/skycoin-cx-playground/web/n003_shell"
	window "github.com/skycoin/skycoin-cx-playground/web/n004_window"
)

// BrowserAppletRegister adds the command browse [URL], which opens a browser
// window.
func BrowserAppletRegister() {
	shell.AppletRegister("browse", "open the netscrape browser, at a URL such as 127.0.0.1:8080", func(call *shell.AppletCall) int {
		startAddress := ""
		if len(call.AppletArguments) > 0 {
			startAddress = call.AppletArguments[0]
			if !strings.Contains(startAddress, "://") {
				startAddress = "http://" + startAddress
			}
		}
		if failure := window.AppOpen("browser", window.Placement{Title: "netscrape " + startAddress}, startAddress); failure != nil {
			call.AppletErrorPrint("%v\n", failure)
			return 1
		}
		return 0
	})
}
