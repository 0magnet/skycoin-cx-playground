//go:build js && wasm

package window

import (
	winbox "github.com/0magnet/winbox-go"

	page "github.com/skycoin/skycoin-cx-playground/web/n001_page"
)

// ElementWindowClose closes the window that holds element, if it is open.
func ElementWindowClose(element page.Element) {
	for _, open := range winbox.Stack() {
		if page.ElementContains(open.DOM, element) {
			go open.Close(true)
			return
		}
	}
}
