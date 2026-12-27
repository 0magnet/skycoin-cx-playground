//go:build js && wasm

package shell

import webshbrowser "github.com/0magnet/websh/shell/browser"

// PageAppletsRegister adds the commands of websh that need a page, such as
// download and upload.
func PageAppletsRegister() {
	webshbrowser.Register()
}
