//go:build js && wasm

package window

import page "github.com/skycoin/skycoin-cx-playground/web/n001_page"

// WindowFocus shows the window that reference names on top.
func WindowFocus(reference string) *page.Failure {
	open, failure := windowFind("focus window", reference)
	if failure == nil {
		if open.Min {
			open.Restore()
		}
		open.Focus()
	}
	return failure
}
