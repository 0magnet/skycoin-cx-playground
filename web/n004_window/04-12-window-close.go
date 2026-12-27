//go:build js && wasm

package window

import page "github.com/skycoin/skycoin-cx-playground/web/n001_page"

// WindowClose closes the window that reference names, see windowFind.
func WindowClose(reference string) *page.Failure {
	open, failure := windowFind("close window", reference)
	if failure == nil {
		open.Close(true)
	}
	return failure
}
