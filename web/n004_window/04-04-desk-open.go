//go:build js && wasm

package window

import (
	"github.com/0magnet/desk"
	winbox "github.com/0magnet/winbox-go"

	page "github.com/skycoin/skycoin-cx-playground/web/n001_page"
)

// DeskOpen shows an empty desk with its task bar in the element rootID.
func DeskOpen(rootID string) {
	winbox.InjectCSS()
	if root, found := page.ElementFind(rootID); found {
		desk.SetRoot(root)
	}
	desk.NewPanel()
}
