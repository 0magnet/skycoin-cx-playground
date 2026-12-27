//go:build js && wasm

package shell

import (
	"github.com/0magnet/websh/web"

	page "github.com/skycoin/skycoin-cx-playground/web/n001_page"
	filesystem "github.com/skycoin/skycoin-cx-playground/web/n002_filesystem"
)

// SessionStart starts a shell in a terminal that fills element. It writes
// greeting first and calls onExit when the shell exits.
func SessionStart(element page.Element, greeting string, onExit func()) (*Session, error) {
	return web.NewSession(element, web.Options{
		FS:        filesystem.FileSystemOpen(),
		Host:      "cx",
		Greeting:  greeting,
		Env:       environmentVariables(),
		NoWebGL:   true,
		OffThread: programOffThread,
		OnExit:    onExit,
	})
}
